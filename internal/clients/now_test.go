package clients_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"blog.thein3rovert.dev/internal/clients"
)

func TestNowClientFetchAndRewrite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/now":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"status": {"content": "- Building Polaris", "updated_at": "2026-12-27T12:00:00Z"},
				"posts": [{
					"short_id": "abc123",
					"title": "Voice Update",
					"slug": "voice-update",
					"content": "![photo](/files/a.png)\n\n[clip](/files/b.m4a)",
					"tags": "audio, homelab",
					"status": "published",
					"published_at": "2026-12-27T12:00:00Z"
				}]
			}`))
		case "/api/posts/voice-update":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"slug":"voice-update","title":"Voice Update","content":"<audio src=\"/files/b.m4a\"></audio>","published_at":"2026-12-27T12:00:00Z"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := clients.NewNowClient(srv.URL)
	feed, err := c.FetchNow(context.Background(), 10)
	if err != nil {
		t.Fatalf("FetchNow: %v", err)
	}
	if len(feed.Posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(feed.Posts))
	}
	if !strings.Contains(feed.Posts[0].Content, "(/now/files/a.png)") || !strings.Contains(feed.Posts[0].Content, "(/now/files/b.m4a)") {
		t.Errorf("expected rewritten /now/files/ URLs, got %q", feed.Posts[0].Content)
	}

	p, err := c.FetchPost(context.Background(), "voice-update")
	if err != nil {
		t.Fatalf("FetchPost: %v", err)
	}
	if !strings.Contains(p.Content, `src="/now/files/b.m4a"`) {
		t.Errorf("expected rewritten HTML src, got %q", p.Content)
	}

	if _, err := c.FetchPost(context.Background(), "missing"); err != clients.ErrNotFound {
		t.Errorf("missing post err = %v, want ErrNotFound", err)
	}
}
