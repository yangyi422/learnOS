package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/crypto/bcrypt"
	"learnos/internal/ai"
	"learnos/internal/config"
	"learnos/internal/middleware"
	"learnos/internal/model"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func TestFinanceWidgetSummaryHTTP(t *testing.T) {
	f := newCaptureAPIFixture(t)
	if err := f.db.AutoMigrate(
		&model.Session{},
		&model.FinanceLedger{},
		&model.FinanceBatch{},
		&model.FinanceTransaction{},
		&model.FinanceSyncConfig{},
		&model.FinanceBudget{},
		&model.FinanceMonthlyAdvice{},
	); err != nil {
		t.Fatal(err)
	}
	users := service.NewUserService(repository.NewUserRepository(f.db))
	hash, err := bcrypt.GenerateFromPassword([]byte("fixture"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.db.Model(&model.User{}).Where("username = ?", "owner").Update("password_hash", string(hash)).Error; err != nil {
		t.Fatal(err)
	}
	cookie, _, err := users.Login(t.Context(), "owner", "fixture")
	if err != nil {
		t.Fatal(err)
	}

	financeRepo := repository.NewFinanceRepository(f.db)
	financeSvc := service.NewFinanceService(financeRepo)
	syncSvc := service.NewFinanceSyncService(financeRepo, nil)
	adviceSvc := service.NewFinanceAdviceService(financeRepo, ai.NewMockProvider())

	h := NewHandler(nil, nil, financeSvc, syncSvc, adviceSvc, f.tokens)
	r := NewRouter(config.Config{Environment: "production"}, h, fstest.MapFS{}, users)

	const endpoint = "/api/v1/finance/widget-summary"
	request := func(method, path, auth, body string, want int, out any) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if auth == "session" {
			req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: cookie})
		} else if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s status %d, want %d; body=%s", method, path, res.Code, want, res.Body.String())
		}
		if out != nil {
			var envelope struct {
				Data json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(envelope.Data, out); err != nil {
				t.Fatal(err)
			}
		}
	}

	// Mint finance:read token and a cross-scope finance:sync token.
	var readTok service.CreatedAPIToken
	request("POST", "/api/v1/api-tokens", "session", `{"name":"iOS 小组件","scope":"finance:read","expires_in_days":365}`, 201, &readTok)
	if readTok.Token == "" || len(readTok.Scopes) != 1 || readTok.Scopes[0] != model.TokenScopeFinanceRead {
		t.Fatalf("unexpected token: %+v", readTok)
	}
	syncTok, err := f.tokens.CreateFinanceSync(t.Context(), 1, "sync", 30)
	if err != nil {
		t.Fatal(err)
	}

	// Auth & scope boundaries.
	request("GET", endpoint, "", "", 401, nil)
	request("GET", endpoint, syncTok.Token, "", 403, nil)
	request("GET", endpoint+"?currency=bad", readTok.Token, "", 400, nil)
	request("GET", endpoint+"?ledger_id=abc", readTok.Token, "", 400, nil)

	// Empty ledger returns 200 with zeroed totals.
	var emptyResp financeWidgetSummaryResponse
	request("GET", endpoint, readTok.Token, "", 200, &emptyResp)
	if emptyResp.LedgerID != 0 || emptyResp.MonthExpenseMinor != "0" || emptyResp.TodayExpenseMinor != "0" || emptyResp.Currency != "CNY" {
		t.Fatalf("unexpected empty response: %+v", emptyResp)
	}

	// Seed a ledger, transactions (today + earlier this month + income), budget, and cached advice.
	now := time.Now()
	today := now.Format("2006-01-02")
	month := now.Format("2006-01")
	monthFirst := time.Date(now.Year(), now.Month(), 1, 9, 0, 0, 0, now.Location()).Format("2006-01-02")

	ledger := model.FinanceLedger{UserID: 1, Name: "日常账本"}
	if err := f.db.Create(&ledger).Error; err != nil {
		t.Fatal(err)
	}
	txs := []model.FinanceTransaction{
		{LedgerID: ledger.ID, ExternalID: "manual_1", OccurredAt: today + " 12:30:00", Kind: "expense", AmountMinor: 3250, Currency: "CNY", Category: "餐饮", TagsJSON: "[]", RawJSON: "{}"},
		{LedgerID: ledger.ID, ExternalID: "manual_2", OccurredAt: today + " 18:10:00", Kind: "expense", AmountMinor: 1600, Currency: "CNY", Category: "交通", TagsJSON: "[]", RawJSON: "{}"},
		{LedgerID: ledger.ID, ExternalID: "manual_3", OccurredAt: today + " 19:00:00", Kind: "income", AmountMinor: 9900, Currency: "CNY", Category: "报销", TagsJSON: "[]", RawJSON: "{}"},
	}
	if monthFirst != today {
		txs = append(txs, model.FinanceTransaction{
			LedgerID: ledger.ID, ExternalID: "manual_4", OccurredAt: monthFirst + " 08:00:00", Kind: "expense", AmountMinor: 10000, Currency: "CNY", Category: "日用", TagsJSON: "[]", RawJSON: "{}",
		})
	}
	for _, tx := range txs {
		if err := f.db.Create(&tx).Error; err != nil {
			t.Fatal(err)
		}
	}

	if _, err := adviceSvc.SaveMonthlyBudget(t.Context(), 1, ledger.ID, service.FinanceMonthlyBudgetInput{
		Scope: "ledger_default", Month: month, Currency: "CNY", Target: "3000.00",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := adviceSvc.RefreshMonthlyAdvice(t.Context(), 1, ledger.ID, month, "CNY"); err != nil {
		t.Fatal(err)
	}

	wantMonthMinor := "4850"
	if monthFirst != today {
		wantMonthMinor = "14850"
	}

	var populated financeWidgetSummaryResponse
	request("GET", endpoint, readTok.Token, "", 200, &populated)
	if populated.LedgerID != ledger.ID || populated.LedgerName != "日常账本" {
		t.Fatalf("unexpected ledger: %+v", populated)
	}
	if populated.MonthExpenseMinor != wantMonthMinor {
		t.Fatalf("month_expense_minor = %s, want %s", populated.MonthExpenseMinor, wantMonthMinor)
	}
	if populated.TodayExpenseMinor != "4850" || populated.TodayTxCount != 2 {
		t.Fatalf("today mismatch: %+v", populated)
	}
	if populated.BudgetTargetMinor != "300000" {
		t.Fatalf("budget_target_minor = %s, want 300000", populated.BudgetTargetMinor)
	}
	if populated.AdviceHeadline == "" || populated.AdviceStatus == "" || populated.AdviceGeneratedAt == nil {
		t.Fatalf("expected cached advice in response: %+v", populated)
	}

	// Non-existent ledger_id returns 404.
	request("GET", endpoint+"?ledger_id=99999", readTok.Token, "", 404, nil)
	// Session access is also allowed.
	request("GET", endpoint, "session", "", 200, &populated)
}
