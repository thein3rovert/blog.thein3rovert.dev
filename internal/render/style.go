package render

import (
	"io"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
)

// StyleName is the fallback Chroma style used during token formatting.
const StyleName = "gruvbox"

func chromaStyle() *chroma.Style {
	if s := styles.Get(StyleName); s != nil {
		return s
	}
	return styles.Fallback
}

// chromaVarCSS maps Chroma token classes to semantic CSS custom properties so
// code blocks adapt automatically to every theme (Ardoise Dark, Ardoise Light,
// Gruvbox, Good Enough, One Dark). Fallbacks match Ardoise Dark high-contrast.
const chromaVarCSS = `/* Theme-aware Chroma syntax highlighting (Ardoise Dark default) */
.bg { color: var(--syn-text, #d6d1c7); background-color: var(--color-code-bg, #1b2128); }
.chroma { color: var(--syn-text, #d6d1c7); background-color: var(--color-code-bg, #1b2128); }
.chroma .lnlinks { outline: none; text-decoration: none; color: inherit; }
.chroma .lntd { vertical-align: top; padding: 0; margin: 0; border: 0; }
.chroma .lntable { border-spacing: 0; padding: 0; margin: 0; border: 0; }
.chroma .hl { background-color: var(--syn-hl, rgba(219, 181, 124, 0.12)); }
.chroma .lnt, .chroma .ln { white-space: pre; -webkit-user-select: none; user-select: none; margin-right: 0.4em; padding: 0 0.4em; color: var(--syn-comment, #78828c); }
.chroma .line { display: flex; }

/* Keywords & Types */
.chroma .k, .chroma .kc, .chroma .kd, .chroma .kn, .chroma .kp, .chroma .kr { color: var(--syn-keyword, #b4a9cf); }
.chroma .kt { color: var(--syn-type, #d9c48a); }

/* Names, Attributes, Functions, Tags */
.chroma .na { color: var(--syn-property, #92c1c0); }
.chroma .nb, .chroma .bp { color: var(--syn-type, #d9c48a); }
.chroma .nc, .chroma .nd, .chroma .ni { color: var(--syn-type, #d9c48a); }
.chroma .nf, .chroma .fm { color: var(--syn-function, #9db7cf); }
.chroma .no { color: var(--syn-number, #d9a47e); }
.chroma .ne, .chroma .nl, .chroma .err { color: var(--syn-error, #d68c8c); }
.chroma .nt { color: var(--syn-tag, #d1a3bf); }
.chroma .nv, .chroma .vc, .chroma .vg, .chroma .vi { color: var(--syn-text, #d6d1c7); }

/* Strings */
.chroma .s, .chroma .sa, .chroma .sb, .chroma .sc, .chroma .dl,
.chroma .sd, .chroma .s2, .chroma .se, .chroma .sh, .chroma .si,
.chroma .sx, .chroma .sr, .chroma .s1 { color: var(--syn-string, #a9c7a1); }
.chroma .ss { color: var(--syn-property, #92c1c0); }

/* Numbers */
.chroma .m, .chroma .mb, .chroma .mf, .chroma .mh, .chroma .mi, .chroma .il, .chroma .mo { color: var(--syn-number, #d9a47e); }

/* Operators & Punctuation */
.chroma .o, .chroma .ow { color: var(--syn-operator, #abb2b9); }
.chroma .p { color: var(--syn-punctuation, #8a939c); }

/* Comments & Preprocessor */
.chroma .c, .chroma .ch, .chroma .cm, .chroma .c1, .chroma .cs { color: var(--syn-comment, #78828c); font-style: italic; }
.chroma .cp { color: var(--syn-preproc, #92c1c0); }
.chroma .cpf { color: var(--syn-preproc, #92c1c0); font-style: italic; }

/* Diffs & Generic */
.chroma .gd { color: var(--syn-error, #d68c8c); }
.chroma .gi { color: var(--syn-string, #a9c7a1); }
.chroma .ge { font-style: italic; }
.chroma .gs { font-weight: bold; }
.chroma .gh, .chroma .gu { color: var(--syn-function, #9db7cf); font-weight: bold; }
.chroma .go { color: var(--syn-comment, #78828c); }
.chroma .gr, .chroma .gt { color: var(--syn-error, #d68c8c); font-weight: bold; }
`

// WriteChromaCSS writes the class-based syntax highlighting stylesheet
// (served at /css/chroma.css and emitted into dist/css/chroma.css).
func WriteChromaCSS(w io.Writer) error {
	_, err := io.WriteString(w, chromaVarCSS)
	return err
}
