package render

import (
	"io"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
)

// StyleName is the Chroma syntax highlighting theme used for code blocks.
// Gruvbox matches the blog's default dark gruvbox terminal palette.
const StyleName = "gruvbox"

func chromaStyle() *chroma.Style {
	if s := styles.Get(StyleName); s != nil {
		return s
	}
	return styles.Fallback
}

// WriteChromaCSS writes the class-based syntax highlighting stylesheet
// (served at /css/chroma.css and emitted into dist/css/chroma.css).
func WriteChromaCSS(w io.Writer) error {
	formatter := html.New(html.WithClasses(true))
	return formatter.WriteCSS(w, chromaStyle())
}
