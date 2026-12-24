// Package content loads the embedded post/ and page/ markdown collections,
// parses frontmatter with Astro-compatible slugging, and renders HTML.
package content

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"

	"blog.thein3rovert.dev/internal/render"
)

//go:embed all:post all:page
var contentFS embed.FS

// Embedded returns the embedded content tree rooted like os.DirFS("content").
func Embedded() fs.FS { return contentFS }

type CoverImage struct {
	Src string `yaml:"src"`
	Alt string `yaml:"alt"`
}

type Post struct {
	Slug        string
	Title       string
	Description string
	PublishDate time.Time
	UpdatedDate *time.Time
	Tags        []string // lowercased, deduplicated
	Draft       bool
	OGImage     string
	CoverImage  *CoverImage

	WordCount int
	HTML      string
	Headings  []render.Heading
	Raw       []byte
}

// PrimaryCategory returns the first tag or "blog", matching TerminalHeader.
func (p Post) PrimaryCategory() string {
	if len(p.Tags) > 0 {
		return p.Tags[0]
	}
	return "blog"
}

// EffectiveUpdatedDate returns UpdatedDate if present, otherwise PublishDate.
func (p Post) EffectiveUpdatedDate() time.Time {
	if p.UpdatedDate != nil {
		return *p.UpdatedDate
	}
	return p.PublishDate
}

// FormatLsDate formats PublishDate like `ls -l`: "MMM DD YYYY" (e.g. "Oct 25 2026").
func (p Post) FormatLsDate() string {
	return p.PublishDate.Format("Jan 02 2006")
}

// LsDateParts splits FormatLsDate into month, day, year for the terminal grid.
func (p Post) LsDateParts() (month, day, year string) {
	return p.PublishDate.Format("Jan"), p.PublishDate.Format("02"), p.PublishDate.Format("2006")
}

type frontmatter struct {
	Title       string      `yaml:"title"`
	Description string      `yaml:"description"`
	PublishDate string      `yaml:"publishDate"`
	UpdatedDate string      `yaml:"updatedDate"`
	Tags        []string    `yaml:"tags"`
	Draft       bool        `yaml:"draft"`
	OGImage     string      `yaml:"ogImage"`
	CoverImage  *CoverImage `yaml:"coverImage"`
}

var dateLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02",
	"02 January 2006",
	"2 January 2006",
	"02 Jan 2006",
	"2 Jan 2006",
	"January 2, 2006",
	"Jan 2, 2006",
}

// ParseDate parses frontmatter dates flexibly, normalizing month casing and
// known typos (e.g. "Febuary") so existing Astro posts load cleanly.
func ParseDate(s string) (time.Time, error) {
	clean := strings.TrimSpace(s)
	if clean == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}

	// Fast path for ISO/RFC3339 timestamps before touching casing.
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, clean); err == nil {
			return t, nil
		}
	}

	// Normalize month word casing and known typos ("Febuary" -> "February").
	words := strings.Fields(clean)
	for i, w := range words {
		low := strings.ToLower(w)
		if low == "febuary" {
			low = "february"
		}
		if len(low) > 0 && unicode.IsLetter(rune(low[0])) {
			words[i] = strings.ToUpper(low[:1]) + low[1:]
		}
	}
	normalized := strings.Join(words, " ")

	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, normalized); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognised date %q", s)
}

// SlugifyPath matches Astro's glob loader ID generation (github-slugger per
// path segment, stripping the .md/.mdx extension).
func SlugifyPath(relPath string) string {
	noExt := strings.TrimSuffix(relPath, path.Ext(relPath))
	parts := strings.Split(noExt, "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		out = append(out, githubSlug(part))
	}
	return strings.Join(out, "/")
}

// githubSlug mirrors npm's github-slugger used by Astro's content loader:
// lowercase, keep letters/numbers/marks/spaces/hyphens, map spaces to '-'.
func githubSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_':
			b.WriteRune(r)
		case unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

