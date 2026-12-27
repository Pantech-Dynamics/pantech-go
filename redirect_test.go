package pantech

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// A redirect is never followed, with the default HTTP client or one the
// caller set to follow redirects: the other host never receives the request
// or the API key, and the caller's client is left unchanged.
func TestRedirectsAreNeverFollowed(t *testing.T) {
	var elsewhere atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		elsewhere.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer other.Close()
	for _, status := range []int{301, 302, 303, 307, 308} {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL+"/steal", status)
		}))
		follows := &http.Client{}
		for name, opts := range map[string][]Option{
			"default client":   nil,
			"following client": {WithHTTPClient(follows)},
		} {
			c, err := NewClient(append([]Option{WithAPIKey("PAN_test_secret"), WithBaseURL(api.URL + "/public/v1"), WithMaxRetries(0)}, opts...)...)
			if err != nil {
				t.Fatal(err)
			}
			err = c.Do(context.Background(), http.MethodGet, "/regions", nil, nil, nil)
			if !errors.Is(err, ErrRedirect) {
				t.Fatalf("%s, %d: err = %v, want ErrRedirect", name, status, err)
			}
			if strings.Contains(err.Error(), "PAN_test_secret") {
				t.Fatalf("the key is in the error: %v", err)
			}
		}
		if follows.CheckRedirect != nil {
			t.Fatal("the caller's client was changed")
		}
		api.Close()
	}
	if n := elsewhere.Load(); n != 0 {
		t.Fatalf("the other host received %d requests", n)
	}
}
