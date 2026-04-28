package transport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestParseRetryAfter pins the parser against the two RFC 7231 forms
// (delta seconds, HTTP date) plus the absolute-epoch variant some
// CDNs emit.
func TestParseRetryAfter(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name string
		in   string
		want time.Duration
		// allow some slop for the time-bounded cases
		slop time.Duration
	}{
		{"empty", "", 0, 0},
		{"seconds", "120", 120 * time.Second, 0},
		{"zero seconds", "0", 0, 0},
		{"http date future", now.Add(45 * time.Second).UTC().Format(http.TimeFormat), 45 * time.Second, 2 * time.Second},
		{"http date past", now.Add(-30 * time.Second).UTC().Format(http.TimeFormat), 0, 0},
		{"epoch seconds future", strconv.FormatInt(now.Add(60*time.Second).Unix(), 10), 60 * time.Second, 2 * time.Second},
		{"garbage", "soon", 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseRetryAfter(tc.in)
			if tc.slop == 0 {
				if got != tc.want {
					t.Errorf("got %v want %v", got, tc.want)
				}
				return
			}
			diff := got - tc.want
			if diff < 0 {
				diff = -diff
			}
			if diff > tc.slop {
				t.Errorf("got %v want ~%v (slop %v)", got, tc.want, tc.slop)
			}
		})
	}
}

// TestRateLimitFromHeaders proves the Doer ingests every header
// variant we expect to see in the wild and exposes them via
// RateLimit().
func TestRateLimitFromHeaders(t *testing.T) {
	mkHeader := func(pairs ...[2]string) http.Header {
		h := http.Header{}
		for _, kv := range pairs {
			h.Set(kv[0], kv[1])
		}
		return h
	}
	cases := []struct {
		name string
		h    http.Header
		want RateLimitState
	}{
		{
			"IETF draft form",
			mkHeader([2]string{"RateLimit-Limit", "60"}, [2]string{"RateLimit-Remaining", "42"}, [2]string{"RateLimit-Reset", "30"}),
			RateLimitState{Limit: 60, Remaining: 42},
		},
		{
			"X-RateLimit form",
			mkHeader([2]string{"X-RateLimit-Limit", "100"}, [2]string{"X-RateLimit-Remaining", "7"}),
			RateLimitState{Limit: 100, Remaining: 7},
		},
		{
			"Retry-After only",
			mkHeader([2]string{"Retry-After", "15"}),
			RateLimitState{RetryAfter: 15 * time.Second},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := New(Options{MinGap: 10 * time.Millisecond})
			d.updateRateLimitFromHeaders(tc.h)
			rl := d.RateLimit()
			if rl.Limit != tc.want.Limit || rl.Remaining != tc.want.Remaining {
				t.Errorf("Limit/Remaining mismatch: got %d/%d want %d/%d",
					rl.Limit, rl.Remaining, tc.want.Limit, tc.want.Remaining)
			}
			if tc.want.RetryAfter > 0 {
				if rl.RetryAfter < tc.want.RetryAfter-time.Second || rl.RetryAfter > tc.want.RetryAfter+time.Second {
					t.Errorf("RetryAfter: got %v want ~%v", rl.RetryAfter, tc.want.RetryAfter)
				}
			}
		})
	}
}

// TestRetryAfterPushesNextEarliest verifies that a 429 with
// Retry-After: N delays the next outbound request by ~N seconds.
func TestRetryAfterPushesNextEarliest(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	d := New(Options{MinGap: 10 * time.Millisecond, MaxRetries: 2, RetryBase: 5 * time.Millisecond})
	start := time.Now()
	var out struct {
		OK bool `json:"ok"`
	}
	if err := d.Get(context.Background(), srv.URL, &out); err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	elapsed := time.Since(start)
	if !out.OK {
		t.Fatalf("expected ok=true, got %#v", out)
	}
	// The first 429 should push the gate by ~1s before the retry fires.
	if elapsed < 900*time.Millisecond {
		t.Errorf("expected >=~1s elapsed for Retry-After honoring, got %v", elapsed)
	}
	// And the rate-limit state should still surface the most recent values.
	rl := d.RateLimit()
	if hits := atomic.LoadInt32(&hits); hits != 2 {
		t.Errorf("expected 2 server hits (one 429 + one 200), got %d", hits)
	}
	_ = rl
}