var (
	reCodeFence  = regexp.MustCompile("(?s)```.*?```")
	reInlineCode = regexp.MustCompile("`[^`]*`")
	reMDImage    = regexp.MustCompile(`!\[.*?\]\(.*?\)`)
	reMDLink     = regexp.MustCompile(`\[(.*?)\]\(.*?\)`)
	reMDSyntax   = regexp.MustCompile(`[#*_\[\]()]`)
)

// WordCount estimates readable prose word count from markdown body, matching
// src/utils/terminal.ts.
func WordCount(body []byte) int {
	s := string(body)
	s = reCodeFence.ReplaceAllString(s, " ")
	s = reInlineCode.ReplaceAllString(s, " ")
	s = reMDImage.ReplaceAllString(s, " ")
	s = reMDLink.ReplaceAllString(s, "$1")
	s = reMDSyntax.ReplaceAllString(s, " ")
	return len(strings.Fields(s))
}

func splitFrontmatter(src []byte) ([]byte, []byte, error) {
	s := strings.ReplaceAll(string(src), "\r\n", "\n")
	trimmed := strings.TrimLeft(s, "\n")
	if !strings.HasPrefix(trimmed, "---\n") {
		return nil, nil, fmt.Errorf("missing frontmatter")
	}
	rest := trimmed[4:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil, nil, fmt.Errorf("unterminated frontmatter")
	}
	fm := rest[:end]
	body := rest[end+4:]
	body = strings.TrimPrefix(body, "\n")
	return []byte(fm), []byte(body), nil
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		low := strings.ToLower(strings.TrimSpace(t))
		if low == "" {
			continue
		}
		if _, ok := seen[low]; ok {
			continue
		}
		seen[low] = struct{}{}
		out = append(out, low)
	}
	return out
}

func parsePost(relPath string, src []byte) (Post, error) {
	fmBytes, body, err := splitFrontmatter(src)
	if err != nil {
		return Post{}, fmt.Errorf("%s: %w", relPath, err)
	}
	var fm frontmatter
	if err := yaml.Unmarshal(fmBytes, &fm); err != nil {
		return Post{}, fmt.Errorf("%s: frontmatter: %w", relPath, err)
	}
	if fm.Title == "" || fm.Description == "" || fm.PublishDate == "" {
		return Post{}, fmt.Errorf("%s: title, description and publishDate are required", relPath)
	}
	pubDate, err := ParseDate(fm.PublishDate)
	if err != nil {
		return Post{}, fmt.Errorf("%s: publishDate: %w", relPath, err)
	}
	var updatedDate *time.Time
	if strings.TrimSpace(fm.UpdatedDate) != "" {
		ud, err := ParseDate(fm.UpdatedDate)
		if err != nil {
			return Post{}, fmt.Errorf("%s: updatedDate: %w", relPath, err)
		}
		updatedDate = &ud
	}

	var cover *CoverImage
	if fm.CoverImage != nil && fm.CoverImage.Src != "" {
		cover = &CoverImage{
			Src: render.RewriteImagePath(fm.CoverImage.Src),
			Alt: fm.CoverImage.Alt,
		}
	}

	return Post{
		Slug:        SlugifyPath(relPath),
		Title:       fm.Title,
		Description: fm.Description,
		PublishDate: pubDate,
		UpdatedDate: updatedDate,
		Tags:        normalizeTags(fm.Tags),
		Draft:       fm.Draft,
		OGImage:     fm.OGImage,
		CoverImage:  cover,
		WordCount:   WordCount(body),
		Raw:         body,
	}, nil
}

type Page struct {
	Slug      string
	Title     string
	WordCount int
	HTML      string
}

type pageFrontmatter struct {
	Title string `yaml:"title"`
}

func parsePage(name string, src []byte) (Page, []byte, error) {
	p := Page{
		Slug: strings.TrimSuffix(path.Base(name), path.Ext(name)),
	}
	fmBytes, body, err := splitFrontmatter(src)
	if err != nil {
		p.WordCount = WordCount(src)
		return p, src, nil
	}
	var fm pageFrontmatter
	if err := yaml.Unmarshal(fmBytes, &fm); err != nil {
		return Page{}, nil, fmt.Errorf("%s: frontmatter: %w", name, err)
	}
	p.Title = fm.Title
	p.WordCount = WordCount(body)
	return p, body, nil
}

