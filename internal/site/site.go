// Package site wires the markdown renderer and content store together.
package site

import (
	"io/fs"

	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/render"
)

func NewRenderer() *render.Renderer {
	return render.New()
}

func LoadStore(fsys fs.FS) (*content.Store, error) {
	return content.Load(fsys, NewRenderer())
}
