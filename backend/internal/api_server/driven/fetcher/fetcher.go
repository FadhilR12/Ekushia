package fetcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/ghazlabs/ekushia/backend/internal/shared/utils"
)

const (
	defaultTimeout  = 5 * time.Second
	defaultMaxBytes = 1 << 20 // 1 MB
	maxRedirects    = 3
	userAgent       = "Mozilla/5.0 (compatible; EkushiaBot/1.0; +https://idnremote.com)"
)

var (
	// ErrBlockedAddress is returned for a link that leads to a private,
	// loopback or otherwise internal address.
	ErrBlockedAddress = errors.New("the address is not public")
	// ErrUnsupportedPage is returned for a page that isn't HTML or text.
	ErrUnsupportedPage = errors.New("the page is not html or text")
)

// Fetcher implements core.PageFetcher. It only reaches public addresses: the
// address is checked after DNS resolution, on every connection, so a
// redirect or a DNS answer can't lead it inside the network (SSRF).
type Fetcher struct {
	FetcherConfig
	client *http.Client
}

type FetcherConfig struct {
	// Timeout of the whole fetch, 5 seconds when zero.
	Timeout time.Duration
	// MaxBytes caps the body read, 1 MB when zero.
	MaxBytes int64
	// AllowPrivate lets tests fetch from a local test server. Never set it
	// in production.
	AllowPrivate bool
}

func NewFetcher(cfg FetcherConfig) (*Fetcher, error) {
	err := utils.ValidateStruct(cfg)
	if err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.MaxBytes == 0 {
		cfg.MaxBytes = defaultMaxBytes
	}

	dialer := &net.Dialer{
		Timeout: cfg.Timeout,
		Control: func(network, address string, _ syscall.RawConn) error {
			if cfg.AllowPrivate {
				return nil
			}
			return checkPublic(address)
		},
	}
	transport := &http.Transport{
		// a proxy from the env would bypass the address check
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   cfg.Timeout,
		ResponseHeaderTimeout: cfg.Timeout,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
	}
	client := &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			return checkScheme(req.URL)
		},
	}
	return &Fetcher{FetcherConfig: cfg, client: client}, nil
}

func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid link: %w", err)
	}
	if err := checkScheme(u); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to build the request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,text/plain;q=0.9")
	req.Header.Set("Accept-Language", "id,en;q=0.8")

	resp, err := f.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch the page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("the page responded %d", resp.StatusCode)
	}
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	body := io.LimitReader(resp.Body, f.MaxBytes)
	switch {
	case mediaType == "" || mediaType == "text/html" || mediaType == "application/xhtml+xml":
		return htmlToText(body), nil
	case strings.HasPrefix(mediaType, "text/"):
		b, err := io.ReadAll(body)
		if err != nil {
			return "", fmt.Errorf("failed to read the page: %w", err)
		}
		return string(b), nil
	default:
		return "", ErrUnsupportedPage
	}
}

func checkScheme(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	if u.User != nil {
		return errors.New("links with credentials are not fetched")
	}
	return nil
}

// checkPublic refuses an address that isn't on the public internet. It runs
// on the resolved address, right before connecting.
func checkPublic(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid address: %w", err)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("invalid ip: %w", err)
	}
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() || ip.IsInterfaceLocalMulticast() || isBlockedRange(ip) {
		return ErrBlockedAddress
	}
	return nil
}

// blockedRanges are global unicast ranges that are still not public.
var blockedRanges = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("0.0.0.0/8"),       // this network
	netip.MustParsePrefix("64:ff9b::/96"),    // NAT64, may map to private IPv4
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("fc00::/7"),        // unique local
}

func isBlockedRange(ip netip.Addr) bool {
	for _, p := range blockedRanges {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}
