package httpapi

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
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

func TestShelfHTTPBookLifecycle(t *testing.T) {
	fixture := newCaptureAPIFixture(t)
	if err := fixture.db.AutoMigrate(&model.ShelfBook{}); err != nil {
		t.Fatal(err)
	}
	shelf := service.NewShelfService(repository.NewShelfRepository(fixture.db))
	handler := &Handler{shelf: shelf}
	router := NewRouter(config.Config{Environment: "development"}, handler, fstest.MapFS{})
	const root = "/api/v1/library/bookshelf"
	send := func(method, path, contentType string, body io.Reader, expected int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, root+path, body)
		req.Header.Set("Content-Type", contentType)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != expected {
			t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.Code, expected, res.Body)
		}
		return res
	}
	upload := func(filename string, contents []byte, expected int) model.ShelfBook {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("file", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(contents); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		res := send("POST", "", writer.FormDataContentType(), &body, expected)
		var result struct{ Data model.ShelfBook }
		if err := json.Unmarshal(res.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Data
	}
	pdf := []byte("%PDF-1.7\n1 0 obj\n<</Title (PDF Fixture) /Author (Test Author)>>\nendobj\n%%EOF\n")
	upload("test.pdf", []byte("<script>"), 400)
	pdfBook := upload("测试.PDF", pdf, 201)
	if pdfBook.Title != "PDF Fixture" || pdfBook.Authors != "Test Author" || pdfBook.ReadingStatus != "unread" || pdfBook.ID == 0 {
		t.Fatalf("invalid PDF catalog row: %+v", pdfBook)
	}
	upload("another-name.pdf", pdf, 409)
	epub, cover := shelfEPUBFixture(t)
	epubBook := upload("sample.epub", epub, 201)
	if epubBook.Title != "EPUB 合成书" || epubBook.Authors != "合成作者" || epubBook.CoverMIME != "image/png" {
		t.Fatalf("invalid EPUB catalog row: %+v", epubBook)
	}
	catalog := send("GET", "?q=合成", "", nil, 200)
	if !strings.Contains(catalog.Body.String(), "EPUB 合成书") || strings.Contains(catalog.Body.String(), "PDF Fixture") {
		t.Fatal(catalog.Body)
	}
	literalSearch := send("GET", "?q=%25", "", nil, 200)
	if !strings.Contains(literalSearch.Body.String(), `"total":0`) {
		t.Fatal(literalSearch.Body)
	}
	path := fmt.Sprintf("/%d", pdfBook.ID)
	file := send("GET", path+"/file", "", nil, 200)
	if !bytes.Equal(file.Body.Bytes(), pdf) || !strings.HasPrefix(file.Header().Get("Content-Disposition"), "attachment") ||
		file.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("download bytes or headers changed", file.Header())
	}
	coverResponse := send("GET", fmt.Sprintf("/%d/cover", epubBook.ID), "", nil, 200)
	if !bytes.Equal(coverResponse.Body.Bytes(), cover) || coverResponse.Header().Get("Content-Type") != "image/png" {
		t.Fatal("cover bytes or headers changed", coverResponse.Header())
	}
	foreignBook, err := shelf.Upload(context.Background(), 3, "another-user.pdf", bytes.NewReader(pdf))
	if err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{"file", "cover"} {
		send("GET", fmt.Sprintf("/%d/%s", foreignBook.ID, endpoint), "", nil, 404)
	}
	const jsonType = "application/json"
	send("PATCH", fmt.Sprintf("/%d", foreignBook.ID), jsonType, strings.NewReader(`{"title":"OTHER","reading_status":"reading","version":1}`), 404)
	edit := `{"title":"已改名","authors":"测试作者","reading_status":"reading","version":1}`
	send("PATCH", path, jsonType, strings.NewReader(edit), 200)
	send("PATCH", path, jsonType, strings.NewReader(edit), 409)
	reading := send("GET", "?status=reading", "", nil, 200)
	if !strings.Contains(reading.Body.String(), "已改名") || !strings.Contains(reading.Body.String(), `"total":1`) {
		t.Fatal(reading.Body)
	}
	send("POST", path+"/trash", jsonType, strings.NewReader(`{"version":2}`), 200)
	send("GET", path+"/file", "", nil, 404)
	trash := send("GET", "?view=trash", "", nil, 200)
	if !strings.Contains(trash.Body.String(), "已改名") || !strings.Contains(trash.Body.String(), `"total":1`) {
		t.Fatal(trash.Body)
	}
	send("POST", path+"/restore", jsonType, strings.NewReader(`{"version":3}`), 200)
	send("GET", path+"/file", "", nil, 200)
	send("POST", path+"/purge", jsonType, strings.NewReader(`{"version":4,"confirm":true}`), 409)
	send("POST", path+"/trash", jsonType, strings.NewReader(`{"version":4}`), 200)
	send("POST", path+"/purge", jsonType, strings.NewReader(`{"version":5}`), 400)
	send("POST", path+"/purge", jsonType, strings.NewReader(`{"version":5,"confirm":true}`), 200)
	reupload := upload("测试.PDF", pdf, 201)
	if reupload.ID == pdfBook.ID {
		t.Fatal("deleted file ID reused")
	}

	req := httptest.NewRequest("POST", root, http.NoBody)
	req.Header.Set("Origin", "https://other.example")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != 403 {
		t.Fatal("cross-origin upload accepted", res.Code)
	}
	users := service.NewUserService(repository.NewUserRepository(fixture.db))
	prod := NewRouter(config.Config{Environment: "production"}, handler, fstest.MapFS{}, users)
	res = httptest.NewRecorder()
	prod.ServeHTTP(res, httptest.NewRequest("GET", root, nil))
	if res.Code != 401 {
		t.Fatal("unauthenticated shelf accepted", res.Code)
	}
}

func shelfEPUBFixture(t *testing.T) ([]byte, []byte) {
	t.Helper()
	var cover bytes.Buffer
	if err := png.Encode(&cover, image.NewRGBA(image.Rect(0, 0, 6, 8))); err != nil {
		t.Fatal(err)
	}
	var file bytes.Buffer
	writer := zip.NewWriter(&file)
	for _, entry := range []struct{ name, body string }{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container><rootfiles><rootfile full-path="OPS/book.opf"/></rootfiles></container>`},
		{"OPS/book.opf", `<package xmlns:dc="http://purl.org/dc/elements/1.1/"><metadata><dc:title>EPUB 合成书</dc:title><dc:creator>合成作者</dc:creator></metadata><manifest><item id="art" href="cover%20image.png" properties="cover-image"/></manifest></package>`},
		{"OPS/cover image.png", cover.String()},
	} {
		handle, err := writer.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(handle, entry.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return file.Bytes(), cover.Bytes()
}
