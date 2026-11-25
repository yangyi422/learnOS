package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"learnos/internal/config"
	"learnos/internal/model"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func TestMediaScraperSyncRouteAndScope(t *testing.T) {
	f := newCaptureAPIFixture(t)
	if err := f.db.AutoMigrate(&model.MediaItem{}); err != nil {
		t.Fatal(err)
	}
	h := &Handler{apiTokens: f.tokens, media: service.NewMediaService(repository.NewMediaRepository(f.db))}
	router := NewRouter(config.Config{}, h, fstest.MapFS{})
	media, err := f.tokens.CreateMedia(t.Context(), 1, "media", 1)
	if err != nil {
		t.Fatal(err)
	}
	capture, err := f.tokens.Create(t.Context(), 1, "capture", 1)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"source_id":"test","items":[{"id":"10000000-0000-4000-9000-000000000001","type":"movie","title":"样本","revision":1,"file_path":"Z:/Movies/样本.mkv"}]}`
	for _, test := range []struct {
		token string
		code  int
		match string
	}{
		{"", 401, ""}, {capture.Token, 403, ""}, {media.Token, 200, `"applied":1`}, {media.Token, 200, `"unchanged":1`},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/library/media-agent/mediascraper/items", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if test.token != "" {
			req.Header.Set("Authorization", "Bearer "+test.token)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != test.code || !strings.Contains(response.Body.String(), test.match) {
			t.Fatalf("status=%d body=%s", response.Code, response.Body)
		}
	}
}
