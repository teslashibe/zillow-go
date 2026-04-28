// Package transport is the low-level HTTP layer for zillow-go: a
// browser-faithful http.Client with cookie jar, realistic headers, an
// adaptive header-aware rate limiter, retry-with-backoff for 429/5xx
// responses, and helpers for JSON-shaped requests and PerimeterX-aware
// error classification.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HTTPError is returned by Do/JSON when the server replies with a
// non-2xx status. The body is captured verbatim (truncated to MaxBody)
// for diagnostics. PXBlocked is true when the response carried the
// x-px-blocked header (PerimeterX challenge). Retry holds the
// server-suggested wait from the Retry-After header, or 0.
type HTTPError struct {
	URL       string
	Status    int
	Body      string
	PXBlocked bool
	Retry     time.Duration
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("zillow transport: %s -> %d: %s", e.URL, e.Status, truncate(e.Body, 200))
}

// MaxBody bounds how much of an error body is read into HTTPError.
const MaxBody = 16 * 1024

// Default retry knobs.
const (
	defaultMaxRetries = 3
	defaultRetryBase  = 500 * time.Millisecond
	defaultMinGap     = 750 * time.Millisecond
	maxBackoff        = 30 * time.Second
)

// Options configure a Doer.
type Options struct {
	Jar        http.CookieJar
	UserAgent  string
	Timeout    time.Duration
	MinGap     time.Duration
	MaxRetries int           // 0 = default (3); set to 1 to disable retries
	RetryBase  time.Duration // exponential backoff base; 0 = default 500ms
}

// RateLimitState captures the most recently observed rate-limit
// signals from response headers. All fields are zero-valued until a
// response carrying the corresponding header is received.
type RateLimitState struct {
	Limit      int           `json:"limit"`
	Remaining  int           `json:"remaining"`
	Reset      time.Time     `json:"reset"`
	RetryAfter time.Duration `json:"retryAfter"`
}

// IsLimited reports whether the current state indicates requests are
// blocked or should be paused.
func (r RateLimitState) IsLimited() bool {
	if !r.Reset.IsZero() && r.Remaining == 0 && time.Now().Before(r.Reset) {
		return true
	}
	return r.RetryAfter > 0
}

// ResetIn returns how long until the rate-limit window resets, or 0 if
// the reset is unknown / in the past.
func (r RateLimitState) ResetIn() time.Duration {
	if r.Reset.IsZero() {
		return 0
	}
	if d := time.Until(r.Reset); d > 0 {
		return d
	}
	return 0
}

// Doer is a thin wrapper over *http.Client that injects browser
// headers, gates requests behind an adaptive rate limiter, and
// unmarshals JSON for callers. Safe for concurrent use.
type Doer struct {
	client     *http.Client
	userAgent  string
	maxRetries int
	retryBase  time.Duration

	// One mutex protects the rate-limit slot reservation, the static
	// floor, and the latest RateLimitState. Everything inside the
	// critical section is fast (math + map writes) — we never hold
	// the mutex across a sleep or a network call.
	mu           sync.Mutex
	nextEarliest time.Time
	minGap       time.Duration
	rl           RateLimitState
}

// New constructs a Doer.
func New(opt Options) *Doer {
	if opt.Timeout <= 0 {
		opt.Timeout = 30 * time.Second
	}
	if opt.MinGap <= 0 {
		opt.MinGap = defaultMinGap
	}
	mr := opt.MaxRetries
	if mr <= 0 {
		mr = defaultMaxRetries
	}
	rb := opt.RetryBase
	if rb <= 0 {
		rb = defaultRetryBase
	}
	return &Doer{
		client: &http.Client{
			Jar:     opt.Jar,
			Timeout: opt.Timeout,
		},
		userAgent:  opt.UserAgent,
		maxRetries: mr,
		retryBase:  rb,
		minGap:     opt.MinGap,
	}
}

// CookiesFor returns a snapshot of the cookies the jar would attach to
// requests for u. Returns nil when no jar is configured.
func (d *Doer) CookiesFor(u *url.URL) []*http.Cookie {
	if d.client.Jar == nil || u == nil {
		return nil
	}
	return d.client.Jar.Cookies(u)
}

// SetMinGap updates the static floor for inter-request spacing.
func (d *Doer) SetMinGap(g time.Duration) {
	if g <= 0 {
		return
	}
	d.mu.Lock()
	d.minGap = g
	d.mu.Unlock()
}

// RateLimit returns a snapshot of the most recently observed
// rate-limit state.
func (d *Doer) RateLimit() RateLimitState {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.rl
}

// Get convenience for GET + JSON unmarshal into out.
func (d *Doer) Get(ctx context.Context, urlStr string, out any) error {
	return d.doWithRetry(ctx, http.MethodGet, urlStr, nil, false, out)
}

