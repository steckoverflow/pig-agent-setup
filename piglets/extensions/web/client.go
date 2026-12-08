package web

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

const (
	requestTimeout = 15 * time.Second
	maxRedirects   = 5
	userAgent      = "pig-researcher/1.0 (+https://pi-in-go.dev)"
)

// client holds the HTTP client and settings shared by both tools.
type client struct {
	http     *http.Client
	braveURL string
	apiKey   func() string
	budget   budget
}

// newClient returns a client whose dialer refuses non-public addresses.
// allowLocal disables that check; only tests set it, to reach httptest servers.
func newClient(allowLocal bool) *client {
	dialer := &net.Dialer{Timeout: requestTimeout}
	if !allowLocal {
		dialer.Control = refuseLocal
	}
	transport := &http.Transport{
		// No proxy: the address checked at connect time must be the page's own address.
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   requestTimeout,
		ResponseHeaderTimeout: requestTimeout,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	return &client{
		http: &http.Client{
			Transport: transport,
			Timeout:   requestTimeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= maxRedirects {
					return fmt.Errorf("stopped after %d redirects", maxRedirects)
				}
				if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
					return fmt.Errorf("redirect to unsupported scheme %q refused", req.URL.Scheme)
				}
				return nil
			},
		},
		braveURL: "https://api.search.brave.com/res/v1/web/search",
		apiKey:   func() string { return "" },
	}
}

// errLocalAddress marks a connection refused because of its address.
var errLocalAddress = errors.New("refused: loopback, private and link-local addresses are not allowed")

// refuseLocal runs after DNS resolution, on the IP the socket is about to
// connect to, so DNS rebinding and redirects cannot reach a local service.
func refuseLocal(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("%w (%s)", errLocalAddress, address)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("%w (%s)", errLocalAddress, address)
	}
	if isLocal(ip) {
		return fmt.Errorf("%w (%s)", errLocalAddress, ip)
	}
	return nil
}

// sharedAddressSpace is 100.64.0.0/10 (carrier-grade NAT, also Tailscale).
var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10")

func isLocal(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsUnspecified() ||
		sharedAddressSpace.Contains(ip)
}
