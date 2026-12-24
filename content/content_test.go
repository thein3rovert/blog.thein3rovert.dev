package content_test

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"time"

	"blog.thein3rovert.dev/assets"
	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/render"
)

func TestLoadEmbeddedContent(t *testing.T) {
	store, err := content.Load(content.Embedded(), render.New())
	if err != nil {
		t.Fatalf("Load embedded content: %v", err)
	}

	if got := len(store.Posts); got != 26 {
		t.Fatalf("expected 26 posts, got %d", got)
	}
	if _, ok := store.PageBySlug["now"]; !ok {
		t.Errorf("expected embedded page 'now'")
	}
	if _, ok := store.PageBySlug["career"]; !ok {
		t.Errorf("expected embedded page 'career'")
	}

	// Verify Astro github-slugger compatibility for all special-character filenames.
	wantSlugs := []string{
		"nixos/building-a-self-hosted-github-runner",
		"nixos/building--my-first-nix-package",
		"nixos/from-20-minute-to-1-minute",
		"nixos/from-simple-to-modular---nginx",
		"nixos/integrating-clan-into-my-nixos-homelab---a-tinkering-journey",
		"nixos/worrying---maybe-its-not-the-enemy",
		"nixos/agent-as-code",
		"nixos/colmena",
	}
	for _, slug := range wantSlugs {
		if _, ok := store.BySlug[slug]; !ok {
			t.Errorf("missing expected Astro-compatible slug %q", slug)
		}
	}

	// Verify every post has positive word count and non-empty HTML.
	for _, p := range store.Posts {
		if p.WordCount <= 0 {
			t.Errorf("post %q has non-positive word count: %d", p.Slug, p.WordCount)
		}
		if strings.TrimSpace(p.HTML) == "" {
			t.Errorf("post %q rendered empty HTML", p.Slug)
		}
	}

	// Verify all rewritten /blog-images/... references exist in embedded assets.
	imgRe := regexp.MustCompile(`src="(/blog-images/[^"]+)"`)
	staticFS := assets.Static()
	for _, p := range store.Posts {
		for _, m := range imgRe.FindAllStringSubmatch(p.HTML, -1) {
			assetPath := strings.TrimPrefix(m[1], "/")
			if _, err := fs.Stat(staticFS, assetPath); err != nil {
				t.Errorf("post %q references missing embedded image %q: %v", p.Slug, m[1], err)
			}
		}
		if p.CoverImage != nil && strings.HasPrefix(p.CoverImage.Src, "/") {
			assetPath := strings.TrimPrefix(p.CoverImage.Src, "/")
			if _, err := fs.Stat(staticFS, assetPath); err != nil {
				t.Errorf("post %q coverImage missing embedded asset %q: %v", p.Slug, p.CoverImage.Src, err)
			}
		}
	}
}

func TestParseDateVariants(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
	}{
		{"25 october 2026", time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)},
		{"18 Febuary 2026", time.Date(2026, 2, 18, 0, 0, 0, 0, time.UTC)},
		{"14 Mar 2026", time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)},
		{"6 December 2024", time.Date(2024, 12, 6, 0, 0, 0, 0, time.UTC)},
		{"2025-07-21T10:55:00Z", time.Date(2025, 7, 21, 10, 55, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		got, err := content.ParseDate(tc.in)
		if err != nil {
			t.Errorf("ParseDate(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if !got.Equal(tc.want) {
			t.Errorf("ParseDate(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
