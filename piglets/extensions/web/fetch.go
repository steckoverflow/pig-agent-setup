package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
)

const (
	maxDownload   = 2 << 20 // 2 MB
	charsPerFetch = 5000
)

// fetch downloads one page and returns up to charsPerFetch characters of its
// text, starting at offset.
func (c *client) fetch(ctx context.Context, rawURL string, offset int) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", fmt.Errorf("bad URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("only http and https URLs are allowed, got %q", rawURL)
	}
	if u.Host == "" {
		return "", fmt.Errorf("URL has no host: %q", rawURL)
	}
	if u.User != nil {
		return "", errors.New("URLs with credentials are not allowed")
	}
	if offset < 0 {
		return "", errors.New("offset must be 0 or more")
	}
	if err := c.budget.takePage(u); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html, text/plain;q=0.9")

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, errLocalAddress) {
			return "", fmt.Errorf("fetch %s: %w", u.Redacted(), errLocalAddress)
		}
		return "", fmt.Errorf("fetch %s: %w", u.Redacted(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("fetch %s: HTTP %d", u.Redacted(), resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = ""
	}
	if mediaType != "text/html" && mediaType != "text/plain" {
		return "", fmt.Errorf("fetch %s: content type %q is not supported (only text/html and text/plain)", u.Redacted(), contentType)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return "", fmt.Errorf("fetch %s: %w", u.Redacted(), err)
	}
	capped := len(raw) > maxDownload
	if capped {
		raw = raw[:maxDownload]
	}
	decoded, err := charset.NewReader(bytes.NewReader(raw), contentType)
	if err != nil {
		decoded = bytes.NewReader(raw)
	}

	var title, text string
	if mediaType == "text/html" {
		title, text, err = htmlToText(decoded)
		if err != nil {
			return "", fmt.Errorf("fetch %s: %w", u.Redacted(), err)
		}
	} else {
		b, err := io.ReadAll(decoded)
		if err != nil {
			return "", fmt.Errorf("fetch %s: %w", u.Redacted(), err)
		}
		text = normalizePlain(string(b))
	}

	return page(resp.Request.URL.String(), title, text, offset, capped)
}

// page formats one window of the page text.
func page(finalURL, title, text string, offset int, capped bool) (string, error) {
	total := utf8.RuneCountInString(text)
	if total == 0 {
		return fmt.Sprintf("URL: %s\nTitle: %s\n\n[no text found on this page]\n", finalURL, title), nil
	}
	if offset >= total {
		return "", fmt.Errorf("offset %d is past the end of the text (%d characters)", offset, total)
	}
	runes := []rune(text)
	end := min(offset+charsPerFetch, total)

	var b strings.Builder
	fmt.Fprintf(&b, "URL: %s\n", finalURL)
	if title != "" {
		fmt.Fprintf(&b, "Title: %s\n", title)
	}
	fmt.Fprintf(&b, "Characters %d-%d of %d\n\n", offset, end, total)
	b.WriteString(string(runes[offset:end]))
	b.WriteString("\n")
	if end < total {
		fmt.Fprintf(&b, "\n[truncated: %d more characters; call web_fetch with offset=%d to read further]\n", total-end, end)
	}
	if capped {
		b.WriteString("\n[download stopped at 2 MB; the rest of the page is missing]\n")
	}
	return b.String(), nil
}

func normalizePlain(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		out = append(out, l)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
