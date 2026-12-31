// Package clients holds HTTP clients for dynamic sibling Polaris services.
package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")

// NowStatus is the pinned summary block returned by Polaris apps/now.
type NowStatus struct {
	Content   string `json:"content"`
	UpdatedAt string `json:"updated_at"`
}

func (s NowStatus) DisplayDate() string {
	if t, err := time.Parse(time.RFC3339, s.UpdatedAt); err == nil {
		return t.UTC().Format("January 2, 2006")
	}
	return s.UpdatedAt
}

// NowPost is one timeline entry returned by Polaris apps/now.
type NowPost struct {
	ShortID     string `json:"short_id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Content     string `json:"content"`
	Tags        string `json:"tags"`
	Status      string `json:"status"`
	PublishedAt string `json:"published_at"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (p NowPost) DisplayDate() string {
	if t, err := time.Parse(time.RFC3339, p.PublishedAt); err == nil {
		return t.UTC().Format("Jan 2, 2006")
	}
	return p.PublishedAt
}

func (p NowPost) ParsedTime() time.Time {
	if t, err := time.Parse(time.RFC3339, p.PublishedAt); err == nil {
		return t
	}
	return time.Time{}
}

func (p NowPost) TagList() []string {
	if strings.TrimSpace(p.Tags) == "" {
		return nil
	}
	parts := strings.Split(p.Tags, ",")
	out := make([]string, 0, len(parts))
	for _, s := range parts {
		if t := strings.TrimSpace(strings.TrimPrefix(s, "#")); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// NowFeed is the combined response from GET /api/now.
type NowFeed struct {
	Status NowStatus `json:"status"`
	Posts  []NowPost `json:"posts"`
}

// NowClient fetches dynamic /now data from a Polaris apps/now instance.
type NowClient struct {
	baseURL string
	http    *http.Client

	mu       sync.RWMutex
	lastFeed *NowFeed
}

// NewNowClient creates a client for baseURL (e.g. "http://127.0.0.1:3535").
// Returns nil when baseURL is empty.
func NewNowClient(baseURL string) *NowClient {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if u == "" {
		return nil
	}
	return &NowClient{
		baseURL: u,
		http:    &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *NowClient) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

// FetchNow retrieves the pinned status + latest updates. If Polaris is
// temporarily unreachable and a previous snapshot exists, it returns the stale
// snapshot alongside the error so callers can still render cleanly.
func (c *NowClient) FetchNow(ctx context.Context, limit int) (*NowFeed, error) {
	if c == nil {
		return nil, errors.New("now client not configured")
	}
	if limit <= 0 {
		limit = 20
	}
	endpoint := fmt.Sprintf("%s/api/now?limit=%d", c.baseURL, limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return c.cachedFallback(err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return c.cachedFallback(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.cachedFallback(fmt.Errorf("polaris /api/now returned %d", resp.StatusCode))
	}
	var feed NowFeed
	if err := json.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return c.cachedFallback(err)
	}
	feed.Status.Content = RewriteMediaURLs(feed.Status.Content)
	for i := range feed.Posts {
		feed.Posts[i].Content = RewriteMediaURLs(feed.Posts[i].Content)
	}

	c.mu.Lock()
	copyFeed := feed
	c.lastFeed = &copyFeed
	c.mu.Unlock()

	return &feed, nil
}

// FetchPost retrieves one published update by slug.
func (c *NowClient) FetchPost(ctx context.Context, slug string) (*NowPost, error) {
	if c == nil {
		return nil, errors.New("now client not configured")
	}
	endpoint := fmt.Sprintf("%s/api/posts/%s", c.baseURL, url.PathEscape(slug))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("polaris /api/posts/%s returned %d", slug, resp.StatusCode)
	}
	var p NowPost
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	p.Content = RewriteMediaURLs(p.Content)
	return &p, nil
}

func (c *NowClient) cachedFallback(err error) (*NowFeed, error) {
	c.mu.RLock()
	cached := c.lastFeed
	c.mu.RUnlock()
	if cached != nil {
		return cached, nil
	}
	return nil, err
}

var (
	mdFilesRe   = regexp.MustCompile(`(\]\()(/files/[^)\s]+)(\))`)
	htmlFilesRe = regexp.MustCompile(`((?:src|href)=["'])(/files/[^"']+)(["'])`)
)

// RewriteMediaURLs rewrites Polaris-relative /files/... links to /now/files/...
// so blog.thein3rovert.dev proxies images, audio, and SVGs directly.
func RewriteMediaURLs(md string) string {
	md = mdFilesRe.ReplaceAllString(md, `${1}/now${2}${3}`)
	md = htmlFilesRe.ReplaceAllString(md, `${1}/now${2}${3}`)
	return md
}
