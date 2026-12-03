package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"learnos/internal/auth"
	"learnos/internal/model"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func TestSteamGameSyncReportsRateLimitAndTimeout(t *testing.T) {
	for _, test := range []struct {
		err       error
		status    int
		code      string
		retryable bool
	}{
		{service.ErrSteamRateLimited, http.StatusTooManyRequests, "STEAM_RATE_LIMITED", true},
		{service.ErrSteamTimeout, http.StatusGatewayTimeout, "STEAM_TIMEOUT", true},
		{service.ErrSteamMetadataInput, http.StatusBadRequest, "STEAM_INVALID_METADATA", false},
	} {
		t.Run(test.code, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request, _ := gin.CreateTestContext(recorder)
			steamGameError(request, test.err)
			var body struct {
				Error struct {
					Code      string `json:"code"`
					Retryable bool   `json:"retryable"`
				} `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != test.status || body.Error.Code != test.code || body.Error.Retryable != test.retryable {
				t.Fatalf("unexpected Steam error response: %d %s", recorder.Code, recorder.Body)
			}
		})
	}
}

func TestSteamGameUpdateAndDeleteHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.SteamGame{}, &model.SteamAchievement{}); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewSteamGameRepository(db)
	game := model.SteamGame{UserID: 1, AppID: 620, Title: "Portal 2", SyncedAt: time.Now().UTC()}
	if err := repo.Save(context.Background(), &game, []model.SteamAchievement{{Key: "a1", Name: "A1", Position: 0}}); err != nil {
		t.Fatal(err)
	}
	handler := &Handler{}
	handler.SetSteamGames(service.NewSteamGameService(repo, repository.NewSteamCredentialsRepository(t.TempDir()), "", ""))

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(auth.WithPrincipal(c.Request.Context(), auth.Principal{UserID: 1, Role: "admin"}))
		c.Next()
	})
	router.PATCH("/api/v1/library/steam-games/:appID", handler.updateSteamGame)
	router.PUT("/api/v1/library/steam-games/:appID/review", handler.updateSteamGameReview)
	router.DELETE("/api/v1/library/steam-games/:appID", handler.deleteSteamGame)

	// Invalid cover URL returns 400
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/library/steam-games/620", strings.NewReader(`{"custom_title":"传送门 2","custom_cover_url":"javascript:alert(1)"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid cover url, got %d: %s", rec.Code, rec.Body)
	}

	// Valid PATCH updates metadata
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/library/steam-games/620", strings.NewReader(`{"custom_title":"传送门 2","custom_cover_url":"https://example.com/p2.jpg"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"custom_title":"传送门 2"`) {
		t.Fatalf("unexpected PATCH response: %d %s", rec.Code, rec.Body)
	}

	// Invalid review rating (out of range or float) returns 400
	for _, payload := range []string{`{"rating":11,"notes":"hi"}`, `{"rating":8.5,"notes":"hi"}`} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPut, "/api/v1/library/steam-games/620/review", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for payload %s, got %d: %s", payload, rec.Code, rec.Body)
		}
	}

	// Valid PUT review saves rating + notes, and preserves custom_title
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/library/steam-games/620/review", strings.NewReader(`{"rating":10,"notes":"神作无疑"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `"rating":10`) ||
		!strings.Contains(rec.Body.String(), `"notes":"神作无疑"`) ||
		!strings.Contains(rec.Body.String(), `"custom_title":"传送门 2"`) {
		t.Fatalf("unexpected PUT review response: %d %s", rec.Code, rec.Body)
	}

	// Clearing review resets rating and notes
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/library/steam-games/620/review", strings.NewReader(`{"rating":null,"notes":""}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"rating":`) || !strings.Contains(rec.Body.String(), `"notes":""`) {
		t.Fatalf("unexpected clear review response: %d %s", rec.Code, rec.Body)
	}

	// DELETE removes game
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/library/steam-games/620", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected DELETE response: %d %s", rec.Code, rec.Body)
	}

	// Second DELETE returns 404
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/library/steam-games/620", nil)
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d: %s", rec.Code, rec.Body)
	}
}