// PostJSON marshals body as JSON and POSTs it; unmarshals reply into out.
func (d *Doer) PostJSON(ctx context.Context, urlStr string, body, out any) error {
	return d.bodyMethod(ctx, http.MethodPost, urlStr, body, out)
}

// PutJSON marshals + PUTs JSON.
func (d *Doer) PutJSON(ctx context.Context, urlStr string, body, out any) error {
	return d.bodyMethod(ctx, http.MethodPut, urlStr, body, out)
}

// Delete convenience.
func (d *Doer) Delete(ctx context.Context, urlStr string, out any) error {
	return d.doWithRetry(ctx, http.MethodDelete, urlStr, nil, false, out)
}

func (d *Doer) bodyMethod(ctx context.Context, method, urlStr string, body, out any) error {
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("transport: marshal body: %w", err)
		}
	}
	return d.doWithRetry(ctx, method, urlStr, raw, true, out)
}

// JSON applies headers + rate gate, performs the request (with retry
// on 429/5xx), and on 2xx unmarshals the body into out. Provided for
// callers that need full control over the *http.Request — drains the
// body up-front so retries can replay it.
func (d *Doer) JSON(req *http.Request, out any) error {
	var raw []byte
	if req.Body != nil {
		var err error
		raw, err = io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return fmt.Errorf("transport: read request body: %w", err)
		}
	}
	hasJSONBody := req.Header.Get("Content-Type") == "application/json"
	return d.doWithRetry(req.Context(), req.Method, req.URL.String(), raw, hasJSONBody, out)
}

func (d *Doer) doWithRetry(ctx context.Context, method, urlStr string, body []byte, jsonBody bool, out any) error {
	attempts := d.maxRetries
	if attempts <= 0 {
		attempts = 1
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			wait := d.backoff(attempt)
			if he, ok := lastErr.(*HTTPError); ok && he != nil && he.Retry > wait {
				wait = he.Retry
			}
			if wait > maxBackoff {
				wait = maxBackoff
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}

		var rdr io.Reader
		if body != nil {
			rdr = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, urlStr, rdr)
		if err != nil {
			return fmt.Errorf("transport: build request: %w", err)
		}
		if jsonBody {
			req.Header.Set("Content-Type", "application/json")
		}
		d.applyHeaders(req)

		if err := d.gate(ctx); err != nil {
			return err
		}

		resp, err := d.client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("transport: do %s %s: %w", method, urlStr, err)
			// Network errors are retryable up to maxRetries.
			continue
		}
		// Always update rate-limit state from the response, even on errors.
		d.updateRateLimitFromHeaders(resp.Header)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			// 2xx: read the full body — search/property responses are
			// often >100KB and truncating silently corrupts JSON.
			payload, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr != nil {
				return fmt.Errorf("transport: read body: %w", readErr)
			}
			if out == nil || len(payload) == 0 {
				return nil
			}
			if err := json.Unmarshal(payload, out); err != nil {
				return fmt.Errorf("transport: decode %s: %w (body: %s)", urlStr, err, truncate(string(payload), 200))
			}
			return nil
		}

		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, MaxBody))
		// Drain the rest so the connection can return to the keep-alive
		// pool — important under PerimeterX, which scores fresh
		// connections more harshly.
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		he := &HTTPError{
			URL:       urlStr,
			Status:    resp.StatusCode,
			Body:      string(respBody),
			PXBlocked: resp.Header.Get("x-px-blocked") == "1",
			Retry:     parseRetryAfter(resp.Header.Get("Retry-After")),
		}
		lastErr = he
		if !shouldRetry(he) {
			return he
		}
	}
	return lastErr
}

func (d *Doer) backoff(attempt int) time.Duration {
	return time.Duration(float64(d.retryBase) * math.Pow(2, float64(attempt-1)))
}

// shouldRetry reports whether a transport-level retry is worth trying.
// 429 (with or without Retry-After) and 5xx are retryable; PerimeterX
// blocks and other 4xx bubble up immediately.
func shouldRetry(he *HTTPError) bool {
	if he == nil {
		return false
	}
	if he.PXBlocked {
		return false
	}
	switch {
	case he.Status == http.StatusTooManyRequests:
		return true
	case he.Status >= 500 && he.Status <= 599:
		return true
	}
	return false
}

func (d *Doer) applyHeaders(req *http.Request) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", d.userAgent)
	}
	if req.Header.Get("Accept") == "" {
		if req.Method == http.MethodGet {
			req.Header.Set("Accept", "application/json,text/plain,*/*")
		} else {
			req.Header.Set("Accept", "application/json")
		}
	}
	if req.Header.Get("Accept-Language") == "" {
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	}
	if req.Header.Get("Referer") == "" {
		req.Header.Set("Referer", "https://www.zillow.com/")
	}
	if req.Header.Get("Origin") == "" && req.Method != http.MethodGet {
		req.Header.Set("Origin", "https://www.zillow.com")
	}
	if req.Header.Get("Sec-Fetch-Site") == "" {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	if req.Header.Get("Sec-Fetch-Mode") == "" {
		req.Header.Set("Sec-Fetch-Mode", "cors")
	}
	// Zillow's JSON endpoints often check for an XHR-like marker and
	// otherwise respond with marketing HTML — set it for non-GET.
	if req.Method != http.MethodGet && req.Header.Get("X-Requested-With") == "" {
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
	}
}

