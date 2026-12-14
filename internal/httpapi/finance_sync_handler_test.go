package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/crypto/bcrypt"
	"learnos/internal/config"
	"learnos/internal/middleware"
	"learnos/internal/model"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func TestFinanceSyncHTTP(t *testing.T) {
	f := newCaptureAPIFixture(t)
	if err := f.db.AutoMigrate(&model.Session{}, &model.FinanceLedger{}, &model.FinanceTransaction{}, &model.FinanceSyncConfig{}, &model.FinanceSyncRecord{}); err != nil {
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
	syncService := service.NewFinanceSyncService(repository.NewFinanceRepository(f.db), nil)
	h := NewHandler(nil, nil, syncService, f.tokens)
	r := NewRouter(config.Config{Environment: "production"}, h, fstest.MapFS{}, users)
	const base = "/api/v1/finance/sync"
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
			t.Fatalf("%s %s status %d, want %d", method, path, res.Code, want)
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
	var tok service.CreatedAPIToken
	request("POST", "/api/v1/api-tokens", "session", `{"name":"test","scope":"finance:sync"}`, 201, &tok)
	if tok.Token == "" || len(tok.Scopes) != 1 || tok.Scopes[0] != model.TokenScopeFinanceSync {
		t.Fatal("missing scoped credential")
	}
	other, err := f.tokens.Create(t.Context(), 1, "inbox", 30)
	if err != nil {
		t.Fatal(err)
	}
	const body = `{"source_text":"ocr sample"}`
	request("POST", base, "", body, 401, nil)
	request("POST", base, other.Token, body, 403, nil)
	request("GET", base+"/config", tok.Token, "", 401, nil)
	request("GET", "/api/v1/api-tokens", tok.Token, "", 401, nil)
	request("POST", base, tok.Token, `{"source_text":" "}`, 400, nil)
	request("POST", base, tok.Token, `{"source_text":"`+strings.Repeat("x", 129<<10)+`"}`, 400, nil)
	request("PUT", base+"/config", "session", `{"default_ledger_name":"个人","rules_text":"饮料归餐饮"}`, 200, nil)
	var cfg service.FinanceSyncConfigView
	request("GET", base+"/config", "session", "", 200, &cfg)
	if cfg.DefaultLedgerName != "个人" || cfg.RulesText != "饮料归餐饮" {
		t.Fatal("config mismatch")
	}
	var first, retry, second service.FinanceSyncResult
	request("POST", base, tok.Token, body, 201, &first)
	request("POST", base, tok.Token, body, 200, &retry)
	if first.Record.ID == 0 || first.Deduplicated || !retry.Deduplicated || first.Record.ID != retry.Record.ID || first.Record.Status != "needs_review" || first.Message == "" {
		t.Fatal("invalid sync response")
	}
	request("POST", base, "session", `{"source_text":"another"}`, 201, &second)
	var page service.FinanceSyncPage
	request("GET", base+"/records?status=needs_review&page=1&page_size=1", "session", "", 200, &page)
	if page.Total != 2 || page.NeedsReviewCount != 2 || len(page.Items) != 1 || page.Items[0].ID != second.Record.ID {
		t.Fatal("invalid page")
	}
	confirm := fmt.Sprintf("%s/records/%d/confirm", base, first.Record.ID)
	ignore := fmt.Sprintf("%s/records/%d/ignore", base, second.Record.ID)
	request("POST", confirm, "session", `{"amount":"0.001"}`, 400, nil)
	var posted, ignored model.FinanceSyncRecord
	request("POST", confirm, "session", `{"amount":"12.34","category":"餐饮","kind":"支出","occurred_at":"2026-12-01 10:00:00"}`, 200, &posted)
	request("POST", ignore, "session", "", 200, &ignored)
	if posted.Status != "confirmed" || posted.TransactionID == nil || posted.LedgerName != "个人" || ignored.Status != "ignored" || ignored.TransactionID != nil {
		t.Fatal("review status mismatch")
	}
	var final service.FinanceSyncPage
	request("GET", base+"/records?status=confirmed", "session", "", 200, &final)
	if final.Total != 1 || len(final.Items) != 1 || final.NeedsReviewCount != 0 || final.Items[0].ID != posted.ID {
		t.Fatal("invalid review counts")
	}
}
