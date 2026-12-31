package pages_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/render"
	"blog.thein3rovert.dev/ui/pages"
)

func TestRenderCorePages(t *testing.T) {
	store, err := content.Load(content.Embedded(), render.New())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	var homeBuf bytes.Buffer
	if err := pages.Home(store.TotalWordCount(), false).Render(context.Background(), &homeBuf); err != nil {
		t.Fatalf("Home render: %v", err)
	}
	homeHTML := homeBuf.String()
	for _, want := range []string{"HI, I'M SAMAD.", "blinking-title", "scaleAscii", "theme-cycle-btn", "__cycleTheme", "/css/site.css", `data-theme="ardoise-dark"`, "gruvbox"} {
		if !strings.Contains(homeHTML, want) {
			t.Errorf("Home HTML missing %q", want)
		}
	}
	for _, removed := range []string{"ardoise-light", "good-enough", "one-dark"} {
		if strings.Contains(homeHTML, removed) {
			t.Errorf("Home HTML should not contain removed theme %q", removed)
		}
	}

	var postBuf bytes.Buffer
	if err := pages.Post(store.Posts[0], false).Render(context.Background(), &postBuf); err != nil {
		t.Fatalf("Post render: %v", err)
	}
	postHTML := postBuf.String()
	// Posts[0].Title may contain ' (HTML-encoded as &#39; in output), so
	// only assert the raw title substring when it survives encoding.
	postWants := []string{"to-top-btn", "IntersectionObserver"}
	if !strings.Contains(store.Posts[0].Title, "'") {
		postWants = append(postWants, store.Posts[0].Title)
	}
	for _, want := range postWants {
		if !strings.Contains(postHTML, want) {
			t.Errorf("Post HTML missing %q", want)
		}
	}
}

func TestGlossaryShortNames(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"Kubernetes Glossary", "Kubernetes"},
		{"Network Glossary", "Network"},
		{"Glossary", "Glossary"},
		{"Field Notes", "Field Notes"},
		{"  Spaced Glossary  ", "Spaced"},
	}

	for _, tc := range cases {
		var buf bytes.Buffer
		sections := []pages.GlossarySection{
			{GlossaryName: tc.input},
		}
		if err := pages.GlossaryPage(sections, false, 0, false).Render(context.Background(), &buf); err != nil {
			t.Fatalf("GlossaryPage(%q) render: %v", tc.input, err)
		}
		wantSpan := `<span class="glossary-section-title">` + tc.want + `</span>`
		if !strings.Contains(buf.String(), wantSpan) {
			t.Errorf("GlossaryPage(%q): missing %q", tc.input, wantSpan)
		}
	}
}

func TestBlogWindowTitle(t *testing.T) {
	var buf bytes.Buffer
	if err := pages.Blog("/blog", "Blog", nil, 0, false).Render(context.Background(), &buf); err != nil {
		t.Fatalf("Blog render: %v", err)
	}
	html := buf.String()

	for _, want := range []string{
		`id="term-win-title"`,
		`class="term-win-title"`,
		`aria-labelledby="term-win-title"`,
		`getElementById("term-win-title")`,
		`titleEl.textContent = fetchedTitle;`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Blog HTML missing %q", want)
		}
	}
	for _, unwanted := range []string{
		`"~" +`,
		`term-win-path`,
	} {
		if strings.Contains(html, unwanted) {
			t.Errorf("Blog HTML must not contain %q", unwanted)
		}
	}
}