// gate reserves the next outbound-request slot under a short critical
// section, then waits OUTSIDE the mutex. Concurrent goroutines queue
// without serialising the entire process behind one sleeping caller.
func (d *Doer) gate(ctx context.Context) error {
	d.mu.Lock()
	gap := d.adaptiveGapLocked()
	now := time.Now()
	if d.nextEarliest.Before(now) {
		d.nextEarliest = now
	}
	mySlot := d.nextEarliest
	d.nextEarliest = mySlot.Add(gap)
	d.mu.Unlock()

	wait := time.Until(mySlot)
	if wait <= 0 {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

// adaptiveGapLocked returns the desired gap before the NEXT request
// leaves the wire, derived from the current RateLimitState. Falls back
// to the static minGap. Caller must hold d.mu.
func (d *Doer) adaptiveGapLocked() time.Duration {
	rs := d.rl
	if rs.Remaining == 0 && !rs.Reset.IsZero() {
		if remaining := time.Until(rs.Reset); remaining > 0 {
			return remaining + 50*time.Millisecond
		}
	}
	if rs.Remaining > 0 && !rs.Reset.IsZero() {
		if remaining := time.Until(rs.Reset); remaining > 0 {
			spread := remaining / time.Duration(float64(rs.Remaining)*0.9)
			if spread > d.minGap {
				return spread
			}
		}
	}
	return d.minGap
}

// updateRateLimitFromHeaders reads any rate-limit-related headers and
// stores the latest snapshot. Recognises the IETF draft "RateLimit-*"
// form and the older "X-RateLimit-*" / "X-Rate-Limit-*" vendor
// variants. Honours Retry-After by pushing nextEarliest forward so
// the next gate() call respects the server's suggested wait.
func (d *Doer) updateRateLimitFromHeaders(h http.Header) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v := rlHeader(h, "Limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			d.rl.Limit = n
		}
	}
	if v := rlHeader(h, "Remaining"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			d.rl.Remaining = n
		}
	}
	if v := rlHeader(h, "Reset"); v != "" {
		if ts, err := strconv.ParseInt(v, 10, 64); err == nil {
			if ts > 1_000_000_000 {
				d.rl.Reset = time.Unix(ts, 0)
			} else {
				d.rl.Reset = time.Now().Add(time.Duration(ts) * time.Second)
			}
		}
	}
	if v := h.Get("Retry-After"); v != "" {
		d.rl.RetryAfter = parseRetryAfter(v)
		if d.rl.RetryAfter > 0 {
			earliest := time.Now().Add(d.rl.RetryAfter)
			if d.nextEarliest.Before(earliest) {
				d.nextEarliest = earliest
			}
		}
	} else {
		d.rl.RetryAfter = 0
	}
}

// rlHeader returns the value of a rate-limit header, checking the four
// common prefix variants we've seen in the wild.
func rlHeader(h http.Header, suffix string) string {
	for _, p := range []string{"RateLimit-", "X-RateLimit-", "X-Rate-Limit-", "X-Ratelimit-"} {
		if v := strings.TrimSpace(h.Get(p + suffix)); v != "" {
			return v
		}
	}
	return ""
}

// parseRetryAfter accepts both forms allowed by RFC 7231:
// "120" (delta seconds) and "Wed, 21 Oct 2026 07:28:00 GMT" (HTTP date).
// Returns 0 when unparseable or in the past.
func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if n, err := strconv.ParseInt(v, 10, 64); err == nil {
		// Heuristic: very large integers are unix timestamps (some
		// CDNs emit absolute epoch seconds in Retry-After).
		if n > 1_000_000_000 {
			if d := time.Until(time.Unix(n, 0)); d > 0 {
				return d
			}
			return 0
		}
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

// IsBotBlock returns true when err looks like a PerimeterX challenge.
// Primary signal is the x-px-blocked: 1 response header (set by Zillow's
// CloudFront edge); falls back to body sniffing for safety.
func IsBotBlock(err error) bool {
	var he *HTTPError
	if !errors.As(err, &he) {
		return false
	}
	if he.PXBlocked {
		return true
	}
	if he.Status != 403 && he.Status != 401 {
		return false
	}
	body := strings.ToLower(he.Body)
	return strings.Contains(body, "perimeterx") ||
		strings.Contains(body, "px-captcha") ||
		strings.Contains(body, "access denied")
}

// ParseURL is exported so the parent package can build cookie targets
// without importing net/url itself everywhere.
func ParseURL(s string) (*url.URL, error) { return url.Parse(s) }

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
