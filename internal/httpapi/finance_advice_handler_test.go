package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"learnos/internal/ai"
	"learnos/internal/config"
	"learnos/internal/middleware"
	"learnos/internal/model"
	"learnos/internal/repository"
	"learnos/internal/service"

	"golang.org/x/crypto/bcrypt"
)

type failingAdviceProvider struct{ err error }

func (p failingAdviceProvider) GenerateFinanceAdvice(context.Context, ai.FinanceAdviceRequest) (ai.FinanceAdviceResult, ai.ProviderMeta, error) {
	return ai.FinanceAdviceResult{}, ai.ProviderMeta{}, fmt.Errorf("private provider detail: %w", p.err)
}

func TestFinanceAdviceHTTP(t *testing.T) {
	db := newCaptureAPIFixture(t).db
	if err := db.AutoMigrate(&model.Session{}, &model.FinanceLedger{}, &model.FinanceTransaction{}, &model.FinanceBudget{}, &model.FinanceMonthlyAdvice{}); err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("fixture"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Model(&model.User{}).Where("username = ?", "owner").Update("password_hash", string(hash)).Error; err != nil {
		t.Fatal(err)
	}
	users := service.NewUserService(repository.NewUserRepository(db))
	cookie, _, err := users.Login(t.Context(), "owner", "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&[]model.FinanceLedger{{UserID: 1, Name: "own"}, {UserID: 2, Name: "other"}}).Error; err != nil {
		t.Fatal(err)
	}
	repo := repository.NewFinanceRepository(db)
	h := NewHandler(nil, nil, service.NewFinanceAdviceService(repo, &ai.MockProvider{}))
	r := NewRouter(config.Config{Environment: "production"}, h, fstest.MapFS{}, users)
	month := time.Now().Format("2006-01")
	query := "?month=" + month + "&currency=CNY"
	refreshBody := `{"month":"` + month + `","currency":"CNY"}`
	const budget = "/monthly-budget"
	const advice = "/monthly-advice"
	const refresh = advice + "/refresh"
	baseBody := `{"scope":"ledger_default","currency":"CNY","target":"123.45"}`
	request := func(method, path, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/finance/ledgers/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if want != 401 {
			req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: cookie})
		}
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		raw := res.Body.String()
		if res.Code != want || strings.Contains(raw, "private provider detail") {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, want, raw)
		}
		return raw
	}
	for _, tc := range []struct{ method, path, body string }{
		{"GET", budget + query, ""}, {"PUT", budget, baseBody}, {"GET", advice + query, ""}, {"POST", refresh, refreshBody},
	} {
		request(tc.method, "1"+tc.path, tc.body, 401)
		request(tc.method, "2"+tc.path, tc.body, 404)
		request(tc.method, "99"+tc.path, tc.body, 404)
		request(tc.method, "bad"+tc.path, tc.body, 400)
		if tc.body != "" {
			request(tc.method, "1"+tc.path, "{", 400)
			request(tc.method, "1"+tc.path, tc.body+strings.Repeat(" ", 4097-len(tc.body)), 400)
		}
	}
	request("GET", "1"+budget+"?month=2026-13", "", 400)
	request("PUT", "1"+budget, `{"scope":"ledger_default","target":"-1"}`, 400)
	request("POST", "1"+refresh, `{"month":"2000-01","currency":"CNY"}`, 400)
	checkBudget := func(method, path, body, source, target string) {
		t.Helper()
		var result struct {
			Data service.FinanceMonthlyBudgetView
		}
		raw := request(method, "1"+budget+path, body, 200)
		if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Data.Source != source || result.Data.EffectiveTargetMinor != target {
			t.Fatal(raw)
		}
	}
	checkBudget("GET", query, "", "none", "")
	checkBudget("PUT", "", baseBody, "ledger_default", "12345")
	for _, body := range []string{
		`{"scope":"ledger_default","currency":"CNY"}`,
		`{"scope":"ledger_default","currency":"CNY","target":null}`,
	} {
		request("PUT", "1"+budget, body, 400)
		checkBudget("GET", query, "", "ledger_default", "12345")
	}
	checkBudget("PUT", "", `{"month":"`+month+`","scope":"month_override","target":"90","currency":"CNY"}`, "month_override", "9000")
	checkBudget("GET", query, "", "month_override", "9000")
	checkBudget("GET", "?month=2000-01&currency=CNY", "", "ledger_default", "12345")
	getAdvice := func(method, path, body string) *service.FinanceMonthlyAdviceDetailView {
		t.Helper()
		var result struct {
			Data service.FinanceMonthlyAdviceView
		}
		raw := request(method, "1"+path, body, 200)
		if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Data.Month != month {
			t.Fatal(raw)
		}
		return result.Data.Advice
	}
	if getAdvice("GET", advice+query, "") != nil {
		t.Fatal("unexpected advice before refresh")
	}
	generated := getAdvice("POST", refresh, refreshBody)
	h.financeAdviceService = service.NewFinanceAdviceService(repo, nil)
	saved := getAdvice("GET", advice+query, "")
	if generated == nil || saved == nil || saved.Headline == "" || saved.Headline != generated.Headline || !saved.GeneratedAt.Equal(generated.GeneratedAt) {
		t.Fatal("advice did not persist")
	}
	raw := request("POST", "1"+refresh, refreshBody, 503)
	type adviceErrorResponse struct {
		Error struct {
			Code      string
			Message   string
			Retryable *bool
		}
	}
	var result adviceErrorResponse
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Error.Code != "AI_NOT_CONFIGURED" || result.Error.Retryable == nil || *result.Error.Retryable {
		t.Fatal(raw)
	}
	const failed = "暂时无法生成开销建议，请稍后重试。"
	for _, tc := range []struct {
		failure       error
		status        int
		code, message string
	}{
		{ai.ErrRateLimited, 429, "AI_RATE_LIMITED", "AI 请求过于频繁，请稍后重试。"},
		{ai.ErrNetworkError, 502, "AI_NETWORK_ERROR", "无法连接 AI 服务，请检查网络或配置后重试。"},
		{ai.ErrProvider, 502, "AI_PROVIDER_ERROR", "AI 服务返回异常，请检查模型配置或稍后重试。"},
		{ai.ErrEmptyContent, 502, "AI_ADVICE_FAILED", failed},
		{ai.ErrTimeout, 502, "AI_ADVICE_FAILED", failed},
		{ai.ErrInvalidResponse, 502, "AI_ADVICE_FAILED", failed},
		{context.DeadlineExceeded, 502, "AI_ADVICE_FAILED", failed},
	} {
		h.financeAdviceService = service.NewFinanceAdviceService(repo, failingAdviceProvider{tc.failure})
		raw := request("POST", "1"+refresh, refreshBody, tc.status)
		var response adviceErrorResponse
		if err := json.Unmarshal([]byte(raw), &response); err != nil || response.Error.Code != tc.code || response.Error.Message != tc.message || response.Error.Retryable == nil || !*response.Error.Retryable {
			t.Fatalf("%v: %s", tc.failure, raw)
		}
	}
	h.financeAdviceService = nil
	request("GET", "1"+budget+query, "", 503)
}
