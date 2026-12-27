package render_test

import (
	"bytes"
	"strings"
	"testing"

	"blog.thein3rovert.dev/internal/render"
)

func TestMarkdownPipeline(t *testing.T) {
	r := render.New()
	src := []byte(`## Hello World

Check out [NixOS](https://nixos.org) and ![screenshot](./images/clan.png).

` + "```go\npackage main\nfunc main() {}\n```" + `
`)
	html, headings, err := r.Markdown(src)
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if len(headings) != 1 || headings[0].ID != "hello-world" || headings[0].Text != "Hello World" {
		t.Errorf("unexpected headings: %+v", headings)
	}
	if !strings.Contains(html, `target="_blank"`) || !strings.Contains(html, `rel="noopener noreferrer"`) {
		t.Errorf("expected external link attributes in %q", html)
	}
	if !strings.Contains(html, `src="/blog-images/clan.png"`) {
		t.Errorf("expected rewritten image path in %q", html)
	}
	if !strings.Contains(html, `class="chroma"`) || !strings.Contains(html, `class="language-go"`) || !strings.Contains(html, `class="code-copy-btn"`) {
		t.Errorf("expected chroma code block with copy button markup in %q", html)
	}
}

func TestWriteChromaCSS(t *testing.T) {
	var buf bytes.Buffer
	if err := render.WriteChromaCSS(&buf); err != nil {
		t.Fatalf("WriteChromaCSS: %v", err)
	}
	css := buf.String()
	for _, want := range []string{".chroma", "--syn-keyword", "--syn-string", "--color-code-bg"} {
		if !strings.Contains(css, want) {
			t.Errorf("expected %q in generated chroma CSS", want)
		}
	}
}

func TestRenderNowMarkdown(t *testing.T) {
	src := "```mermaid\ngraph LR\n  A-->B\n```\n\n[Voice note](/now/files/clip.m4a)\n"
	html, hasMermaid := render.RenderNowMarkdown(src)
	if !hasMermaid {
		t.Fatalf("expected hasMermaid=true")
	}
	if !strings.Contains(html, `class="mermaid"`) || !strings.Contains(html, `<audio controls`) {
		t.Errorf("unexpected rendered /now HTML: %s", html)
	}
}
