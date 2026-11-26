package httpapi

import (
	"encoding/json"
	"learnos/internal/config"
	"learnos/internal/database"
	"learnos/internal/repository"
	"learnos/internal/service"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestValueItemAPI(t *testing.T) {
	db, e := database.Open(config.Config{DatabasePath: filepath.Join(t.TempDir(), "api.db")})
	if e != nil {
		t.Fatal(e)
	}
	conn, _ := db.DB()
	defer conn.Close()
	h := NewHandler(nil, nil, service.NewValueItemService(repository.NewValueItemRepository(db)))
	web := fstest.MapFS{"index.html": {Data: []byte("ok")}}
	r := NewRouter(config.Config{Environment: "development"}, h, web)
	call := func(method, path, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/value-items"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, res.Code, res.Body.String())
		}
		return res.Body.String()
	}
	created := call("POST", "?date=2026-01-03", `{"name":"手机","purchase_price_minor":"10000","purchase_date":"2026-01-01"}`, 200)
	var out struct {
		Data service.ValueItemView `json:"data"`
	}
	if e = json.Unmarshal([]byte(created), &out); e != nil || out.Data.ID == 0 {
		t.Fatal(created, e)
	}
	call("GET", "?date=2026-01-03&sort=daily_cost", "", 200)
	stats := call("GET", "/statistics?date=2026-01-03", "", 200)
	if !strings.Contains(stats, `"total_daily_cost_minor":"3333"`) {
		t.Fatal(stats)
	}
	call("GET", "/1?date=2026-01-03", "", 200)
	call("PUT", "/1?date=2026-01-03", `{"name":"手机新名","purchase_price_minor":"5000","purchase_date":"2026-01-02","version":1}`, 200)
	call("PUT", "/1?date=2026-01-03", `{"name":"旧名","purchase_price_minor":"1","purchase_date":"2026-01-02","version":1}`, 409)
	call("POST", "?date=2026-01-03", `{"name":"错误金额","purchase_price_minor":1.23,"purchase_date":"2026-01-02"}`, 400)
	call("POST", "?date=2026-01-03", `{"name":"未来","purchase_price_minor":"100","purchase_date":"2026-01-04"}`, 400)
	call("GET", "?sort=bad", "", 400)
	call("GET", "?page=-1", "", 400)
	call("GET", "?date=bad", "", 400)
	call("GET", "/999", "", 404)
	call("DELETE", "/1?version=1", "", 409)
	call("DELETE", "/1", "", 400)
	call("POST", "/1/lifecycle?date=2026-01-03", `{"type":"pause","version":2,"note":"暂存"}`, 200)
	paused := call("GET", "/1?date=2026-02-03", "", 200)
	if !strings.Contains(paused, `"used_days":2`) || !strings.Contains(paused, `"type":"pause"`) {
		t.Fatal(paused)
	}
	call("POST", "/1/lifecycle?date=2026-02-03", `{"type":"resume","version":2}`, 409)
	call("POST", "/1/lifecycle?date=2026-02-03", `{"type":"maintenance","version":3}`, 400)
	call("POST", "/999/lifecycle?date=2026-02-03", `{"type":"resume","version":3}`, 404)
	call("POST", "/1/lifecycle?date=2026-01-02", `{"type":"resume","version":3}`, 400)
	call("POST", "/1/lifecycle?date=2026-01-06", `{"type":"resume","version":3}`, 200)
	call("POST", "/1/lifecycle?date=2026-01-07", `{"type":"retired","version":4}`, 200)
	call("POST", "/1/lifecycle?date=2026-01-07", `{"type":"resume","version":5}`, 400)
	call("DELETE", "/1?version=5", "", 200)
	call("GET", "/1", "", 404)
	secured := NewRouter(config.Config{Environment: "production", Username: "test", PasswordHash: "unused"}, h, web)
	for _, path := range []string{"", "/statistics", "/1"} {
		req := httptest.NewRequest("GET", "/api/v1/value-items"+path, nil)
		res := httptest.NewRecorder()
		secured.ServeHTTP(res, req)
		if res.Code != 401 {
			t.Fatal("authentication", path, res.Code)
		}
	}
}
