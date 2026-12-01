package httpapi

import (
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"learnos/internal/auth"
	"learnos/internal/config"
	"learnos/internal/model"
	"learnos/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	shelfOPDSPath    = "/api/v1/library/bookshelf/opds"
	opdsNavigation   = "application/atom+xml;profile=opds-catalog;kind=navigation"
	opdsAcquisition  = "application/atom+xml;profile=opds-catalog;kind=acquisition"
	opdsOpenSearch   = "application/opensearchdescription+xml"
	opdsXMLNamespace = "http://www.w3.org/2005/Atom"
	opdsCatalogTitle = "LearnOS 私人书库"
)

func (h *Handler) mountShelfOPDS(router *gin.Engine, cfg config.Config) {
	catalog := router.Group(shelfOPDSPath, h.shelfOPDSAuth(cfg))
	catalog.GET("", shelfOPDSRoot)
	catalog.GET("/all", h.shelfOPDSBooks("全部书籍", "", "title", false))
	catalog.GET("/recent", h.shelfOPDSBooks("最近添加", "", "recent", false))
	catalog.GET("/epub", h.shelfOPDSBooks("EPUB", "epub", "title", false))
	catalog.GET("/pdf", h.shelfOPDSBooks("PDF", "pdf", "title", false))
	catalog.GET("/search", h.shelfOPDSBooks("搜索书籍", "", "title", true))
	catalog.GET("/opensearch.xml", shelfOPDSSearchDescription)
	file := func(c *gin.Context) { h.sendShelfFile(c, true) }
	catalog.GET("/books/:book/file", file)
	catalog.HEAD("/books/:book/file", file)
	catalog.GET("/books/:book/cover", h.shelfCover)
	catalog.HEAD("/books/:book/cover", h.shelfCover)
}

func (h *Handler) shelfOPDSAuth(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Vary", "Authorization")
		origin, allowed := shelfOPDSOrigin(c.Request, cfg)
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "OPDS requires HTTPS outside localhost"})
			return
		}
		username, token, ok := c.Request.BasicAuth()
		if ok && username == "learnos" {
			principal, err := h.AuthenticateAPIToken(c.Request.Context(), token)
			if err == nil && principal.Allows(model.TokenScopeBookshelfRead) {
				c.Request = c.Request.WithContext(auth.WithPrincipal(c.Request.Context(), principal))
				c.Set(shelfOPDSPath, origin)
				c.Next()
				return
			}
		}
		c.Header("WWW-Authenticate", `Basic realm="LearnOS OPDS"`)
		c.AbortWithStatus(http.StatusUnauthorized)
	}
}

func shelfOPDSOrigin(request *http.Request, cfg config.Config) (string, bool) {
	u, err := url.Parse("//" + request.Host)
	if err != nil || u.Host != request.Host || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	if request.TLS != nil {
		return "https://" + u.Host, true
	}
	remoteHost, _, _ := net.SplitHostPort(request.RemoteAddr)
	peer, _ := netip.ParseAddr(remoteHost)
	proto := request.Header.Values("X-Forwarded-Proto")
	if len(proto) == 1 && strings.EqualFold(proto[0], "https") {
		for _, prefix := range cfg.OPDSTrustedProxies {
			if prefix.Contains(peer) || prefix.Contains(peer.Unmap()) {
				// The trusted proxy must overwrite X-Forwarded-Proto and preserve Host.
				return "https://" + u.Host, true
			}
		}
	}
	hostIP, _ := netip.ParseAddr(u.Hostname())
	localhost := peer.IsLoopback() && (strings.EqualFold(u.Hostname(), "localhost") || hostIP.IsLoopback())
	forwarded := len(proto) > 0 || request.Header.Get("Forwarded") != "" ||
		request.Header.Get("X-Forwarded-For") != "" || request.Header.Get("X-Forwarded-Host") != ""
	if cfg.OPDSAllowHTTP || localhost && !forwarded {
		return "http://" + u.Host, true
	}
	return "", false
}

type opdsLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type opdsAuthor struct {
	Name string `xml:"name"`
}

type opdsEntry struct {
	ID        string      `xml:"id"`
	Title     string      `xml:"title"`
	Updated   string      `xml:"updated"`
	Author    *opdsAuthor `xml:"author,omitempty"`
	Summary   string      `xml:"summary,omitempty"`
	Publisher string      `xml:"dc:publisher,omitempty"`
	Links     []opdsLink  `xml:"link"`
}