type Store struct {
	Posts      []Post
	BySlug     map[string]*Post
	Pages      []Page
	PageBySlug map[string]*Page
}

// Load walks post/**/*.md and page/*.md from fsys, parses metadata, renders
// markdown with r, and returns the Store sorted newest-first.
func Load(fsys fs.FS, r *render.Renderer) (*Store, error) {
	store := &Store{
		BySlug:     make(map[string]*Post),
		PageBySlug: make(map[string]*Page),
	}

	err := fs.WalkDir(fsys, "post", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := path.Ext(p)
		if ext != ".md" && ext != ".mdx" {
			return nil
		}
		src, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, "post/")
		post, err := parsePost(rel, src)
		if err != nil {
			return err
		}
		html, headings, err := r.Markdown(post.Raw)
		if err != nil {
			return fmt.Errorf("%s: render: %w", rel, err)
		}
		post.HTML = html
		post.Headings = headings
		store.Posts = append(store.Posts, post)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk posts: %w", err)
	}

	sort.SliceStable(store.Posts, func(i, j int) bool {
		if store.Posts[i].PublishDate.Equal(store.Posts[j].PublishDate) {
			return store.Posts[i].Slug < store.Posts[j].Slug
		}
		return store.Posts[i].PublishDate.After(store.Posts[j].PublishDate)
	})
	for i := range store.Posts {
		store.BySlug[store.Posts[i].Slug] = &store.Posts[i]
	}

	if pageEntries, err := fs.ReadDir(fsys, "page"); err == nil {
		for _, e := range pageEntries {
			if e.IsDir() || (path.Ext(e.Name()) != ".md" && path.Ext(e.Name()) != ".mdx") {
				continue
			}
			src, err := fs.ReadFile(fsys, path.Join("page", e.Name()))
			if err != nil {
				return nil, err
			}
			pg, body, err := parsePage(e.Name(), src)
			if err != nil {
				return nil, err
			}
			html, _, err := r.Markdown(body)
			if err != nil {
				return nil, fmt.Errorf("%s: render: %w", e.Name(), err)
			}
			pg.HTML = html
			store.Pages = append(store.Pages, pg)
		}
		for i := range store.Pages {
			store.PageBySlug[store.Pages[i].Slug] = &store.Pages[i]
		}
	}

	return store, nil
}

// Visible returns non-draft posts in reverse chronological order.
func (s *Store) Visible() []Post {
	out := make([]Post, 0, len(s.Posts))
	for _, p := range s.Posts {
		if !p.Draft {
			out = append(out, p)
		}
	}
	return out
}

// TotalWordCount returns the sum of word counts across all visible posts.
func (s *Store) TotalWordCount() int {
	total := 0
	for _, p := range s.Visible() {
		total += p.WordCount
	}
	return total
}

type TagCount struct {
	Tag   string
	Count int
}

// TagCounts returns tags sorted by count descending, then alphabetically.
func (s *Store) TagCounts() []TagCount {
	counts := map[string]int{}
	for _, p := range s.Visible() {
		for _, t := range p.Tags {
			counts[t]++
		}
	}
	out := make([]TagCount, 0, len(counts))
	for tag, n := range counts {
		out = append(out, TagCount{Tag: tag, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Tag < out[j].Tag
	})
	return out
}

// Tags returns all unique tags across visible posts.
func (s *Store) Tags() []string {
	tc := s.TagCounts()
	out := make([]string, len(tc))
	for i, item := range tc {
		out[i] = item.Tag
	}
	return out
}

// VisibleByTag returns non-draft posts with the given tag, newest first.
func (s *Store) VisibleByTag(tag string) []Post {
	tag = strings.ToLower(tag)
	var out []Post
	for _, p := range s.Visible() {
		for _, t := range p.Tags {
			if t == tag {
				out = append(out, p)
				break
			}
		}
	}
	return out
}
