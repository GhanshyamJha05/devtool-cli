package utils

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultMaxRedirects is the maximum number of HTTP redirects followed by the client.
const DefaultMaxRedirects = 10

// RequestOptions configures an HTTP request made by FetchWithOptions.
type RequestOptions struct {
	URL     string
	Method  string
	Headers []string
	Body    io.Reader
}

// HTTPResponse holds structured data about the API response.
type HTTPResponse struct {
	StatusCode    int
	Status        string
	BodyReader    io.ReadCloser
	Duration      time.Duration
	Headers       http.Header
	ContentLength int64
}

// FetchData performs an HTTP GET with timeout, URL validation, and structured response.
func FetchData(rawURL string) (*HTTPResponse, error) {
	return FetchWithOptions(RequestOptions{
		URL:    rawURL,
		Method: http.MethodGet,
	})
}

// FetchWithOptions performs an HTTP request with timeout, redirect limits, TLS hardening, and URL validation.
func FetchWithOptions(opts RequestOptions) (*HTTPResponse, error) {
	// Step 1: Validate the URL before making any network call
	if err := validateURL(opts.URL); err != nil {
		return nil, err
	}

	method := strings.ToUpper(strings.TrimSpace(opts.Method))
	if method == "" {
		method = http.MethodGet
	}

	req, err := http.NewRequest(method, opts.URL, opts.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	for _, h := range opts.Headers {
		parts := strings.SplitN(h, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid header %q: expected 'Key: Value' format", h)
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if key == "" {
			return nil, fmt.Errorf("invalid header %q: header name cannot be empty", h)
		}
		req.Header.Add(key, val)
	}

	// Step 2: Create a hardened client with timeout, TLS 1.2+, proxy env, and redirect limit
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= DefaultMaxRedirects {
				return fmt.Errorf("stopped after %d redirects", DefaultMaxRedirects)
			}
			return nil
		},
	}

	// Step 3: Track how long the request takes
	start := time.Now()

	resp, err := client.Do(req)
	if err != nil {
		// Differentiate between common failure types for better UX
		if strings.Contains(err.Error(), "no such host") {
			return nil, fmt.Errorf("DNS resolution failed — host not found %q: %w", opts.URL, err)
		}
		if strings.Contains(err.Error(), "timeout") {
			return nil, fmt.Errorf("request timed out after 10s %q: %w", opts.URL, err)
		}
		return nil, fmt.Errorf("network error: %w", err)
	}
	duration := time.Since(start)

	return &HTTPResponse{
		StatusCode:    resp.StatusCode,
		Status:        resp.Status,
		BodyReader:    resp.Body,
		Duration:      duration,
		Headers:       resp.Header,
		ContentLength: resp.ContentLength,
	}, nil
}

// validateURL checks that the URL has a valid scheme and host.
func validateURL(rawURL string) error {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format %q: %w", rawURL, err)
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("URL must include scheme and host (e.g., https://example.com), got: %s", rawURL)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme '%s' — only http and https are allowed", parsed.Scheme)
	}

	return nil
}
