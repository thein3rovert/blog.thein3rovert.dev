package render

import (
	"bytes"
	"html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

var (
	richMD = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.Typographer,
		),
		goldmark.WithRendererOptions(
			gmhtml.WithUnsafe(),
		),
	)
	mermaidBlockRe = regexp.MustCompile(`(?s)<pre><code class="language-mermaid">(.*?)</code></pre>`)
	audioLinkRe    = regexp.MustCompile(`<p><a href="([^"]+\.(?:mp3|m4a|ogg|oga|wav|webm|flac)(?:\?[^"]*)?)">([^<]*)</a></p>`)
)

// RenderNowMarkdown renders dynamic /now markdown with support for images,
// inline SVGs, Mermaid fenced code blocks, and standalone audio links
// auto-wrapped as styled Ardoise <audio controls> players.
func RenderNowMarkdown(src string) (string, bool) {
	if strings.TrimSpace(src) == "" {
		return "", false
	}
	var buf bytes.Buffer
	if err := richMD.Convert([]byte(src), &buf); err != nil {
		return "<p>" + html.EscapeString(src) + "</p>", false
	}
	out := buf.String()

	hasMermaid := false
	out = mermaidBlockRe.ReplaceAllStringFunc(out, func(match string) string {
		hasMermaid = true
		sub := mermaidBlockRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		return `<div class="diagram-box"><div class="mermaid">` + sub[1] + `</div></div>`
	})

	out = audioLinkRe.ReplaceAllStringFunc(out, func(match string) string {
		sub := audioLinkRe.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		href := sub[1]
		label := strings.TrimSpace(sub[2])
		caption := ""
		if label != "" && label != href {
			caption = `<div class="audio-caption">` + label + `</div>`
		}
		return `<div class="audio-card">` + caption + `<audio controls preload="metadata" src="` + href + `"></audio></div>`
	})

	return out, hasMermaid
}
