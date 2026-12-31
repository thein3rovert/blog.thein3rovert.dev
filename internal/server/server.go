// Package server wires the chi router: prerendered routes, Chroma CSS,
// RSS/sitemap/robots, static assets with 404 fallback, and dev SSE reload.
package server

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/clients"
	"blog.thein3rovert.dev/internal/feed"
	"blog.thein3rovert.dev/internal/og"
	"blog.thein3rovert.dev/internal/render"
	"blog.thein3rovert.dev/internal/routes"
	"blog.thein3rovert.dev/internal/site"
	"blog.thein3rovert.dev/ui/pages"
)

type Options struct {
	Dev            bool
	Static         fs.FS
	Content        fs.FS
	NowAPIURL      string
	GlossaryAPIURL string
}

type Server struct {
	opts           Options
	hub            *hub
	md             *render.Renderer
	nowClient      *clients.NowClient
	glossaryClient *clients.GlossaryClient
	nowProxy       *httputil.ReverseProxy
	mu             sync.Mutex
	store          *content.Store
	router         http.Handler
	ogMu           sync.RWMutex
	ogCache        map[string][]byte
}

func New(opts Options) (*Server, error) {
	s := &Server{
		opts:           opts,
		hub:            newHub(),
		md:             site.NewRenderer(),
		nowClient:      clients.NewNowClient(opts.NowAPIURL),
		glossaryClient: clients.NewGlossaryClient(opts.GlossaryAPIURL),
		ogCache:        make(map[string][]byte),
	}
	if s.nowClient != nil {
		if target, err := url.Parse(s.nowClient.BaseURL()); err == nil {
			proxy := httputil.NewSingleHostReverseProxy(target)
			origDirector := proxy.Director
			proxy.Director = func(req *http.Request) {
				origDirector(req)
				req.Host = target.Host
			}
			s.nowProxy = proxy
		}
	}
	store, err := content.Load(opts.Content, s.md)
	if err != nil {
		return nil, err
	}
	s.store = store
	s.router = s.buildRouter(store)
	return s, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.opts.Dev {
		s.mu.Lock()
		if store, err := content.Load(s.opts.Content, s.md); err == nil {
			s.store = store
			s.router = s.buildRouter(store)
		}
		router := s.router
		s.mu.Unlock()
		router.ServeHTTP(w, r)
		return
	}
	s.mu.Lock()
	router := s.router
	s.mu.Unlock()
	router.ServeHTTP(w, r)
}

