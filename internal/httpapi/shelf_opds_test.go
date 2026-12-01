package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/crypto/bcrypt"

	"learnos/internal/config"
	"learnos/internal/middleware"
	"learnos/internal/model"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func TestShelfOPDSCatalog(t *testing.T) {
	f := newCaptureAPIFixture(t)
	if err := f.db.AutoMigrate(&model.ShelfBook{}, &model.Session{}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	hash, err := bcrypt.GenerateFromPassword([]byte("fixture-login"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.db.Model(&model.User{}).Where("id = ?", 1).Update("password_hash", string(hash)).Error; err != nil {
		t.Fatal(err)
	}
	users := service.NewUserService(repository.NewUserRepository(f.db))
	session, profile, err := users.Login(ctx, "owner", "fixture-login")
	if err != nil {
		t.Fatal(err)
	}
	shelf := service.NewShelfService(repository.NewShelfRepository(f.db))
	h := &Handler{shelf: shelf, apiTokens: f.tokens}
	router := NewRouter(config.Config{Environment: "production"}, h, fstest.MapFS{}, users)
	send := func(req *http.Request, status int) *httptest.ResponseRecorder {
		t.Helper()
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: expected %d, got %d: %s", req.Method, req.URL.RequestURI(), status, res.Code, res.Body)
		}
		return res
	}
	create := httptest.NewRequest("POST", "https://books.example/api/v1/api-tokens",
		strings.NewReader(`{"scope":"bookshelf:read","name":"Test reader"}`))
	create.Header.Set("Content-Type", "application/json")
	create.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: session})
	created := send(create, 201)
	var credential struct{ Data service.CreatedAPIToken }
	if err := json.Unmarshal(created.Body.Bytes(), &credential); err != nil ||
		len(credential.Data.Scopes) != 1 || credential.Data.Scopes[0] != model.TokenScopeBookshelfRead || credential.Data.Token == "" {
		t.Fatalf("expected a scoped reader credential: %v", err)
	}
	token := credential.Data.Token
	opds := func(method, path, password string) *http.Request {
		req := httptest.NewRequest(method, "https://books.example"+shelfOPDSPath+path, nil)
		if password != "" {
			req.SetBasicAuth("learnos", password)
		}
		return req
	}
	missing := opds("GET", "", "")
	missing.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: session})
	unauth := send(missing, 401)
	if unauth.Header().Get("WWW-Authenticate") != `Basic realm="LearnOS OPDS"` {
		t.Fatal("expected a Basic challenge")
	}
	capture, err := f.tokens.Create(ctx, profile.ID, "capture", 1)
	if err != nil {
		t.Fatal(err)
	}
	send(opds("GET", "", capture.Token), 401)
	wrongName := opds("GET", "", token)
	wrongName.SetBasicAuth("owner", token)
	send(wrongName, 401)
	crossScope := httptest.NewRequest("POST", "https://books.example/api/v1/capture/inbox", nil)
	crossScope.Header.Set("Authorization", "Bearer "+token)
	send(crossScope, 403)
	webFile := httptest.NewRequest("GET", "https://books.example/api/v1/library/bookshelf/1/file", nil)
	webFile.SetBasicAuth("learnos", token)
	send(webFile, 401)

	pdf := []byte("%PDF-1.7\n%%EOF\n")
	epub, cover := shelfEPUBFixture(t)
	pdfBook, err := shelf.Upload(ctx, profile.ID, "PDF & 中文.pdf", bytes.NewReader(pdf))
	if err != nil {
		t.Fatal(err)
	}
	epubBook, err := shelf.Upload(ctx, profile.ID, "fixture.epub", bytes.NewReader(epub))
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := shelf.Upload(ctx, 2, "foreign.pdf", bytes.NewReader(pdf))
	if err != nil {
		t.Fatal(err)
	}
	catalogResponse := func(path, kind string) opdsFeed {
		t.Helper()
		res := send(opds("GET", path, token), 200)
		if got := res.Header().Get("Content-Type"); !strings.HasPrefix(got, kind) {
			t.Fatalf("unexpected media type: %q", got)
		}
		var feed opdsFeed
		if err := xml.Unmarshal(res.Body.Bytes(), &feed); err != nil || feed.XMLName.Space != opdsXMLNamespace {
			t.Fatalf("invalid Atom feed: %v %v", feed.XMLName, err)
		}
		return feed
	}
	root := catalogResponse("", opdsNavigation)
	if len(root.Entries) != 4 || root.Entries[0].Links[0].Href != "https://books.example"+shelfOPDSPath+"/all" {
		t.Fatalf("bad navigation: %+v", root.Entries)
	}
	plainHTTP := httptest.NewRequest("GET", "http://192.0.2.2:8080"+shelfOPDSPath, nil)
	plainHTTP.RemoteAddr = "192.0.2.10:4321"
	send(plainHTTP, 401)
	plainHTTP.SetBasicAuth("learnos", token)
	plainRes := send(plainHTTP, 200)
	if !strings.Contains(plainRes.Body.String(), "http://192.0.2.2:8080"+shelfOPDSPath+"/all") {
		t.Fatalf("expected direct HTTP links in OPDS feed: %s", plainRes.Body)
	}
	proxyHTTPS := httptest.NewRequest("GET", "http://books.example"+shelfOPDSPath, nil)
	proxyHTTPS.RemoteAddr = "10.0.0.2:4321"
	proxyHTTPS.Header.Set("X-Forwarded-Proto", "https")
	proxyHTTPS.SetBasicAuth("learnos", token)
	proxyRes := send(proxyHTTPS, 200)
	if !strings.Contains(proxyRes.Body.String(), "https://books.example"+shelfOPDSPath+"/all") {
		t.Fatalf("expected reverse-proxy HTTPS links in OPDS feed: %s", proxyRes.Body)
	}
	search := send(opds("GET", "/opensearch.xml", token), 200)
	if !strings.HasPrefix(search.Header().Get("Content-Type"), opdsOpenSearch) ||
		!strings.Contains(search.Body.String(), "https://books.example"+shelfOPDSPath+"/search?q={searchTerms}") {
		t.Fatalf("invalid search description: %s", search.Body)
	}
	matches := catalogResponse("/search?q="+url.QueryEscape("合成作者"), opdsAcquisition)
	if len(matches.Entries) != 1 || matches.Entries[0].Title != epubBook.Title || len(matches.Entries[0].Links) != 3 ||
		matches.Entries[0].Links[0].Type != "application/epub+zip" {
		t.Fatalf("wrong search results: %+v", matches.Entries)
	}
	pdfs := catalogResponse("/pdf", opdsAcquisition)
	if len(pdfs.Entries) != 1 || pdfs.Entries[0].Title != "PDF & 中文" {
		t.Fatalf("wrong PDF category or ownership: %+v", pdfs.Entries)
	}
	recent := catalogResponse("/recent", opdsAcquisition)
	if len(recent.Entries) != 2 || recent.Entries[0].ID != matches.Entries[0].ID {
		t.Fatalf("expected most recent upload: %+v", recent.Entries)
	}

	pdfPath := fmt.Sprintf("/books/%d/file", pdfBook.ID)
	file := send(opds("GET", pdfPath, token), 200)
	if file.Header().Get("Content-Type") != "application/pdf" || !strings.Contains(file.Header().Get("Content-Disposition"), "filename*=") || !bytes.Equal(file.Body.Bytes(), pdf) {
		t.Fatal("unexpected PDF response")
	}
	ranged := opds("GET", pdfPath, token)
	ranged.Header.Set("Range", "bytes=0-4")
	if body := send(ranged, 206).Body.String(); body != "%PDF-" {
		t.Fatalf("bad range response: %s", body)
	}
	epubPath := fmt.Sprintf("/books/%d", epubBook.ID)
	if out := send(opds("GET", epubPath+"/file", token), 200); !bytes.Equal(out.Body.Bytes(), epub) {
		t.Fatal("EPUB bytes changed")
	}
	if out := send(opds("GET", epubPath+"/cover", token), 200); out.Header().Get("Content-Type") != "image/png" || !bytes.Equal(out.Body.Bytes(), cover) {
		t.Fatal("cover bytes changed")
	}
	send(opds("HEAD", pdfPath, token), 200)
	send(opds("GET", pdfPath, ""), 401)
	send(opds("GET", epubPath+"/cover", ""), 401)
	send(opds("GET", fmt.Sprintf("/books/%d/file", foreign.ID), token), 404)

	if err := shelf.Remove(ctx, profile.ID, pdfBook.ID, pdfBook.Version, "trash"); err != nil {
		t.Fatal(err)
	}
	send(opds("GET", pdfPath, token), 404)
	if rows := catalogResponse("/pdf", opdsAcquisition).Entries; len(rows) != 0 {
		t.Fatalf("catalog includes book in trash: %+v", rows)
	}
	for i := range service.ShelfPageSize {
		row := model.ShelfBook{UserID: profile.ID, SHA256: fmt.Sprint(i), Format: "pdf", Title: fmt.Sprintf("分页 & 书 %02d", i),
			OriginalName: "paged.pdf", Content: pdf, Size: int64(len(pdf)), ReadingStatus: "unread", Version: 1}
		if err := f.db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	page1 := catalogResponse("/all", opdsAcquisition)
	page2 := catalogResponse("/all?page=2", opdsAcquisition)
	findLink := func(feed opdsFeed, rel string) string {
		for _, link := range feed.Links {
			if link.Rel == rel {
				return link.Href
			}
		}
		return ""
	}
	if len(page1.Entries) != service.ShelfPageSize || len(page2.Entries) != 1 ||
		findLink(page1, "next") != "https://books.example"+shelfOPDSPath+"/all?page=2" ||
		findLink(page2, "previous") != "https://books.example"+shelfOPDSPath+"/all?page=1" {
		t.Fatal("incorrect paging")
	}
	send(opds("GET", "/all?page=0", token), 400)

	if err := f.db.Model(&model.APIToken{}).Where("id = ?", credential.Data.ID).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	send(opds("GET", epubPath+"/file", token), 401)
	second, err := f.tokens.CreateBookshelfReader(ctx, profile.ID, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	revoke := httptest.NewRequest("DELETE", fmt.Sprintf("https://books.example/api/v1/api-tokens/%d", second.ID), nil)
	revoke.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: session})
	send(revoke, 200)
	send(opds("GET", "", second.Token), 401)
}

