package githubclient

import (
	"math"
	"net/http"
	"strconv"
	"time"
)

// IsThrottle reports whether resp is a rate-limit/throttle response that should
// be retried rather than treated as a hard failure. This is the #3658 fix: a 403
// with remaining==0, or any Retry-After, or a 429, is throttling — NOT "forbidden"
// and NOT "secret unverified".
func IsThrottle(resp *http.Response) bool {
	if resp == nil {
		return false
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return true
	}
	if resp.StatusCode == http.StatusForbidden {
		if resp.Header.Get("Retry-After") != "" {
			return true
		}
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			return true
		}
	}
	return false
}

// RetryDelay returns how long to wait before retrying a throttled request.
// Honors Retry-After when present; otherwise exponential backoff by attempt.
func RetryDelay(resp *http.Response, attempt int) time.Duration {
	if resp != nil {
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil {
				return time.Duration(secs) * time.Second
			}
		}
		if reset := resp.Header.Get("X-RateLimit-Reset"); reset != "" {
			if epoch, err := strconv.ParseInt(reset, 10, 64); err == nil {
				if d := time.Until(time.Unix(epoch, 0)); d > 0 {
					return d
				}
			}
		}
	}
	backoff := time.Duration(math.Pow(2, float64(attempt))) * time.Second
	if backoff < time.Second {
		backoff = time.Second
	}
	return backoff
}
