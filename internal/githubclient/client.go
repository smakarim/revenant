package githubclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"
)

// Config configures a Client.
type Config struct {
	Tokens     []string // optional PATs; empty = keyless (IP-rate-limited)
	MaxRetries int      // throttle retries before giving up (default 5)
	HTTP       *http.Client
}

// Client is the shared, throttle-aware HTTP front for all stages. A token pool is
// rotated round-robin; throttle responses are retried with backoff, never failed.
type Client struct {
	tokens     []string
	next       uint64
	maxRetries int
	http       *http.Client
}

// New builds a Client.
func New(cfg Config) *Client {
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 5
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{
		tokens:     cfg.Tokens,
		maxRetries: cfg.MaxRetries,
		http:       cfg.HTTP,
	}
}

// pickToken returns the next token round-robin, or "" when keyless.
func (c *Client) pickToken() string {
	if len(c.tokens) == 0 {
		return ""
	}
	i := atomic.AddUint64(&c.next, 1)
	return c.tokens[int(i)%len(c.tokens)]
}

// Get performs a throttle-aware GET, returning the response body bytes.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		if tok := c.pickToken(); tok != "" {
			req.Header.Set("Authorization", "token "+tok)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if IsThrottle(resp) {
			delay := RetryDelay(resp, attempt)
			resp.Body.Close()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
			lastErr = fmt.Errorf("throttled (status %d)", resp.StatusCode)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusNotFound {
			return nil, ErrNotFound
		}
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("GET %s: status %d", url, resp.StatusCode)
		}
		return body, nil
	}
	return nil, fmt.Errorf("GET %s: exhausted retries: %w", url, lastErr)
}

// ErrNotFound is returned for 404 responses (used by brute-force to mean "no such commit").
var ErrNotFound = fmt.Errorf("not found")