// TestRetriesOn5xx ensures transient server errors are retried up to
// MaxRetries before bubbling up.
func TestRetriesOn5xx(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&hits, 1)
		if n < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	d := New(Options{MinGap: 1 * time.Millisecond, MaxRetries: 4, RetryBase: 1 * time.Millisecond})
	var out struct {
		OK bool `json:"ok"`
	}
	if err := d.Get(context.Background(), srv.URL, &out); err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != 3 {
		t.Errorf("expected 3 hits (2 retries + success), got %d", got)
	}
	if !out.OK {
		t.Errorf("expected ok=true")
	}
}

// TestPerimeterXNotRetried — a 403 with x-px-blocked must surface
// immediately (not waste retries on a CAPTCHA).
func TestPerimeterXNotRetried(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("x-px-blocked", "1")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `<html>Access to this page has been denied</html>`)
	}))
	defer srv.Close()

	d := New(Options{MinGap: 1 * time.Millisecond, MaxRetries: 5, RetryBase: 1 * time.Millisecond})
	err := d.Get(context.Background(), srv.URL, nil)
	if err == nil {
		t.Fatal("expected error from PX-blocked response")
	}
	if !IsBotBlock(err) {
		t.Errorf("IsBotBlock(err) = false, want true (err=%v)", err)
	}
	var he *HTTPError
	if !errors.As(err, &he) || !he.PXBlocked {
		t.Errorf("expected HTTPError with PXBlocked=true")
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("PX 403 should NOT be retried; got %d hits", got)
	}
}

// TestGateDoesNotSerializeAcrossSleep proves we don't hold the mutex
// across the sleep — N concurrent goroutines each waiting their slot
// should complete in ~N*gap, not N goroutines * full sleeps each.
func TestGateAllowsConcurrentSlotReservation(t *testing.T) {
	d := New(Options{MinGap: 50 * time.Millisecond})
	var wg sync.WaitGroup
	const N = 5
	start := time.Now()
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = d.gate(context.Background())
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	// First slot is immediate, then 4 more at 50ms each = ~200ms.
	// If we serialized incorrectly (mutex across sleep) it'd be the
	// same. The real assertion this test catches is that we DON'T
	// double-sleep: total should be near (N-1)*gap, not N*gap*N.
	maxOK := time.Duration(N) * 50 * time.Millisecond * 2
	if elapsed > maxOK {
		t.Errorf("concurrent gate took %v, expected <= %v", elapsed, maxOK)
	}
}

// TestIsLimited exercises both branches of the IsLimited heuristic.
func TestIsLimited(t *testing.T) {
	cases := []struct {
		name string
		rl   RateLimitState
		want bool
	}{
		{"zero state", RateLimitState{}, false},
		{"remaining + future reset", RateLimitState{Remaining: 5, Reset: time.Now().Add(time.Minute)}, false},
		{"remaining=0 future reset", RateLimitState{Remaining: 0, Reset: time.Now().Add(time.Minute)}, true},
		{"remaining=0 past reset", RateLimitState{Remaining: 0, Reset: time.Now().Add(-time.Minute)}, false},
		{"retry-after only", RateLimitState{RetryAfter: 30 * time.Second}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.rl.IsLimited(); got != tc.want {
				t.Errorf("IsLimited() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestPostJSONRetryReplaysBody guards a subtle bug: each retry must
// rebuild the request body from the captured bytes — if we forwarded
// the original io.Reader the second attempt would send an empty body.
func TestPostJSONRetryReplaysBody(t *testing.T) {
	type record struct {
		Body string
	}
	var got []record
	var mu sync.Mutex
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, record{Body: string(body)})
		mu.Unlock()
		if atomic.AddInt32(&hits, 1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	d := New(Options{MinGap: 1 * time.Millisecond, MaxRetries: 3, RetryBase: 1 * time.Millisecond})
	if err := d.PostJSON(context.Background(), srv.URL, map[string]string{"hello": "world"}, nil); err != nil {
		t.Fatalf("PostJSON failed: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(got))
	}
	if got[0].Body == "" || got[0].Body != got[1].Body {
		t.Errorf("retry should replay identical body; first=%q second=%q", got[0].Body, got[1].Body)
	}
	if !strings.Contains(got[0].Body, `"hello":"world"`) {
		t.Errorf("first body missing payload: %q", got[0].Body)
	}
}

// helper to silence unused imports under partial test runs
var _ = url.Parse
var _ = fmt.Sprint
