// Package assets embeds the static asset tree (fonts, icons, blog images,
// generated CSS) so the production binary is self-contained.
package assets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
)

//go:embed all:static
var staticFS embed.FS

// Static returns the embedded static tree rooted at static/.
func Static() fs.FS {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

// SiteCSSVersion is a short content hash of the embedded css/site.css,
// used as a ?v= cache-buster so browsers pick up CSS changes immediately.
var SiteCSSVersion = func() string {
	b, err := fs.ReadFile(staticFS, "static/css/site.css")
	if err != nil || len(b) == 0 {
		return "0"
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}()
