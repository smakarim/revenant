package githubclient

import (
	"net/http"
	"testing"
	"time"
)

func TestClassifyThrottle(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		headers map[string]string
		want    bool
	}{
		{"primary exhausted", 403, map[string]string{"X-RateLimit-Remaining": "0"}, true},
		{"secondary limit", 403, map[string]string{"Retry-After": "60"}, true},
		{"too many requests", 429, nil, true},
		{"real forbidden", 403, map[string]string{"X-RateLimit-Remaining": "57"}, false},
		{"ok", 200, nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := &http.Response{StatusCode: c.status, Header: http.Header{}}
			for k, v := range c.headers {
				resp.Header.Set(k, v)
			}
			if got := IsThrottle(resp); got != c.want {
				t.Fatalf("IsThrottle=%v want %v", got, c.want)
			}
		})
	}
}

func TestRetryDelay(t *testing.T) {
	resp := &http.Response{StatusCode: 403, Header: http.Header{}}
	resp.Header.Set("Retry-After", "5")
	if d := RetryDelay(resp, 0); d != 5*time.Second {
		t.Fatalf("Retry-After honored: got %v", d)
	}
	resp2 := &http.Response{StatusCode: 429, Header: http.Header{}}
	if d := RetryDelay(resp2, 2); d < time.Second {
		t.Fatalf("expected backoff >=1s, got %v", d)
	}
}
