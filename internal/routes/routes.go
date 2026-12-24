// Package routes holds the static/prerendered route table shared by
// -mode build (writes dist/) and -mode serve/-mode dev (HTTP router).
package routes

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/a-h/templ"

	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/feed"
	"blog.thein3rovert.dev/internal/og"
	"blog.thein3rovert.dev/internal/render"
	"blog.thein3rovert.dev/ui/pages"
)

const PageSize = 10

type Page struct {
	Path   string
	Render func(dev bool) templ.Component
}

var markdownPages = map[string]struct{ Path, Title, Description string }{
	"now":    {Path: "/now", Title: "Now", Description: "What I'm focused on right now"},
	"career": {Path: "/career", Title: "Career", Description: "My professional journey and career experience"},
}

// All builds the complete route table from the loaded content store.
func All(store *content.Store) []Page {
	visible := store.Visible()
	totalWords := store.TotalWordCount()

	out := make([]Page, 0, 16+len(store.Posts)*2)

	out = append(out,
		Page{
			Path:   "/",
			Render: func(dev bool) templ.Component { return pages.Home(totalWords, dev) },
		},
		Page{
			Path:   "/about",
			Render: func(dev bool) templ.Component { return pages.About(dev) },
		},
		Page{
			Path:   "/blog",
			Render: func(dev bool) templ.Component { return pages.Blog("/blog", "Blog", visible, totalWords, dev) },
		},
		Page{
			Path:   "/terminal",
			Render: func(dev bool) templ.Component { return pages.Blog("/terminal", "Terminal", visible, totalWords, dev) },
		},
		Page{
			Path:   "/404",
			Render: func(dev bool) templ.Component { return pages.NotFound(dev) },
		},
	)

	// Standalone markdown pages (/now, /career).
	for _, p := range store.Pages {
		meta, ok := markdownPages[p.Slug]
		if !ok {
			continue
		}
		p := p
		out = append(out, Page{
			Path: meta.Path,
			Render: func(dev bool) templ.Component {
				return pages.MarkdownPage(meta.Path, meta.Title, meta.Description, p.HTML, p.WordCount, dev)
			},
		})
	}

	// Paginated post archive (/posts, /posts/2, ...).
	tags := store.Tags()
	nPages := pageCount(len(visible))
	for i := 0; i < nPages; i++ {
		lo, hi := i*PageSize, min((i+1)*PageSize, len(visible))
		routePath, prev, next := paginateURL("/posts", i, nPages)
		slice := visible[lo:hi]
		out = append(out, Page{
			Path: routePath,
			Render: func(dev bool) templ.Component {
				return pages.PostsList(routePath, slice, prev, next, tags, totalWords, dev)
			},
		})
	}

	// Individual posts (/posts/{slug}).
	for _, p := range store.Posts {
		p := p
		out = append(out, Page{
			Path:   "/posts/" + p.Slug,
			Render: func(dev bool) templ.Component { return pages.Post(p, dev) },
		})
	}

	// Tags index (/tags).
	tagCounts := store.TagCounts()
	out = append(out, Page{
		Path:   "/tags",
		Render: func(dev bool) templ.Component { return pages.Tags(tagCounts, totalWords, dev) },
	})

	// Paginated tag pages (/tags/{tag}, /tags/{tag}/2, ...).
	for _, tag := range tags {
		tag := tag
		tagPosts := store.VisibleByTag(tag)
		nTagPages := pageCount(len(tagPosts))
		for i := 0; i < nTagPages; i++ {
			lo, hi := i*PageSize, min((i+1)*PageSize, len(tagPosts))
			routePath, prev, next := paginateURL("/tags/"+tag, i, nTagPages)
			slice := tagPosts[lo:hi]
			out = append(out, Page{
				Path: routePath,
				Render: func(dev bool) templ.Component {
					return pages.TagPosts(routePath, tag, slice, prev, next, totalWords, dev)
				},
			})
		}
	}

	return out
}

func pageCount(n int) int {
	if n == 0 {
		return 1
	}
	return (n + PageSize - 1) / PageSize
}

func paginateURL(base string, idx, n int) (routePath, prev, next string) {
	if idx > 0 {
		routePath = fmt.Sprintf("%s/%d", base, idx+1)
	} else {
		routePath = base
	}
	if idx-1 >= 0 {
		prev = pageURL(base, idx-1)
	}
	if idx+1 < n {
		next = pageURL(base, idx+1)
	}
	return routePath, prev, next
}

func pageURL(base string, idx int) string {
	if idx < 0 {
		return ""
	}
	if idx == 0 {
		return base
	}
	return fmt.Sprintf("%s/%d", base, idx+1)
}

func outputFile(routePath, outDir string) string {
	switch routePath {
	case "/":
		return filepath.Join(outDir, "index.html")
	case "/404":
		return filepath.Join(outDir, "404.html")
	default:
		return filepath.Join(outDir, strings.Trim(routePath, "/"), "index.html")
	}
}

// Build renders every route, chroma.css, RSS, sitemap, robots.txt, and static
// assets into outDir.
func Build(outDir string, static fs.FS, store *content.Store) (int, error) {
	if err := os.MkdirAll(filepath.Join(outDir, "css"), 0o755); err != nil {
		return 0, err
	}
	cssFile, err := os.Create(filepath.Join(outDir, "css", "chroma.css"))
	if err != nil {
		return 0, err
	}
	err = render.WriteChromaCSS(cssFile)
	cssFile.Close()
	if err != nil {
		return 0, err
	}

	rendered := 0
	var paths []string
	for _, p := range All(store) {
		paths = append(paths, p.Path)
		target := outputFile(p.Path, outDir)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return rendered, err
		}
		f, err := os.Create(target)
		if err != nil {
			return rendered, err
		}
		err = p.Render(false).Render(context.Background(), f)
		f.Close()
		rendered++
		if err != nil {
			return rendered, fmt.Errorf("render %s: %w", p.Path, err)
		}
	}

	if err := writeMetaFiles(outDir, store, paths); err != nil {
		return rendered, err
	}
	if err := writeOGImages(outDir, store); err != nil {
		return rendered, err
	}
	return rendered, copyFS(static, ".", outDir)
}

func writeOGImages(outDir string, store *content.Store) error {
	for _, p := range store.Posts {
		if p.OGImage != "" {
			continue
		}
		pngBytes, err := og.RenderPNG(p.Title, p.EffectiveUpdatedDate())
		if err != nil {
			return fmt.Errorf("og image %s: %w", p.Slug, err)
		}
		target := filepath.Join(outDir, "og-image", filepath.FromSlash(p.Slug)+".png")
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, pngBytes, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeMetaFiles(outDir string, store *content.Store, paths []string) error {
	rss, err := feed.RSS(store)
	if err != nil {
		return err
	}
	files := map[string][]byte{
		"rss.xml":           rss,
		"feed.xml":          rss,
		"sitemap-index.xml": feed.SitemapIndex(),
		"sitemap-0.xml":     feed.Sitemap0(paths),
		"robots.txt":        feed.RobotsTxt(),
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(outDir, name), body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func copyFS(fsys fs.FS, dir, destRoot string) error {
	return fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, dir+"/")
		dest := filepath.Join(destRoot, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		src, err := fsys.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		out, err := os.Create(dest)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = out.ReadFrom(src)
		return err
	})
}
