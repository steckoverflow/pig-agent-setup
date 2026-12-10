package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	defaultSearchCount = 10
	maxSearchCount     = 20 // Brave's limit
)

type braveResponse struct {
	Web struct {
		Results []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Description string `json:"description"`
		} `json:"results"`
	} `json:"web"`
}

// search queries Brave and formats the results as a numbered list of
// title, URL and snippet.
func (c *client) search(ctx context.Context, query string, count int) (string, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return "", errors.New("query is empty")
	}
	key := c.apiKey()
	if key == "" {
		return "", fmt.Errorf("%s is not set; web_search needs a Brave Search API key", braveKeyEnv)
	}
	if err := c.budget.takeSearch(); err != nil {
		return "", err
	}
	count = min(max(count, 1), maxSearchCount)

	u, err := url.Parse(c.braveURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("q", query)
	q.Set("count", strconv.Itoa(count))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-Subscription-Token", key)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("brave search: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload))
	if err != nil {
		return "", fmt.Errorf("brave search: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("brave search: HTTP %d: %s", resp.StatusCode, firstLine(string(body), 300))
	}
	var br braveResponse
	if err := json.Unmarshal(body, &br); err != nil {
		return "", fmt.Errorf("brave search: bad response: %w", err)
	}

	results := br.Web.Results
	if len(results) > count {
		results = results[:count]
	}
	if len(results) == 0 {
		return fmt.Sprintf("No results for %q.", query), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d results for %q:\n", len(results), query)
	for i, r := range results {
		fmt.Fprintf(&b, "\n%d. %s\n   %s\n", i+1, cleanSnippet(r.Title), r.URL)
		if s := cleanSnippet(r.Description); s != "" {
			fmt.Fprintf(&b, "   %s\n", s)
		}
	}
	return b.String(), nil
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

// cleanSnippet removes the <strong> highlighting Brave puts in snippets.
func cleanSnippet(s string) string {
	s = html.UnescapeString(tagRe.ReplaceAllString(s, ""))
	return strings.Join(strings.Fields(s), " ")
}

func firstLine(s string, limit int) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > limit {
		s = s[:limit] + "…"
	}
	return s
}
