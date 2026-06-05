package githubclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetRetriesOnThrottleThenSucceeds(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		io.WriteString(w, "ok-body")
	}))
	defer srv.Close()

	c := New(Config{Tokens: nil, MaxRetries: 3})
	body, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != "ok-body" {
		t.Fatalf("got %q", string(body))
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 1 retry (2 calls), got %d", calls)
	}
}

func TestGetUsesTokenAuthHeader(t *testing.T) {
	got := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Header.Get("Authorization")
		io.WriteString(w, "x")
	}))
	defer srv.Close()

	c := New(Config{Tokens: []string{"ghp_abc"}, MaxRetries: 1})
	if _, err := c.Get(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}
	select {
	case auth := <-got:
		if auth != "token ghp_abc" {
			t.Fatalf("auth header = %q", auth)
		}
	case <-time.After(time.Second):
		t.Fatal("handler not called")
	}
}
