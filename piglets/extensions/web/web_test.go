package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebSearch(t *testing.T) {
	if defaultSearchCount != 10 {
		t.Fatalf("defaultSearchCount = %d, want 10", defaultSearchCount)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Subscription-Token"); got != "test-key" {
			http.Error(w, "bad token "+got, http.StatusUnauthorized)
			return
		}
		if q := r.URL.Query().Get("q"); q != "go generics" {
			t.Errorf("q = %q", q)
		}
		if c := r.URL.Query().Get("count"); c != "2" {
			t.Errorf("count = %q, want 2", c)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"web":{"results":[
			{"title":"Tutorial: <strong>Generics</strong>","url":"https://go.dev/doc/tutorial/generics","description":"Learn <strong>generics</strong> &amp; more."},
			{"title":"Type parameters","url":"https://go.dev/blog/intro-generics","description":"An introduction."},
			{"title":"Extra","url":"https://example.com/extra","description":"Beyond count."}
		]}}`)
	}))
	defer srv.Close()

	c := newClient(true)
	c.braveURL = srv.URL
	c.apiKey = func() string { return "test-key" }

	out, err := c.search(context.Background(), "go generics", 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"1. Tutorial: Generics\n   https://go.dev/doc/tutorial/generics\n   Learn generics & more.",
		"2. Type parameters\n   https://go.dev/blog/intro-generics\n   An introduction.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Extra") {
		t.Errorf("output has more than count results:\n%s", out)
	}

	// count is clamped to Brave's limit of 20.
	srvCount := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c := r.URL.Query().Get("count"); c != "20" {
			t.Errorf("count = %q, want 20", c)
		}
		fmt.Fprint(w, `{"web":{"results":[]}}`)
	}))
	defer srvCount.Close()
	c.braveURL = srvCount.URL
	if out, err := c.search(context.Background(), "x", 50); err != nil || !strings.Contains(out, "No results") {
		t.Errorf("clamped search = %q, %v", out, err)
	}

	// A missing key is a clear error, not a request.
	c.apiKey = func() string { return "" }
	if _, err := c.search(context.Background(), "x", 5); err == nil || !strings.Contains(err.Error(), braveKeyEnv) {
		t.Errorf("missing key error = %v", err)
	}
}

func TestWebFetch(t *testing.T) {
	long := strings.Repeat("word ", 1500) // 7,500 characters
	mux := http.NewServeMux()
	mux.HandleFunc("/page", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><head><title>Test page</title>
			<style>body{color:red}</style><script>alert("x")</script></head>
			<body><nav>Home | About</nav>
			<h1>Heading</h1><p>First   paragraph with <a href="/x">a link</a>.</p>
			<ul><li>one</li><li>two</li></ul>
			<p hidden>secret</p>
			<footer>Copyright</footer></body></html>`)
	})
	mux.HandleFunc("/long", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, long)
	})
	mux.HandleFunc("/image", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write([]byte{0x89, 'P', 'N', 'G'})
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := newClient(true)
	ctx := context.Background()

	out, err := c.fetch(ctx, srv.URL+"/page", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Title: Test page", "# Heading", "First paragraph with a link.", "- one\n- two"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"alert", "color:red", "Home | About", "secret", "Copyright", "[truncated"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("output has %q:\n%s", unwanted, out)
		}
	}

	out, err = c.fetch(ctx, srv.URL+"/long", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Characters 0-5000 of 7499") || !strings.Contains(out, "[truncated: 2499 more characters; call web_fetch with offset=5000") {
		t.Errorf("first window lacks range or truncation note:\n%.300s", out)
	}
	out, err = c.fetch(ctx, srv.URL+"/long", 5000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Characters 5000-7499 of 7499") || strings.Contains(out, "[truncated") {
		t.Errorf("second window wrong:\n%.300s", out)
	}
	if _, err := c.fetch(ctx, srv.URL+"/long", 8000); err == nil {
		t.Error("offset past the end: no error")
	}

	if _, err := c.fetch(ctx, srv.URL+"/image", 0); err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Errorf("image content type error = %v", err)
	}
	if _, err := c.fetch(ctx, srv.URL+"/missing", 0); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Errorf("404 error = %v", err)
	}
	for _, bad := range []string{"file:///etc/passwd", "ftp://example.com/", "javascript:alert(1)", "http://user:pw@example.com/"} {
		if _, err := c.fetch(ctx, bad, 0); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}

func TestWebFetchRefusesLocalAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "local data")
	}))
	defer srv.Close()

	for _, u := range []string{
		"http://127.0.0.1/",
		srv.URL,
		"http://localhost/",
		"http://[::1]/",
		"http://0.0.0.0/",
		"http://10.0.0.1/",
		"http://172.16.0.1/",
		"http://192.168.1.1/",
		"http://169.254.169.254/latest/meta-data/",
		"http://[fe80::1]/",
		"http://[fd00::1]/",
		"http://[::ffff:127.0.0.1]/",
		"http://100.100.100.100/",
	} {
		c := newClient(false)
		out, err := c.fetch(context.Background(), u, 0)
		if err == nil {
			t.Errorf("%s: fetched %q, want refusal", u, out)
			continue
		}
		if !errors.Is(err, errLocalAddress) {
			t.Errorf("%s: error %v, want a local-address refusal", u, err)
		}
	}
}

func TestBudget(t *testing.T) {
	if maxSearches != 5 {
		t.Fatalf("maxSearches = %d, want 5", maxSearches)
	}
	if maxPages != 10 {
		t.Fatalf("maxPages = %d, want 10", maxPages)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/res/v1/web/search" {
			fmt.Fprint(w, `{"web":{"results":[]}}`)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, strings.Repeat("x", 6000))
	}))
	defer srv.Close()
	c := newClient(true)
	c.braveURL = srv.URL + "/res/v1/web/search"
	c.apiKey = func() string { return "k" }
	ctx := context.Background()

	for i := range maxSearches {
		if _, err := c.search(ctx, "q", 5); err != nil {
			t.Fatalf("search %d: %v", i+1, err)
		}
	}
	if _, err := c.search(ctx, "q", 5); err == nil || !strings.Contains(err.Error(), "search budget used") {
		t.Errorf("search %d: error %v, want budget refusal", maxSearches+1, err)
	}

	for i := range maxPages {
		if _, err := c.fetch(ctx, fmt.Sprintf("%s/p%d", srv.URL, i), 0); err != nil {
			t.Fatalf("page %d: %v", i+1, err)
		}
	}
	// Reading further into an opened page, or the same page with a fragment, is free.
	if _, err := c.fetch(ctx, srv.URL+"/p0", 5000); err != nil {
		t.Errorf("offset read of an opened page: %v", err)
	}
	if _, err := c.fetch(ctx, srv.URL+"/p1#section", 0); err != nil {
		t.Errorf("opened page with fragment: %v", err)
	}
	if _, err := c.fetch(ctx, srv.URL+"/new", 0); err == nil || !strings.Contains(err.Error(), "page budget used") {
		t.Errorf("page %d: error %v, want budget refusal", maxPages+1, err)
	}

	c.budget.reset()
	if _, err := c.search(ctx, "q", 5); err != nil {
		t.Errorf("search after reset: %v", err)
	}
	if _, err := c.fetch(ctx, srv.URL+"/new", 0); err != nil {
		t.Errorf("page after reset: %v", err)
	}
}
