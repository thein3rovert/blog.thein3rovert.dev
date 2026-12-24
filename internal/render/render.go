// Package render is the markdown pipeline: goldmark with GFM, footnotes,
// typographer, auto heading IDs, chroma syntax highlighting, external-link
// hardening, and relative ./images/ path rewriting.
package render

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Heading represents one entry for a post's table of contents.
type Heading struct {
	Depth int
	ID    string
	Text  string
}

type Renderer struct {
	md goldmark.Markdown
}

// New builds the full markdown rendering pipeline with Chroma highlighting.
func New() *Renderer {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.Typographer,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(
				util.Prioritized(externalLinksTransformer{}, 100),
				util.Prioritized(relativeImagesTransformer{}, 110),
			),
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(),
			renderer.WithNodeRenderers(
				util.Prioritized(&codeBlockRenderer{
					formatter: chromahtml.New(
						chromahtml.WithClasses(true),
						chromahtml.PreventSurroundingPre(true),
					),
					style: chromaStyle(),
				}, 100),
			),
		),
	)
	return &Renderer{md: md}
}

// NewPlain builds a pipeline without syntax highlighting, suitable for RSS
// feeds and sanitized plain contexts. Still rewrites ./images/ to /blog-images/.
func NewPlain() *Renderer {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.Typographer,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(
				util.Prioritized(relativeImagesTransformer{}, 110),
			),
		),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
	return &Renderer{md: md}
}

// Markdown renders src to HTML and extracts h2+ headings.
func (r *Renderer) Markdown(src []byte) (string, []Heading, error) {
	doc := r.md.Parser().Parse(text.NewReader(src))
	headings := collectHeadings(doc, src)
	var buf bytes.Buffer
	if err := r.md.Renderer().Render(&buf, src, doc); err != nil {
		return "", nil, err
	}
	return buf.String(), headings, nil
}

// MarkdownTo renders src directly to w.
func (r *Renderer) MarkdownTo(w io.Writer, src []byte) error {
	return r.md.Convert(src, w)
}

// RewriteImagePath converts post-relative image paths (./images/foo.png or
// images/foo.png) into root-relative static URLs (/blog-images/foo.png).
func RewriteImagePath(dest string) string {
	switch {
	case strings.HasPrefix(dest, "./images/"):
		return "/blog-images/" + strings.TrimPrefix(dest, "./images/")
	case strings.HasPrefix(dest, "images/"):
		return "/blog-images/" + strings.TrimPrefix(dest, "images/")
	default:
		return dest
	}
}

type codeBlockRenderer struct {
	formatter *chromahtml.Formatter
	style     *chroma.Style
}

func (r *codeBlockRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCodeBlock)
}

func (r *codeBlockRenderer) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)

	var code strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		code.Write(line.Value(source))
	}

	lang := strings.TrimSpace(string(n.Language(source)))
	lexer := lexers.Get(lang)
	if lexer == nil {
		lang = "text"
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)
	iterator, err := lexer.Tokenise(nil, code.String())
	if err != nil {
		return ast.WalkStop, err
	}

	w.WriteString(`<div class="code-block">`)
	w.WriteString(`<button type="button" class="code-copy-btn" aria-label="Copy code" title="Copy code">`)
	w.WriteString(`<svg class="icon-copy" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path></svg>`)
	w.WriteString(`<svg class="icon-check" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="20 6 9 17 4 12"></polyline></svg>`)
	w.WriteString(`</button>`)
	fmt.Fprintf(w, "<pre tabindex=\"0\" class=\"chroma\"><code class=\"language-%s\">", lang)
	if err := r.formatter.Format(w, r.style, iterator); err != nil {
		return ast.WalkStop, err
	}
	w.WriteString("</code></pre></div>\n")
	return ast.WalkContinue, nil
}

// externalLinksTransformer adds target="_blank" and rel="noopener noreferrer"
// to absolute http(s) links.
type externalLinksTransformer struct{}

func (externalLinksTransformer) Transform(node *ast.Document, reader text.Reader, pc parser.Context) {
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if link, ok := n.(*ast.Link); ok {
			dest := string(link.Destination)
			if strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://") {
				link.SetAttributeString("target", []byte("_blank"))
				link.SetAttributeString("rel", []byte("noopener noreferrer"))
			}
		}
		return ast.WalkContinue, nil
	})
}

// relativeImagesTransformer rewrites post-relative ./images/... links to
// /blog-images/... so embedded static assets serve them directly.
type relativeImagesTransformer struct{}

func (relativeImagesTransformer) Transform(node *ast.Document, reader text.Reader, pc parser.Context) {
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if img, ok := n.(*ast.Image); ok {
			rewritten := RewriteImagePath(string(img.Destination))
			img.Destination = []byte(rewritten)
			img.SetAttributeString("loading", []byte("lazy"))
		}
		return ast.WalkContinue, nil
	})
}

func collectHeadings(doc ast.Node, src []byte) []Heading {
	var out []Heading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok || h.Level < 2 {
			return ast.WalkContinue, nil
		}
		id := headingID(h)
		if id == "" {
			return ast.WalkContinue, nil
		}
		out = append(out, Heading{Depth: h.Level, ID: id, Text: nodeText(h, src)})
		return ast.WalkContinue, nil
	})
	return out
}

func headingID(h *ast.Heading) string {
	for _, attr := range h.Attributes() {
		if string(attr.Name) == "id" {
			if s, ok := attr.Value.([]byte); ok {
				return string(s)
			}
		}
	}
	return ""
}

func nodeText(n ast.Node, src []byte) string {
	var sb strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			if t, ok := c.(*ast.Text); ok {
				sb.Write(t.Segment.Value(src))
			}
		}
		return ast.WalkContinue, nil
	})
	return sb.String()
}
