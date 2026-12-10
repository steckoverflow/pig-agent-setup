package web

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
)

const (
	maxSearches = 5
	maxPages    = 10
)

// budget enforces the researcher's limits in code, so a model that ignores
// its prompt still cannot search or open more. One researcher run is one
// session; the counters reset at session start.
type budget struct {
	mu       sync.Mutex
	searches int
	pages    map[string]bool
}

func (b *budget) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.searches = 0
	b.pages = nil
}

// takeSearch uses one search, or explains that none are left.
func (b *budget) takeSearch() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.searches >= maxSearches {
		return fmt.Errorf("search budget used (%d of %d). Do not search again: open a result with web_fetch or write the report with the sources you have", b.searches, maxSearches)
	}
	b.searches++
	return nil
}

// takePage uses one page for a URL not opened before. Reading further into an
// opened page is free.
func (b *budget) takePage(u *url.URL) error {
	key := pageKey(u)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pages[key] {
		return nil
	}
	if len(b.pages) >= maxPages {
		return fmt.Errorf("page budget used (%d of %d). Do not open new pages: read further into an opened page with offset, or write the report with the sources you have", len(b.pages), maxPages)
	}
	if b.pages == nil {
		b.pages = map[string]bool{}
	}
	b.pages[key] = true
	return nil
}

// pageKey identifies a page: the URL without its fragment, host in lower case.
func pageKey(u *url.URL) string {
	c := *u
	c.Fragment = ""
	c.RawFragment = ""
	c.Host = strings.ToLower(c.Host)
	return c.String()
}
