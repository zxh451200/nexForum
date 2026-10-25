package publicportal

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nexforum--git/core"
)

func TestParsePageParams(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		query    string
		wantPage int
		wantSize int
	}{
		{query: "", wantPage: 1, wantSize: 20},
		{query: "page=2&pageSize=50", wantPage: 2, wantSize: 50},
		{query: "page=0&pageSize=0", wantPage: 1, wantSize: 20},
		{query: "page=-3&pageSize=999", wantPage: 1, wantSize: 50},
		{query: "page=abc&pageSize=xyz", wantPage: 1, wantSize: 20},
	}
	for _, tc := range cases {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/?"+tc.query, nil)
		page, size := parsePageParams(c)
		if page != tc.wantPage || size != tc.wantSize {
			t.Errorf("parsePageParams(%q) = %d,%d want %d,%d", tc.query, page, size, tc.wantPage, tc.wantSize)
		}
	}
}

func TestRobotsHandlerHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	h := newHandler(&core.Deps{})
	e.GET("/robots.txt", h.Robots)

	req := httptest.NewRequest(http.MethodGet, "http://forum.example.com/robots.txt", nil)
	req.Host = "forum.example.com"
	req.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Fatalf("content-type = %q", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "public, max-age=60" {
		t.Fatalf("cache-control = %q", cc)
	}
	if v := w.Header().Get("X-Content-Type-Options"); v != "nosniff" {
		t.Fatalf("x-content-type-options = %q", v)
	}
	if body := w.Body.String(); !strings.Contains(body, "Sitemap: https://forum.example.com/sitemap.xml") {
		t.Fatalf("robots body = %q", body)
	}
}

func TestNotFoundHTMLHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	e := gin.New()
	h := newHandler(&core.Deps{})
	e.GET("/missing", h.notFoundHTML)

	w := httptest.NewRecorder()
	e.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://forum.example.com/missing", nil))

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("content-type = %q", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("cache-control = %q", cc)
	}
	if body := w.Body.String(); !strings.Contains(body, "noindex, nofollow") {
		t.Fatalf("404 body should be noindex")
	}
}