type opdsFeed struct {
	XMLName xml.Name    `xml:"feed"`
	XMLNS   string      `xml:"xmlns,attr"`
	DC      string      `xml:"xmlns:dc,attr"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Author  opdsAuthor  `xml:"author"`
	Links   []opdsLink  `xml:"link"`
	Entries []opdsEntry `xml:"entry"`
}

func opdsURL(c *gin.Context, path string) string {
	return c.GetString(shelfOPDSPath) + path
}

func newOPDSFeed(c *gin.Context, title, kind, self string, updated time.Time) opdsFeed {
	return opdsFeed{
		XMLNS: opdsXMLNamespace, DC: "http://purl.org/dc/terms/",
		ID: self, Title: title, Updated: updated.UTC().Format(time.RFC3339),
		Author: opdsAuthor{Name: "LearnOS"},
		Links: []opdsLink{
			{Rel: "self", Href: self, Type: kind},
			{Rel: "start", Href: opdsURL(c, shelfOPDSPath), Type: opdsNavigation},
			{Rel: "search", Href: opdsURL(c, shelfOPDSPath+"/opensearch.xml"), Type: opdsOpenSearch},
		},
	}
}

func shelfOPDSRoot(c *gin.Context) {
	root := opdsURL(c, shelfOPDSPath)
	feed := newOPDSFeed(c, opdsCatalogTitle, opdsNavigation, root, time.Now())
	for _, section := range []struct{ path, title string }{
		{"/all", "全部书籍"}, {"/recent", "最近添加"}, {"/epub", "EPUB"}, {"/pdf", "PDF"},
	} {
		href := root + section.path
		feed.Entries = append(feed.Entries, opdsEntry{
			ID: href, Title: section.title, Updated: feed.Updated,
			Links: []opdsLink{{Rel: "subsection", Href: href, Type: opdsAcquisition}},
		})
	}
	writeOPDS(c, opdsNavigation, feed)
}

func (h *Handler) shelfOPDSBooks(title, format, order string, search bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := projectUserID(c)
		if !ok {
			return
		}
		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil {
			shelfError(c, service.ErrShelfInput)
			return
		}
		var q string
		if search {
			q = strings.TrimSpace(c.Query("q"))
		}
		rows, total, err := h.shelf.Catalog(c.Request.Context(), user, q, format, order, page)
		if err != nil {
			shelfError(c, err)
			return
		}
		params := url.Values{}
		if q != "" {
			params.Set("q", q)
		}
		link := func(number int) string {
			params.Set("page", strconv.Itoa(number))
			return opdsURL(c, c.Request.URL.Path+"?"+params.Encode())
		}
		var updated time.Time
		for _, row := range rows {
			if row.UpdatedAt.After(updated) {
				updated = row.UpdatedAt
			}
		}
		if updated.IsZero() {
			updated = time.Now()
		}
		feed := newOPDSFeed(c, title, opdsAcquisition, link(page), updated)
		if page > 1 {
			feed.Links = append(feed.Links, opdsLink{Rel: "previous", Href: link(page - 1), Type: opdsAcquisition})
		}
		if int64(page*service.ShelfPageSize) < total && page < 100000 {
			feed.Links = append(feed.Links, opdsLink{Rel: "next", Href: link(page + 1), Type: opdsAcquisition})
		}
		for _, row := range rows {
			feed.Entries = append(feed.Entries, shelfOPDSEntry(c, row))
		}
		writeOPDS(c, opdsAcquisition, feed)
	}
}

func shelfOPDSEntry(c *gin.Context, row model.ShelfBook) opdsEntry {
	href := opdsURL(c, fmt.Sprintf("%s/books/%d", shelfOPDSPath, row.ID))
	entry := opdsEntry{
		ID: fmt.Sprintf("urn:learnos:bookshelf:book:%d", row.ID), Title: row.Title,
		Updated: row.UpdatedAt.UTC().Format(time.RFC3339), Summary: row.Description, Publisher: row.Publisher,
		Links: []opdsLink{{Rel: "http://opds-spec.org/acquisition", Href: href + "/file", Type: shelfBookMIME(row.Format)}},
	}
	if row.Authors != "" {
		entry.Author = &opdsAuthor{Name: row.Authors}
	}
	if row.CoverMIME != "" {
		entry.Links = append(entry.Links,
			opdsLink{Rel: "http://opds-spec.org/image", Href: href + "/cover", Type: row.CoverMIME},
			opdsLink{Rel: "http://opds-spec.org/image/thumbnail", Href: href + "/cover", Type: row.CoverMIME},
		)
	}
	return entry
}

func shelfBookMIME(format string) string {
	switch format {
	case "epub":
		return "application/epub+zip"
	case "pdf":
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

func shelfOPDSSearchDescription(c *gin.Context) {
	type searchURL struct {
		Type     string `xml:"type,attr"`
		Template string `xml:"template,attr"`
	}
	doc := struct {
		XMLName       xml.Name  `xml:"OpenSearchDescription"`
		XMLNS         string    `xml:"xmlns,attr"`
		ShortName     string    `xml:"ShortName"`
		Description   string    `xml:"Description"`
		InputEncoding string    `xml:"InputEncoding"`
		URL           searchURL `xml:"Url"`
	}{
		XMLNS: "http://a9.com/-/spec/opensearch/1.1/", ShortName: "LearnOS",
		Description: "搜索 LearnOS 私人书库", InputEncoding: "UTF-8",
		URL: searchURL{Type: opdsAcquisition, Template: opdsURL(c, shelfOPDSPath+"/search?q={searchTerms}")},
	}
	writeOPDS(c, opdsOpenSearch, doc)
}

func writeOPDS(c *gin.Context, contentType string, doc any) {
	data, err := xml.Marshal(doc)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Data(http.StatusOK, contentType+"; charset=utf-8", append([]byte(xml.Header), data...))
}
