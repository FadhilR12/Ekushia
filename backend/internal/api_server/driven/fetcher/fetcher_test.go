package fetcher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchRefusesPrivateAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("internal secret"))
	}))
	defer srv.Close()

	f, err := NewFetcher(FetcherConfig{})
	require.NoError(t, err)

	for _, u := range []string{
		srv.URL, // 127.0.0.1
		"http://10.0.0.1/",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::1]/",
		"http://localhost/",
	} {
		_, err := f.Fetch(context.Background(), u)
		assert.Error(t, err, u)
	}
}

func TestFetchRefusesOtherSchemes(t *testing.T) {
	f, err := NewFetcher(FetcherConfig{AllowPrivate: true})
	require.NoError(t, err)
	for _, u := range []string{"file:///etc/passwd", "ftp://example.com/", "http://user:pass@example.com/"} {
		_, err := f.Fetch(context.Background(), u)
		assert.Error(t, err, u)
	}
}

func TestFetchRefusesRedirectToOtherScheme(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "file:///etc/passwd", http.StatusFound)
	}))
	defer srv.Close()

	f, err := NewFetcher(FetcherConfig{AllowPrivate: true})
	require.NoError(t, err)
	_, err = f.Fetch(context.Background(), srv.URL)
	assert.Error(t, err)
}

func TestFetchHTMLToText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><head>
			<title>Remote Data Annotator</title>
			<meta name="description" content="Pay a registration fee to start.">
			<style>.x{color:red}</style>
			<script>var secret = "telegram";</script>
		</head><body><h1>Hiring</h1><p>Contact us on <b>WhatsApp only</b>.</p>
		<noscript>enable js</noscript></body></html>`))
	}))
	defer srv.Close()

	f, err := NewFetcher(FetcherConfig{AllowPrivate: true})
	require.NoError(t, err)
	text, err := f.Fetch(context.Background(), srv.URL)
	require.NoError(t, err)
	assert.Contains(t, text, "Remote Data Annotator")
	assert.Contains(t, text, "Pay a registration fee to start.")
	assert.Contains(t, text, "Contact us on WhatsApp only")
	assert.NotContains(t, text, "telegram")
	assert.NotContains(t, text, "color:red")
	assert.NotContains(t, text, "enable js")
}

func TestFetchCapsTheBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(strings.Repeat("a", 5000)))
	}))
	defer srv.Close()

	f, err := NewFetcher(FetcherConfig{AllowPrivate: true, MaxBytes: 1000})
	require.NoError(t, err)
	text, err := f.Fetch(context.Background(), srv.URL)
	require.NoError(t, err)
	assert.Len(t, text, 1000)
}

func TestFetchTimesOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()

	f, err := NewFetcher(FetcherConfig{AllowPrivate: true, Timeout: 50 * time.Millisecond})
	require.NoError(t, err)
	_, err = f.Fetch(context.Background(), srv.URL)
	assert.Error(t, err)
}

func TestFetchRefusesBinary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF"))
	}))
	defer srv.Close()

	f, err := NewFetcher(FetcherConfig{AllowPrivate: true})
	require.NoError(t, err)
	_, err = f.Fetch(context.Background(), srv.URL)
	assert.ErrorIs(t, err, ErrUnsupportedPage)
}

func TestCheckPublic(t *testing.T) {
	blocked := []string{"127.0.0.1:80", "10.1.2.3:80", "172.16.0.1:443", "192.168.1.1:80",
		"169.254.169.254:80", "100.64.0.1:80", "0.0.0.0:80", "[::1]:80", "[fd00::1]:80", "[::ffff:127.0.0.1]:80"}
	for _, a := range blocked {
		assert.ErrorIs(t, checkPublic(a), ErrBlockedAddress, a)
	}
	for _, a := range []string{"1.1.1.1:443", "[2606:4700:4700::1111]:443"} {
		assert.NoError(t, checkPublic(a), a)
	}
}
