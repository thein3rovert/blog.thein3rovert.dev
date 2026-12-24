package feed_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/feed"
	"blog.thein3rovert.dev/internal/render"
)

func TestRSSAndSitemap(t *testing.T) {
	store, err := content.Load(content.Embedded(), render.New())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	rss, err := feed.RSS(store)
	if err != nil {
		t.Fatalf("RSS: %v", err)
	}
	var parsed any
	if err := xml.Unmarshal(rss, &parsed); err != nil {
		t.Fatalf("RSS invalid XML: %v", err)
	}
	rssStr := string(rss)
	if !strings.Contains(rssStr, "https://blog.thein3rovert.dev/posts/nixos/agent-as-code") {
		t.Errorf("RSS missing expected post link")
	}
	if !strings.Contains(rssStr, "https://blog.thein3rovert.dev/blog-images/clan.png") {
		t.Errorf("RSS missing absolutized blog image URL")
	}

	sm := feed.Sitemap0([]string{"/", "/about", "/404"})
	if strings.Contains(string(sm), "/404") {
		t.Errorf("Sitemap0 must exclude /404")
	}
	if !strings.Contains(string(feed.RobotsTxt()), "Sitemap: https://blog.thein3rovert.dev/sitemap-index.xml") {
		t.Errorf("RobotsTxt missing sitemap directive")
	}
}