func (s *Server) buildRouter(store *content.Store) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.StripSlashes)
	r.Use(middleware.Recoverer)
	if s.opts.Dev {
		r.Use(middleware.Logger)
	}

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	r.Get("/css/chroma.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		if s.opts.Dev {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		if err := render.WriteChromaCSS(w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	r.Get("/rss.xml", func(w http.ResponseWriter, r *http.Request) {
		writeXML(w, store, feed.RSS)
	})
	r.Get("/feed.xml", func(w http.ResponseWriter, r *http.Request) {
		writeXML(w, store, feed.RSS)
	})
	r.Get("/sitemap-index.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		_, _ = w.Write(feed.SitemapIndex())
	})
	r.Get("/sitemap-0.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		all := routes.All(store)
		paths := make([]string, 0, len(all))
		for _, p := range all {
			paths = append(paths, p.Path)
		}
		_, _ = w.Write(feed.Sitemap0(paths))
	})
	r.Get("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(feed.RobotsTxt())
	})

	r.Get("/og-image/*", func(w http.ResponseWriter, r *http.Request) {
		raw := chi.URLParam(r, "*")
		if !strings.HasSuffix(raw, ".png") {
			http.NotFound(w, r)
			return
		}
		slug := strings.TrimSuffix(raw, ".png")
		post, ok := store.BySlug[slug]
		if !ok {
			http.NotFound(w, r)
			return
		}
		data, err := s.getOGImage(post)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		if s.opts.Dev {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		_, _ = w.Write(data)
	})

	var fallbackNow *routes.Page
	for _, p := range routes.All(store) {
		if p.Path == "/404" {
			continue
		}
		if p.Path == "/now" && s.nowClient != nil {
			cp := p
			fallbackNow = &cp
			continue
		}
		r.Get(p.Path, pageHandler(p, s.opts.Dev))
	}

	if s.nowClient != nil {
		r.Get("/now", func(w http.ResponseWriter, r *http.Request) {
			nowFeed, err := s.nowClient.FetchNow(r.Context(), 20)
			if err != nil || nowFeed == nil {
				if fallbackNow != nil {
					pageHandler(*fallbackNow, s.opts.Dev)(w, r)
					return
				}
				http.Error(w, "now service unavailable", http.StatusBadGateway)
				return
			}
			statusHTML, hasMermaid := render.RenderNowMarkdown(nowFeed.Status.Content)
			rendered := make([]pages.RenderedNowPost, 0, len(nowFeed.Posts))
			for _, p := range nowFeed.Posts {
				bodyHTML, m := render.RenderNowMarkdown(p.Content)
				if m {
					hasMermaid = true
				}
				rendered = append(rendered, pages.RenderedNowPost{
					Post:       p,
					HTML:       bodyHTML,
					HasMermaid: m,
				})
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = pages.NowDynamic(nowFeed.Status, statusHTML, rendered, hasMermaid, store.TotalWordCount(), s.opts.Dev).Render(r.Context(), w)
		})

		r.Get("/now/rss.xml", func(w http.ResponseWriter, r *http.Request) {
			nowFeed, err := s.nowClient.FetchNow(r.Context(), 30)
			if err != nil || nowFeed == nil {
				http.Error(w, "now feed unavailable", http.StatusBadGateway)
				return
			}
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			_, _ = w.Write(feed.NowRSS(nowFeed.Posts))
		})

		r.Get("/now/files/{filename}", func(w http.ResponseWriter, r *http.Request) {
			if s.nowProxy == nil {
				http.NotFound(w, r)
				return
			}
			reqCopy := r.Clone(r.Context())
			reqCopy.URL.Path = "/files/" + chi.URLParam(r, "filename")
			s.nowProxy.ServeHTTP(w, reqCopy)
		})

		r.Get("/now/{slug}", func(w http.ResponseWriter, r *http.Request) {
			slug := chi.URLParam(r, "slug")
			post, err := s.nowClient.FetchPost(r.Context(), slug)
			if errors.Is(err, clients.ErrNotFound) {
				(&staticHandler{fsys: s.opts.Static, dev: s.opts.Dev}).notFound(w, r)
				return
			}
			if err != nil || post == nil {
				http.Error(w, "failed to load update", http.StatusBadGateway)
				return
			}
			bodyHTML, hasMermaid := render.RenderNowMarkdown(post.Content)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = pages.NowPostPage(*post, bodyHTML, hasMermaid, store.TotalWordCount(), s.opts.Dev).Render(r.Context(), w)
		})
	}

	r.Get("/glossary", func(w http.ResponseWriter, r *http.Request) {
		var sections []pages.GlossarySection
		hasMermaid := false

		if s.glossaryClient != nil {
			if feed, _, err := s.glossaryClient.FetchGlossaries(r.Context()); err == nil && feed != nil {
				sections, hasMermaid = buildGlossarySections(feed.Glossaries)
			}
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = pages.GlossaryPage(sections, hasMermaid, store.TotalWordCount(), s.opts.Dev).Render(r.Context(), w)
	})

	if s.opts.Dev {
		r.Get("/__dev/events", s.hub.serve)
	}

	static := &staticHandler{fsys: s.opts.Static, dev: s.opts.Dev}
	r.Handle("/*", static)
	r.NotFound(static.ServeHTTP)

	return r
}

func (s *Server) getOGImage(p *content.Post) ([]byte, error) {
	if !s.opts.Dev {
		s.ogMu.RLock()
		if cached, ok := s.ogCache[p.Slug]; ok {
			s.ogMu.RUnlock()
			return cached, nil
		}
		s.ogMu.RUnlock()
	}
	data, err := og.RenderPNG(p.Title, p.EffectiveUpdatedDate())
	if err != nil {
		return nil, err
	}
	if !s.opts.Dev {
		s.ogMu.Lock()
		s.ogCache[p.Slug] = data
		s.ogMu.Unlock()
	}
	return data, nil
}

type resolvedGlossaryTarget struct {
	targetID     string
	sectionTitle string
}

func buildGlossarySections(glossaries []clients.Glossary) ([]pages.GlossarySection, bool) {
	// Lookup map keyed by term anchor slug; first published occurrence wins on duplicates.
	slugMap := make(map[string]resolvedGlossaryTarget)
	for _, g := range glossaries {
		secTitle := pages.GlossaryShortName(g.Name)
		for _, term := range g.Terms {
			slug := glossarySlug(term.Title)
			if slug == "" {
				continue
			}
			if _, exists := slugMap[slug]; !exists {
				slugMap[slug] = resolvedGlossaryTarget{
					targetID:     "term-" + slug,
					sectionTitle: secTitle,
				}
			}
		}
	}

	sections := make([]pages.GlossarySection, 0, len(glossaries))
	hasMermaid := false

	for _, g := range glossaries {
		catIndex := make(map[string]int)
		var categories []pages.GlossaryCategoryGroup

		for _, term := range g.Terms {
			cleanedBody := stripRelatedBullet(term.Body)
			bodyHTML, bodyMermaid := render.RenderNowMarkdown(cleanedBody)
			termMermaid := bodyMermaid
			exampleHTML := ""
			if term.Example != nil && strings.TrimSpace(term.Example.Body) != "" {
				var exMermaid bool
				exampleHTML, exMermaid = render.RenderNowMarkdown(term.Example.Body)
				if exMermaid {
					termMermaid = true
				}
			}
			if termMermaid {
				hasMermaid = true
			}

			slug := glossarySlug(term.Title)
			termID := ""
			if slug != "" {
				termID = "term-" + slug
			}

			var related []pages.RenderedRelated
			for _, link := range term.Related {
				anchorKey := strings.ToLower(strings.TrimSpace(link.Anchor))
				target, ok := slugMap[anchorKey]
				related = append(related, pages.RenderedRelated{
					Label:        link.Label,
					Anchor:       anchorKey,
					Resolved:     ok,
					TargetID:     target.targetID,
					SectionTitle: target.sectionTitle,
				})
			}

			rt := pages.RenderedGlossaryTerm{
				Term:        term,
				TermID:      termID,
				Slug:        slug,
				PreviewText: computeGlossaryPreviewText(term),
				Related:     related,
				BodyHTML:    bodyHTML,
				ExampleHTML: exampleHTML,
				HasMermaid:  termMermaid,
			}

			idx, ok := catIndex[term.Category]
			if !ok {
				idx = len(categories)
				catIndex[term.Category] = idx
				categories = append(categories, pages.GlossaryCategoryGroup{
					Name: term.Category,
				})
			}
			categories[idx].Terms = append(categories[idx].Terms, rt)
		}

		sections = append(sections, pages.GlossarySection{
			GlossaryName: g.Name,
			Updated:      g.Updated,
			Categories:   categories,
		})
	}

	return sections, hasMermaid
}

// glossarySlug matches the Rust/Polaris anchor slug rule: lowercase, spaces to '-',
// keep ASCII [a-z0-9-_], drop other characters.
func glossarySlug(title string) string {
	var b strings.Builder
	for _, ch := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_':
			b.WriteRune(ch)
		case ch == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

func stripRelatedBullet(body string) string {
	lines := strings.Split(body, "\n")
	kept := make([]string, 0, len(lines))
	inFence := false
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			kept = append(kept, line)
			continue
		}
		if !inFence && strings.HasPrefix(trimmed, "- **Related concepts:**") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func computeGlossaryPreviewText(term clients.GlossaryTerm) string {
	raw := strings.TrimSpace(term.ShortMeaning)
	if raw == "" {
		for _, line := range strings.Split(term.Body, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "```") {
				continue
			}
			trimmed = strings.TrimPrefix(trimmed, "- **What it is:**")
			trimmed = strings.TrimPrefix(trimmed, "**What it is:**")
			trimmed = strings.TrimPrefix(trimmed, "- ")
			raw = strings.TrimSpace(trimmed)
			break
		}
	}
	if raw == "" {
		return ""
	}
	replacer := strings.NewReplacer("**", "", "`", "")
	cleaned := strings.TrimSpace(replacer.Replace(raw))
	runes := []rune(cleaned)
	if len(runes) > 240 {
		return strings.TrimSpace(string(runes[:239])) + "…"
	}
	return cleaned
}

func pageHandler(p routes.Page, dev bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = p.Render(dev).Render(r.Context(), w)
	}
}

func writeXML(w http.ResponseWriter, store *content.Store, gen func(*content.Store) ([]byte, error)) {
	body, err := gen(store)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write(body)
}

type staticHandler struct {
	fsys fs.FS
	dev  bool
}

func (s *staticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" || name == "." {
		s.notFound(w, r)
		return
	}
	st, err := fs.Stat(s.fsys, name)
	if err != nil || st.IsDir() {
		s.notFound(w, r)
		return
	}
	if s.dev {
		w.Header().Set("Cache-Control", "no-cache")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.FileServerFS(s.fsys).ServeHTTP(w, r)
}

func (s *staticHandler) notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_ = pages.NotFound(s.dev).Render(r.Context(), w)
}
