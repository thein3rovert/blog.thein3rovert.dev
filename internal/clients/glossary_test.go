package clients_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"blog.thein3rovert.dev/internal/clients"
)

func TestGlossaryClientFetchAndCachedFallback(t *testing.T) {
	// First fetch with unreachable server (no cache yet) must return an error.
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := dead.URL
	dead.Close()

	deadClient := clients.NewGlossaryClient(deadURL)
	if _, _, err := deadClient.FetchGlossaries(context.Background()); err == nil {
		t.Fatalf("expected error on first fetch against unreachable server")
	}

	// Live server returning a valid /api/glossary payload.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/glossary" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"glossaries": [{
				"name": "Network Glossary",
				"updated": "2026-11-25",
				"terms": [{
					"title": "Access VLAN",
					"short_meaning": "assign a port to one VLAN",
					"full_title": "Access VLAN (switchport access vlan) | assign a port to one VLAN",
					"category": "Networking basics",
					"date": "2026-11-25",
					"also": ["switchport access vlan"],
					"related": [{"label": "Port", "anchor": "port"}],
					"body": "- **What it is:** an access port belongs to one VLAN.",
					"line": 10,
					"example": {
						"title": "Example",
						"body": "switchport access vlan 20"
					}
				}]
			}]
		}`))
	}))

	c := clients.NewGlossaryClient(srv.URL)
	feed, stale, err := c.FetchGlossaries(context.Background())
	if err != nil {
		t.Fatalf("FetchGlossaries live: %v", err)
	}
	if stale {
		t.Fatalf("expected stale=false on live fetch")
	}
	if len(feed.Glossaries) != 1 || len(feed.Glossaries[0].Terms) != 1 {
		t.Fatalf("unexpected decoded feed: %+v", feed)
	}
	term := feed.Glossaries[0].Terms[0]
	if term.Title != "Access VLAN" || term.Example == nil || term.Example.Title != "Example" {
		t.Fatalf("unexpected term: %+v", term)
	}
	if len(term.Also) != 1 || term.Also[0] != "switchport access vlan" {
		t.Fatalf("unexpected also: %+v", term.Also)
	}
	if len(term.Related) != 1 || term.Related[0] != (clients.RelatedLink{Label: "Port", Anchor: "port"}) {
		t.Fatalf("unexpected related: %+v", term.Related)
	}

	// Shut down server: second fetch should return the cached feed with stale=true.
	srv.Close()
	cached, stale, err := c.FetchGlossaries(context.Background())
	if err != nil {
		t.Fatalf("FetchGlossaries cached fallback: %v", err)
	}
	if !stale {
		t.Fatalf("expected stale=true on cached fallback")
	}
	if len(cached.Glossaries) != 1 || cached.Glossaries[0].Terms[0].Title != "Access VLAN" {
		t.Fatalf("unexpected cached feed: %+v", cached)
	}
}
