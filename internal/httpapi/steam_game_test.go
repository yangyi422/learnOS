package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"learnos/internal/service"
)

func TestSteamGameSyncReportsRateLimitAndTimeout(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
		code   string
	}{
		{service.ErrSteamRateLimited, http.StatusTooManyRequests, "STEAM_RATE_LIMITED"},
		{service.ErrSteamTimeout, http.StatusGatewayTimeout, "STEAM_TIMEOUT"},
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
			if recorder.Code != test.status || body.Error.Code != test.code || !body.Error.Retryable {
				t.Fatalf("unexpected Steam error response: %d %s", recorder.Code, recorder.Body)
			}
		})
	}
}
