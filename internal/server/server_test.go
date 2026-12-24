package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"blog.thein3rovert.dev/assets"
	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/server"
)

func TestServerRoutes(t *testing.T) {
	srv, err := server.New(server.Options{
		Dev:     false,
		Static:  assets.Static(),
		Content: content.Embedded(),
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	okRoutes := []struct {
		path        string
		wantContain string
	}{
		{"/", "HI, I'M SAMAD."},
		{"/about", "About"},
		{"/about/", "About"},
		{"/blog", "terminal-listing"},
		{"/blog/", "terminal-listing"},
		{"/terminal", "terminal-listing"},
		{"/now", "prose"},
		{"/career", "prose"},
		{"/posts", "Posts"},
		{"/posts/nixos/agent-as-code", "Agent as Code"},
		{"/posts/nixos/building--my-first-nix-package", "My first nix package"},
		{"/posts/nixos/worrying---maybe-its-not-the-enemy/", "Worrying Not the Enemy"},
		{"/tags", "Tags"},
		{"/tags/nixos/", "#nixos"},
		{"/rss.xml", "<rss version=\"2.0\""},
		{"/feed.xml", "<rss version=\"2.0\""},
		{"/sitemap-index.xml", "<sitemapindex"},
		{"/sitemap-0.xml", "<urlset"},
		{"/robots.txt", "Sitemap:"},
		{"/css/chroma.css", ".chroma"},
		{"/css/site.css", "IoskeleyMono"},
		{"/blog-images/clan.png", ""},
		{"/search", "Search"},
		{"/search?q=nixos", "results for"},
		{"/search?q=terraform", "Vault"},
		{"/search?q=no-such-term-xyz-999", "No matching posts found"},
		{"/healthz", "ok"},
	}

	for _, tc := range okRoutes {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: status %d, want 200", tc.path, rec.Code)
			continue
		}
		if tc.wantContain != "" && !strings.Contains(rec.Body.String(), tc.wantContain) {
			t.Errorf("GET %s: body missing %q", tc.path, tc.wantContain)
		}
	}

	// Dynamic OG PNG endpoint must return a valid PNG image.
	ogReq := httptest.NewRequest(http.MethodGet, "/og-image/nixos/agent-as-code.png", nil)
	ogRec := httptest.NewRecorder()
	srv.ServeHTTP(ogRec, ogReq)
	if ogRec.Code != http.StatusOK {
		t.Errorf("GET /og-image/nixos/agent-as-code.png: status %d, want 200", ogRec.Code)
	}
	if ct := ogRec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("GET /og-image/nixos/agent-as-code.png: Content-Type %q, want image/png", ct)
	}
	if len(ogRec.Body.Bytes()) < 8 || string(ogRec.Body.Bytes()[:4]) != "\x89PNG" {
		t.Errorf("GET /og-image/nixos/agent-as-code.png: response is not a valid PNG")
	}

	// Unknown route must return HTTP 404 with custom 404 page.
	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /does-not-exist: status %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "404 | Oops something went wrong") {
		t.Errorf("GET /does-not-exist: expected 404 template body")
	}
}
