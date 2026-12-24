package layout

import (
	"fmt"
	"strings"
	"time"

	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/config"
)

// Meta is the per-page metadata passed to the Base layout.
type Meta struct {
	Title       string
	Description string
	OGImage     string
	ArticleDate string
}

// HeaderInfo carries terminal stat metadata for TerminalHeader.
type HeaderInfo struct {
	FilePath   string
	FileSize   string
	ModifyDate string
	BirthDate  string
}

func (m Meta) FullTitle() string {
	return m.Title + " • " + config.Site.Title
}

func (m Meta) Desc() string {
	if m.Description != "" {
		return m.Description
	}
	return config.Site.Description
}

func (m Meta) Canonical(path string) string {
	if path == "/" {
		return config.Site.SiteURL + "/"
	}
	return config.Site.SiteURL + path
}

func (m Meta) OGType() string {
	if m.ArticleDate != "" {
		return "article"
	}
	return "website"
}

func (m Meta) SocialImage() string {
	if m.OGImage == "" {
		return config.Site.SiteURL + config.Site.DefaultOG
	}
	if strings.HasPrefix(m.OGImage, "http://") || strings.HasPrefix(m.OGImage, "https://") {
		return m.OGImage
	}
	return config.Site.SiteURL + m.OGImage
}

// FormatStatDate formats a timestamp like GNU `stat` (matching src/utils/terminal.ts).
func FormatStatDate(t time.Time) string {
	return t.Format("2006-01-02 15:04:05 -0600")
}

// HeaderForPost constructs the stat-style header metadata for a blog post.
func HeaderForPost(p content.Post) HeaderInfo {
	return HeaderInfo{
		FilePath:   fmt.Sprintf("/home/thein3rovert/posts/%s/%s", p.PrimaryCategory(), p.Title),
		FileSize:   fmt.Sprintf("%d words", p.WordCount),
		ModifyDate: FormatStatDate(p.EffectiveUpdatedDate()),
		BirthDate:  FormatStatDate(p.PublishDate),
	}
}

// HeaderForPage constructs the stat-style header metadata for a non-post route.
func HeaderForPage(routePath string, words int) HeaderInfo {
	now := time.Now()
	birth := now.AddDate(0, 0, -30)
	filePath := "/home/thein3rovert/posts"
	switch {
	case routePath == "/":
		filePath = "/home/thein3rovert"
	case strings.HasPrefix(routePath, "/posts") || strings.HasPrefix(routePath, "/blog") || strings.HasPrefix(routePath, "/terminal"):
		filePath = "~/posts"
	case strings.HasPrefix(routePath, "/about"):
		filePath = "~/about"
	case strings.HasPrefix(routePath, "/now"):
		filePath = "~/now"
	case strings.HasPrefix(routePath, "/career"):
		filePath = "~/career"
	case strings.HasPrefix(routePath, "/tags"):
		filePath = "~/tags"
	case strings.HasPrefix(routePath, "/search"):
		filePath = "~/search"
	}
	return HeaderInfo{
		FilePath:   filePath,
		FileSize:   fmt.Sprintf("%d words", words),
		ModifyDate: FormatStatDate(now),
		BirthDate:  FormatStatDate(birth),
	}
}

func isActiveNav(currentPath, linkPath string) bool {
	if linkPath == "/" {
		return currentPath == "/"
	}
	return currentPath == linkPath || strings.HasPrefix(currentPath, linkPath+"/")
}
