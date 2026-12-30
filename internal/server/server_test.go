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

	// Unknown routes (including removed search routes) must return HTTP 404 with custom 404 page.
	for _, notFoundPath := range []string{"/does-not-exist", "/search", "/search?q=nixos"} {
		req := httptest.NewRequest(http.MethodGet, notFoundPath, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", notFoundPath, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "404 | Oops something went wrong") {
			t.Errorf("GET %s: expected 404 template body", notFoundPath)
		}
	}
}

func TestDynamicNowRoutes(t *testing.T) {
	polaris := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/now":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"status": {"content": "- Building Polaris", "updated_at": "2026-12-27T12:00:00Z"},
				"posts": [{
					"slug": "first-polaris-update",
					"title": "First Polaris Update",
					"content": "Listening to a clip:\n\n[Demo voice](/files/demo.m4a)\n\n` + "```mermaid\\ngraph LR\\n  A-->B\\n```" + `",
					"tags": "polaris, audio",
					"status": "published",
					"published_at": "2026-12-27T12:00:00Z"
				}]
			}`))
		case "/api/posts/first-polaris-update":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"slug":"first-polaris-update","title":"First Polaris Update","content":"[Demo voice](/files/demo.m4a)","tags":"polaris","published_at":"2026-12-27T12:00:00Z"}`))
		case "/files/demo.m4a":
			w.Header().Set("Content-Type", "audio/mp4")
			_, _ = w.Write([]byte("FAKE-M4A-BYTES"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer polaris.Close()

	srv, err := server.New(server.Options{
		Dev:       false,
		Static:    assets.Static(),
		Content:   content.Embedded(),
		NowAPIURL: polaris.URL,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// Dynamic /now renders status, audio player, rewritten /now/files/ URL, and Mermaid loader.
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/now", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /now: status %d", rec.Code)
	}
	for _, want := range []string{"Building Polaris", "First Polaris Update", `src="/now/files/demo.m4a"`, `class="mermaid"`, "mermaid.initialize"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET /now missing %q", want)
		}
	}

	// Permalink /now/{slug}
	pRec := httptest.NewRecorder()
	srv.ServeHTTP(pRec, httptest.NewRequest(http.MethodGet, "/now/first-polaris-update", nil))
	if pRec.Code != http.StatusOK || !strings.Contains(pRec.Body.String(), "First Polaris Update") {
		t.Fatalf("GET /now/first-polaris-update: status %d", pRec.Code)
	}

	// /now/rss.xml
	rssRec := httptest.NewRecorder()
	srv.ServeHTTP(rssRec, httptest.NewRequest(http.MethodGet, "/now/rss.xml", nil))
	if rssRec.Code != http.StatusOK || !strings.Contains(rssRec.Body.String(), "First Polaris Update") {
		t.Fatalf("GET /now/rss.xml: status %d", rssRec.Code)
	}

	// Proxied media /now/files/demo.m4a
	fRec := httptest.NewRecorder()
	srv.ServeHTTP(fRec, httptest.NewRequest(http.MethodGet, "/now/files/demo.m4a", nil))
	if fRec.Code != http.StatusOK || fRec.Body.String() != "FAKE-M4A-BYTES" {
		t.Fatalf("GET /now/files/demo.m4a: status=%d body=%q", fRec.Code, fRec.Body.String())
	}

	// Missing slug returns 404
	missRec := httptest.NewRecorder()
	srv.ServeHTTP(missRec, httptest.NewRequest(http.MethodGet, "/now/does-not-exist", nil))
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("GET /now/does-not-exist: status %d, want 404", missRec.Code)
	}
}

func TestDynamicGlossaryRoute(t *testing.T) {
	polaris := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/glossary" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"glossaries": [
				{
					"name": "Network Glossary",
					"updated": "2026-11-25",
					"terms": [{
						"title": "Access VLAN",
						"short_meaning": "assign a port to one VLAN",
						"full_title": "Access VLAN (switchport access vlan) | assign a port to one VLAN",
						"category": "Networking basics",
						"date": "2026-11-25",
						"also": ["switchport access vlan"],
						"related": [
							{"label": "Pod", "anchor": "pod"},
							{"label": "Unpublished Secret", "anchor": "unpublished-secret"}
						],
						"body": "- **What it is:** an access port belongs to one VLAN.\n- **Related concepts:** [Pod](#pod), [Unpublished Secret](#unpublished-secret)",
						"line": 10,
						"example": {
							"title": "Example",
							"body": "switchport access vlan 20 on user ports"
						}
					}]
				},
				{
					"name": "Kubernetes Glossary",
					"updated": "2026-12-01",
					"terms": [{
						"title": "Pod",
						"short_meaning": "smallest deployable unit",
						"full_title": "Pod | smallest deployable unit",
						"category": "Workloads",
						"date": "2026-12-01",
						"body": "- **What it is:** one or more containers sharing a network namespace.",
						"line": 5
					}]
				}
			]
		}`))
	}))

	srv, err := server.New(server.Options{
		Dev:            false,
		Static:         assets.Static(),
		Content:        content.Embedded(),
		GlossaryAPIURL: polaris.URL,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// Live fetch renders collapsible glossary sections with short names, categories, terms, markdown, and example.
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/glossary", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /glossary live: status %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<details class="glossary-section mb-3">`,
		`class="glossary-section-summary"`,
		`class="glossary-section-chevron"`,
		`<template class="glossary-popup-src" data-title="Network">`,
		`<template class="glossary-popup-src" data-title="Kubernetes">`,
		`id="gloss-pop-backdrop"`,
		`id="gloss-pop-win"`,
		`id="gloss-pop-close"`,
		`closest(".glossary-section-summary")`,
		`class="glossary-section-body"`,
		`class="glossary-section-count"`,
		`class="glossary-section-updated"`,
		`glossary-section-title">Network<`,
		`glossary-section-title">Kubernetes<`,
		`1 term`,
		`<details class="glossary-term" id="term-access-vlan">`,
		`<details class="glossary-term" id="term-pod">`,
		`<button type="button" class="glossary-pill" data-target="term-pod" data-slug="pod" data-section="Kubernetes">Pod</button>`,
		`<span class="glossary-pill is-missing" aria-disabled="true">Unpublished Secret</span>`,
		`<template class="gloss-rel-src" data-slug="pod">`,
		`id="gloss-rel-preview"`,
		`class="glossary-term-summary"`,
		`class="glossary-term-chevron"`,
		`class="glossary-term-body"`,
		"Networking basics",
		"Access VLAN",
		"assign a port to one VLAN",
		"<strong>What it is:</strong>",
		"switchport access vlan 20 on user ports",
		"Pod",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("GET /glossary live missing %q", want)
		}
	}
	for _, unwanted := range []string{
		"<details open",
		">Kubernetes Glossary<",
		">Network Glossary<",
		"<strong>Related concepts:</strong>",
		`data-slug="unpublished-secret"`,
	} {
		if strings.Contains(body, unwanted) {
			t.Errorf("GET /glossary live must not contain %q", unwanted)
		}
	}

	// Shut Polaris down: /glossary must still return 200 using the cached feed.
	polaris.Close()
	cachedRec := httptest.NewRecorder()
	srv.ServeHTTP(cachedRec, httptest.NewRequest(http.MethodGet, "/glossary", nil))
	if cachedRec.Code != http.StatusOK {
		t.Fatalf("GET /glossary cached: status %d, want 200", cachedRec.Code)
	}
	if !strings.Contains(cachedRec.Body.String(), "Access VLAN") {
		t.Errorf("GET /glossary cached missing Access VLAN")
	}
}
