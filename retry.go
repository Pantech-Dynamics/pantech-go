package pantech

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	mathrand "math/rand/v2"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	baseDelay     = 500 * time.Millisecond
	maxDelay      = 8 * time.Second
	maxRetryAfter = 60 * time.Second
)

// noReplay lists the routes the API documents as not replaying a request with
// the same Idempotency-Key: a retry after a lost answer would act again (or
// lose a generated private key or a new secret), so they are not retried.
var noReplay = []struct {
	method string
	path   *regexp.Regexp
}{
	{http.MethodPost, regexp.MustCompile(`^/ssh-keys$`)},
	{http.MethodDelete, regexp.MustCompile(`^/ssh-keys/[^/]+$`)},
	{http.MethodPost, regexp.MustCompile(`^/instances/[^/]+/console$`)},
	{http.MethodPost, regexp.MustCompile(`^/instances/[^/]+/address-rotation/rotate$`)},
	{http.MethodPost, regexp.MustCompile(`^/webhooks/[^/]+/test$`)},
	{http.MethodDelete, regexp.MustCompile(`^/webhooks/[^/]+$`)},
	{http.MethodPost, regexp.MustCompile(`^/webhooks/[^/]+/rotate-secret$`)},
	{http.MethodPost, regexp.MustCompile(`^/webhooks/[^/]+/deliveries/[^/]+/redeliver$`)},
	{http.MethodPost, regexp.MustCompile(`^/object-storage/keys$`)},
	{http.MethodDelete, regexp.MustCompile(`^/object-storage/keys/[^/]+$`)},
	{http.MethodPost, regexp.MustCompile(`^/buckets/[^/]+/empty$`)},
	{http.MethodPost, regexp.MustCompile(`^/buckets/[^/]+/objects/copy$`)},
	{http.MethodPost, regexp.MustCompile(`^/buckets/[^/]+/objects/delete$`)},
	{http.MethodPost, regexp.MustCompile(`^/buckets/[^/]+/objects/restore-version$`)},
	{http.MethodPost, regexp.MustCompile(`^/buckets/[^/]+/objects/multipart/start$`)},
	{http.MethodPost, regexp.MustCompile(`^/buckets/[^/]+/objects/multipart/complete$`)},
	{http.MethodPost, regexp.MustCompile(`^/cloud-connections/[^/]+/agent-enrollments$`)},
	{http.MethodPost, regexp.MustCompile(`^/databases/[^/]+/iam-token$`)},
	{http.MethodPost, regexp.MustCompile(`^/instances/[^/]+/app/credentials$`)},
	{http.MethodPost, regexp.MustCompile(`^/tunnel-credentials$`)},
	// Alert rule changes, tests and acknowledgements are not replayed: a
	// retried test would send a second test alert. (Creating a rule is.)
	{http.MethodPatch, regexp.MustCompile(`^/alert-rules/[^/]+$`)},
	{http.MethodDelete, regexp.MustCompile(`^/alert-rules/[^/]+$`)},
	{http.MethodPost, regexp.MustCompile(`^/alert-rules/[^/]+/test$`)},
	{http.MethodPost, regexp.MustCompile(`^/alerts/[^/]+/acknowledge$`)},
}

// notRetried429 are the 429 codes that are returned at once, even though a
// 429 is otherwise retried after its Retry-After: waiting one out only to
// act again is not what the caller asked for. ALERT_TEST_TOO_SOON (one test
// a minute per rule) would otherwise hold the call for a minute and then
// send a test the caller may no longer want.
var notRetried429 = map[string]bool{
	CodeAlertTestTooSoon: true,
}

// refusedUntilLater reports whether a 429 answer carries one of the
// notRetried429 codes.
func refusedUntilLater(status int, body []byte) bool {
	if status != http.StatusTooManyRequests {
		return false
	}
	var p struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(body, &p) != nil {
		return false
	}
	return notRetried429[p.Code]
}

// replaysOnRetry reports whether a retried request is answered from the
// API's idempotency record rather than acted on again.
func replaysOnRetry(method, path string) bool {
	path = strings.TrimRight(path, "/")
	for _, r := range noReplay {
		if r.method == method && r.path.MatchString(path) {
			return false
		}
	}
	return true
}

// shouldRetry is the retry policy. A 429 was refused before anything ran, so
// it is retried on every route. Network errors and 500, 502, 503 and 504 are
// retried where the API replays, which is every GET and every write except
// the noReplay routes.
func shouldRetry(replays bool, status int, err error) bool {
	if err == nil && status == http.StatusTooManyRequests {
		return true
	}
	if !replays {
		return false
	}
	if err != nil {
		return true
	}
	switch status {
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// backoff is the server's Retry-After when it sent one (capped), else
// exponential backoff from 500ms up to 8s with jitter.
func (c *Client) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return min(retryAfter, maxRetryAfter)
	}
	d := baseDelay << attempt
	if d <= 0 || d > maxDelay {
		d = maxDelay
	}
	return c.jitter(d)
}

// parseRetryAfter reads Retry-After in seconds or as an HTTP date.
func parseRetryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil && t.After(now) {
		return t.Sub(now)
	}
	return 0
}

// sleepContext waits for d, or returns early with ctx's error.
func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// halfJitter is a random duration in [d/2, d], so clients throttled together
// do not retry together.
func halfJitter(d time.Duration) time.Duration {
	half := d / 2
	if half <= 0 {
		return d
	}
	return half + mathrand.N(half+1)
}

// newIdempotencyKey returns a random UUID (version 4).
func newIdempotencyKey() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("pantech: generating an Idempotency-Key: %w", err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
