package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// GlossaryExample is a collapsible example block attached to a glossary term.
type GlossaryExample struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// RelatedLink is a markdown anchor reference to another glossary term.
type RelatedLink struct {
	Label  string `json:"label"`
	Anchor string `json:"anchor"`
}

// GlossaryTerm is one parsed term entry returned by Polaris GET /api/glossary.
type GlossaryTerm struct {
	Title        string           `json:"title"`
	ShortMeaning string           `json:"short_meaning"`
	FullTitle    string           `json:"full_title"`
	Category     string           `json:"category"`
	Date         string           `json:"date"`
	Also         []string         `json:"also"`
	Related      []RelatedLink    `json:"related"`
	Body         string           `json:"body"`
	Line         int              `json:"line"`
	Example      *GlossaryExample `json:"example,omitempty"`
}

// Glossary is one published glossary file returned by Polaris GET /api/glossary.
type Glossary struct {
	Name        string         `json:"name"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Date        string         `json:"date"`
	Updated     string         `json:"updated"`
	Status      string         `json:"status"`
	Terms       []GlossaryTerm `json:"terms"`
}

// GlossaryFeed is the top-level JSON payload from Polaris GET /api/glossary.
type GlossaryFeed struct {
	Glossaries []Glossary `json:"glossaries"`
}

// GlossaryClient fetches published glossaries from a Polaris instance.
type GlossaryClient struct {
	baseURL string
	http    *http.Client

	mu       sync.RWMutex
	lastFeed *GlossaryFeed
}

// NewGlossaryClient creates a client for baseURL (e.g. "http://127.0.0.1:3535").
// Returns nil when baseURL is empty.
func NewGlossaryClient(baseURL string) *GlossaryClient {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if u == "" {
		return nil
	}
	return &GlossaryClient{
		baseURL: u,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *GlossaryClient) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

// FetchGlossaries retrieves published glossaries from GET {base}/api/glossary.
// On any error or non-200 response, it returns the last good cached feed with
// stale=true if available, or the error when no cached snapshot exists.
func (c *GlossaryClient) FetchGlossaries(ctx context.Context) (*GlossaryFeed, bool, error) {
	if c == nil {
		return nil, false, errors.New("glossary client not configured")
	}

	endpoint := fmt.Sprintf("%s/api/glossary", c.baseURL)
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
		return c.cachedFallback(fmt.Errorf("polaris /api/glossary returned %d", resp.StatusCode))
	}

	var feed GlossaryFeed
	if err := json.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return c.cachedFallback(err)
	}

	c.mu.Lock()
	copyFeed := feed
	c.lastFeed = &copyFeed
	c.mu.Unlock()

	return &feed, false, nil
}

func (c *GlossaryClient) cachedFallback(err error) (*GlossaryFeed, bool, error) {
	c.mu.RLock()
	cached := c.lastFeed
	c.mu.RUnlock()
	if cached != nil {
		return cached, true, nil
	}
	return nil, false, err
}
