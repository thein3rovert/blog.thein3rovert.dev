// Package feed generates /rss.xml, /feed.xml, /sitemap-index.xml,
// /sitemap-0.xml, and /robots.txt.
package feed

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/microcosm-cc/bluemonday"

	"blog.thein3rovert.dev/content"
	"blog.thein3rovert.dev/internal/clients"
	"blog.thein3rovert.dev/internal/config"
	"blog.thein3rovert.dev/internal/render"
)

var sanitizer = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowImages()
	p.AllowRelativeURLs(true)
	p.AllowElements("figure", "figcaption", "article", "section", "header", "footer", "main", "nav", "aside", "address", "dl", "dt", "dd", "wbr")
	return p
}()

var plain = render.NewPlain()

var imgSrcRe = regexp.MustCompile(`(?i)(<img\b[^>]*?\bsrc=")([^"]+)(")`)

func absolutizeImages(html string) string {
	return imgSrcRe.ReplaceAllStringFunc(html, func(m string) string {
		parts := imgSrcRe.FindStringSubmatch(m)
		src := parts[2]
		if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "//") {
			return m
		}
		if strings.HasPrefix(src, "/") {
			return parts[1] + config.Site.SiteURL + src + parts[3]
		}
		return m
	})
}

func postContent(p content.Post) string {
	var buf bytes.Buffer
	if err := plain.MarkdownTo(&buf, p.Raw); err != nil {
		return ""
	}
	return absolutizeImages(sanitizer.Sanitize(buf.String()))
}

// RSS renders the RSS 2.0 XML feed for all visible posts.
func RSS(store *content.Store) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:atom="http://www.w3.org/2005/Atom">` + "\n")
	b.WriteString("  <channel>\n")
	writeXML(&b, "title", config.Site.Title)
	writeXML(&b, "description", config.Site.Description)
	writeXML(&b, "link", config.Site.SiteURL)
	fmt.Fprintf(&b, "    <atom:link href=\"%s/rss.xml\" rel=\"self\" type=\"application/rss+xml\"/>\n", xmlEscape(config.Site.SiteURL))
	for _, p := range store.Visible() {
		link := config.Site.SiteURL + "/posts/" + p.Slug
		b.WriteString("    <item>\n")
		writeXML(&b, "title", p.Title)
		writeXML(&b, "description", p.Description)
		writeXML(&b, "pubDate", p.PublishDate.Format(time.RFC1123Z))
		writeXML(&b, "link", link)
		fmt.Fprintf(&b, "      <guid isPermaLink=\"true\">%s</guid>\n", xmlEscape(link))
		fmt.Fprintf(&b, "      <content:encoded>%s</content:encoded>\n", xmlEscape(postContent(p)))
		b.WriteString("    </item>\n")
	}
	b.WriteString("  </channel>\n</rss>\n")
	return b.Bytes(), nil
}

// NowRSS renders an RSS 2.0 XML feed for dynamic Polaris /now updates.
func NowRSS(posts []clients.NowPost) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:atom="http://www.w3.org/2005/Atom">` + "\n")
	b.WriteString("  <channel>\n")
	writeXML(&b, "title", config.Site.Title+" — /now")
	writeXML(&b, "description", "Short updates, photos, audio notes, and diagrams")
	writeXML(&b, "link", config.Site.SiteURL+"/now")
	fmt.Fprintf(&b, "    <atom:link href=\"%s/now/rss.xml\" rel=\"self\" type=\"application/rss+xml\"/>\n", xmlEscape(config.Site.SiteURL))
	for _, p := range posts {
		link := config.Site.SiteURL + "/now/" + p.Slug
		title := p.Title
		if title == "" {
			title = p.DisplayDate()
		}
		pub := p.PublishedAt
		if t := p.ParsedTime(); !t.IsZero() {
			pub = t.UTC().Format(time.RFC1123Z)
		}
		rendered, _ := render.RenderNowMarkdown(p.Content)
		b.WriteString("    <item>\n")
		writeXML(&b, "title", title)
		writeXML(&b, "pubDate", pub)
		writeXML(&b, "link", link)
		fmt.Fprintf(&b, "      <guid isPermaLink=\"true\">%s</guid>\n", xmlEscape(link))
		fmt.Fprintf(&b, "      <content:encoded>%s</content:encoded>\n", xmlEscape(absolutizeImages(rendered)))
		b.WriteString("    </item>\n")
	}
	b.WriteString("  </channel>\n</rss>\n")
	return b.Bytes()
}

func SitemapIndex() []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	fmt.Fprintf(&b, "  <sitemap><loc>%s/sitemap-0.xml</loc></sitemap>\n", config.Site.SiteURL)
	b.WriteString("</sitemapindex>\n")
	return b.Bytes()
}

func Sitemap0(paths []string) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range paths {
		if p == "/404" {
			continue
		}
		fmt.Fprintf(&b, "  <url><loc>%s%s</loc></url>\n", config.Site.SiteURL, p)
	}
	b.WriteString("</urlset>\n")
	return b.Bytes()
}

func RobotsTxt() []byte {
	return []byte(fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %s/sitemap-index.xml\n", config.Site.SiteURL))
}

func writeXML(b *bytes.Buffer, tag, value string) {
	fmt.Fprintf(b, "    <%s>%s</%s>\n", tag, xmlEscape(value), tag)
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