func TestShelfOPDSTransport(t *testing.T) {
	for _, tc := range []struct {
		name, requestURL, hostOverride, peer, proto, want string
	}{
		{"TLS", "https://reading.example:8443/opds", "", "192.0.2.2:1234", "", "https://reading.example:8443"},
		{"localhost", "http://localhost:8080/opds", "", "127.0.0.1:1234", "", "http://localhost:8080"},
		{"IPv6 loopback", "http://[::1]:8080/opds", "", "[::1]:1234", "", "http://[::1]:8080"},
		{"remote HTTP", "http://reading.example/opds", "", "192.0.2.2:1234", "", "http://reading.example"},
		{"LAN HTTP", "http://192.0.2.2:8080/opds", "", "192.0.2.3:1234", "", "http://192.0.2.2:8080"},
		{"proxy HTTP", "http://reading.example/opds", "", "127.0.0.1:1234", "http", "http://reading.example"},
		{"proxy HTTPS", "http://reading.example/opds", "", "192.0.2.2:1234", "https", "https://reading.example"},
		{"multi-hop proxy HTTPS", "http://reading.example/opds", "", "192.0.2.2:1234", "https, http", "https://reading.example"},
		{"invalid host path", "http://reading.example/opds", "bad/host", "127.0.0.1:1234", "", ""},
		{"invalid host userinfo", "http://reading.example/opds", "user@reading.example", "127.0.0.1:1234", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tc.requestURL, nil)
			req.RemoteAddr = tc.peer
			if tc.hostOverride != "" {
				req.Host = tc.hostOverride
			}
			if tc.proto != "" {
				req.Header.Set("X-Forwarded-Proto", tc.proto)
				req.Header.Set("X-Forwarded-Host", "ignored.example")
			}
			got, ok := shelfOPDSOrigin(req, config.Config{})
			if got != tc.want || ok != (tc.want != "") {
				t.Fatalf("got origin %q (%v), want %q", got, ok, tc.want)
			}
		})
	}
}
