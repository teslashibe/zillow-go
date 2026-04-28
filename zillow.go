// Package zillow provides a Go client + MCP tool surface for Zillow
// (consumer search + Rental Manager) using cookie-based session auth.
//
// All write-style methods (saving homes, sending messages, application
// decisions) honour two cross-cutting safety knobs:
//
//   - [WithRequireConfirm] (default true) requires an explicit Confirm
//     flag from the caller.
//   - [WithDryRun] (default false) makes write tools log the would-be
//     request and return success without hitting the network.
//
// Authentication is cookie-based; see [Config] and the README for the
// supported sources (file, header string, env var).
package zillow

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/teslashibe/zillow-go/internal/transport"
)

// DefaultEnvCookie is the env var [Config.CookieEnv] reads from when set
// to the empty string.
const DefaultEnvCookie = "ZILLOW_COOKIE"

// EndpointKey enumerates every overridable URL the client uses, so a
// caller can patch a single endpoint when Zillow rotates a path without
// rebuilding the client.
type EndpointKey string

const (
	EndpointSearch                EndpointKey = "search"
	EndpointPropertyGraphQL       EndpointKey = "propertyGraphQL"
	EndpointSavedHomes            EndpointKey = "savedHomes"
	EndpointSavedHomeAdd          EndpointKey = "savedHomeAdd"
	EndpointSavedHomeRemove       EndpointKey = "savedHomeRemove"
	EndpointSavedSearches         EndpointKey = "savedSearches"
	EndpointSavedSearchCreate     EndpointKey = "savedSearchCreate"
	EndpointSavedSearchDelete     EndpointKey = "savedSearchDelete"
	EndpointInboxList             EndpointKey = "inboxList"
	EndpointInboxThread           EndpointKey = "inboxThread"
	EndpointInboxSend             EndpointKey = "inboxSend"
	EndpointInboxMarkRead         EndpointKey = "inboxMarkRead"
	EndpointContactAgent          EndpointKey = "contactAgent"
	EndpointRentalListings        EndpointKey = "rentalListings"
	EndpointRentalApplications    EndpointKey = "rentalApplications"
	EndpointRentalAppDecision     EndpointKey = "rentalAppDecision"
	EndpointRentalInboxList       EndpointKey = "rentalInboxList"
	EndpointRentalInboxThread     EndpointKey = "rentalInboxThread"
	EndpointRentalInboxSend       EndpointKey = "rentalInboxSend"
	EndpointWhoAmI                EndpointKey = "whoAmI"
)

// defaultEndpoints maps each EndpointKey to the path observed in the
// public web app. These can be overridden via [WithEndpoints]. The
// "private session" entries are best-known shapes inferred from
// network-tab traces; pin them against your own session if you see
// ErrEndpointDrift.
var defaultEndpoints = map[EndpointKey]string{
	EndpointSearch:            "https://www.zillow.com/async-create-search-page-state",
	EndpointPropertyGraphQL:   "https://www.zillow.com/graphql/",
	EndpointWhoAmI:            "https://www.zillow.com/user/api/whoami",
	EndpointSavedHomes:        "https://www.zillow.com/myzillow/v3/getSavedHomes",
	EndpointSavedHomeAdd:      "https://www.zillow.com/myzillow/v3/addFavorite",
	EndpointSavedHomeRemove:   "https://www.zillow.com/myzillow/v3/removeFavorite",
	EndpointSavedSearches:     "https://www.zillow.com/myzillow/v3/getSavedSearches",
	EndpointSavedSearchCreate: "https://www.zillow.com/myzillow/v3/createSavedSearch",
	EndpointSavedSearchDelete: "https://www.zillow.com/myzillow/v3/deleteSavedSearch",
	EndpointInboxList:         "https://www.zillow.com/messaging/v2/conversations",
	EndpointInboxThread:       "https://www.zillow.com/messaging/v2/conversations/{id}/messages",
	EndpointInboxSend:         "https://www.zillow.com/messaging/v2/conversations/{id}/messages",
	EndpointInboxMarkRead:     "https://www.zillow.com/messaging/v2/conversations/{id}/read",
	EndpointContactAgent:      "https://www.zillow.com/profile-form/api/v1/lead",
	EndpointRentalListings:    "https://www.zillow.com/rental-manager/api/properties",
	EndpointRentalApplications: "https://www.zillow.com/rental-manager/api/applications",
	EndpointRentalAppDecision: "https://www.zillow.com/rental-manager/api/applications/{id}/decision",
	EndpointRentalInboxList:   "https://www.zillow.com/rental-manager/api/messages/threads",
	EndpointRentalInboxThread: "https://www.zillow.com/rental-manager/api/messages/threads/{id}",
	EndpointRentalInboxSend:   "https://www.zillow.com/rental-manager/api/messages/threads/{id}/send",
}

// Config configures a Client. Exactly one of CookieFile, CookieHeader,
// or CookieEnv must produce a non-empty cookie source. A blank Config
// falls back to ZILLOW_COOKIE.
type Config struct {
	// CookieFile is the path to a Netscape-format cookies.txt file
	// (browsers and curl can export this).
	CookieFile string
	// CookieHeader is a literal Cookie: header value
	// ("name=value; name2=value2; …"). Useful when you have a "Copy as
	// cURL" trace.
	CookieHeader string
	// CookieEnv overrides the env var name read for a cookie header.
	// Empty defaults to DefaultEnvCookie ("ZILLOW_COOKIE").
	CookieEnv string
	// UserAgent overrides the default browser-like UA.
	UserAgent string
	// HTTPTimeout caps a single request. Default 30s.
	HTTPTimeout time.Duration
	// Endpoints overrides any of [EndpointKey] entries.
	Endpoints map[EndpointKey]string
}

// Client talks to Zillow on behalf of a single authenticated session.
// Methods are safe for concurrent use.
type Client struct {
	doer         *transport.Doer
	confirmWrite bool
	dryRun       bool
	endpoints    map[EndpointKey]string

	mu     sync.RWMutex
	closed bool
}

// New constructs a Client.
func New(cfg Config, opts ...Option) (*Client, error) {
	jar, err := buildCookieJar(cfg)
	if err != nil {
		return nil, err
	}
	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ua := cfg.UserAgent
	if ua == "" {
		ua = defaultUserAgent
	}
	doer := transport.New(transport.Options{
		Jar:       jar,
		UserAgent: ua,
		Timeout:   timeout,
		MinGap:    750 * time.Millisecond,
	})
	c := &Client{
		doer:         doer,
		confirmWrite: true,
		endpoints:    cloneEndpoints(),
	}
	for k, v := range cfg.Endpoints {
		if v != "" {
			c.endpoints[k] = v
		}
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// Option configures a Client.
type Option func(*Client)

// WithRequireConfirm controls whether write methods require an explicit
// confirm flag from the caller. Default: true.
func WithRequireConfirm(require bool) Option {
	return func(c *Client) { c.confirmWrite = require }
}

// WithDryRun makes write methods log + return without hitting the
// network. Useful for agent development. Default: false.
func WithDryRun(dry bool) Option {
	return func(c *Client) { c.dryRun = dry }
}

// WithRequestRate sets the minimum gap between outbound requests
// (token-bucket style). Lower values are more aggressive; default 750ms.
func WithRequestRate(minGap time.Duration) Option {
	return func(c *Client) {
		if minGap > 0 {
			c.doer.SetMinGap(minGap)
		}
	}
}

// WithEndpoints replaces individual endpoint URLs. Keys not present in
// the map keep the default.
func WithEndpoints(m map[EndpointKey]string) Option {
	return func(c *Client) {
		for k, v := range m {
			if v != "" {
				c.endpoints[k] = v
			}
		}
	}
}

// Close releases resources. Currently a no-op beyond marking closed.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	return nil
}

// endpoint returns the URL for k, with {id} placeholders replaced from
// repl. Returns ErrUnknownEndpoint when k is unrecognised.
func (c *Client) endpoint(k EndpointKey, repl ...string) (string, error) {
	u, ok := c.endpoints[k]
	if !ok || u == "" {
		return "", fmt.Errorf("%w: %s", ErrUnknownEndpoint, k)
	}
	if len(repl)%2 != 0 {
		return "", fmt.Errorf("zillow: endpoint substitution requires key/value pairs")
	}
	for i := 0; i < len(repl); i += 2 {
		u = strings.ReplaceAll(u, "{"+repl[i]+"}", repl[i+1])
	}
	return u, nil
}

func (c *Client) requireConfirm(confirm bool) error {
	if !c.confirmWrite || confirm {
		return nil
	}
	return ErrConfirmRequired
}

func (c *Client) checkClosed() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return ErrClosed
	}
	return nil
}

func cloneEndpoints() map[EndpointKey]string {
	out := make(map[EndpointKey]string, len(defaultEndpoints))
	for k, v := range defaultEndpoints {
		out[k] = v
	}
	return out
}

// buildCookieJar resolves Config into a populated cookie jar.
func buildCookieJar(cfg Config) (http.CookieJar, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("zillow: cookie jar: %w", err)
	}
	source, raw, err := resolveCookieSource(cfg)
	if err != nil {
		return nil, err
	}
	cookies, err := parseCookies(source, raw)
	if err != nil {
		return nil, err
	}
	if len(cookies) == 0 {
		return nil, ErrNoCookies
	}
	for _, host := range []string{"https://www.zillow.com", "https://zillow.com"} {
		u, _ := transport.ParseURL(host)
		jar.SetCookies(u, cookies)
	}
	return jar, nil
}

type cookieSource int

const (
	cookieSourceNone cookieSource = iota
	cookieSourceFile
	cookieSourceHeader
	cookieSourceEnv
)

func resolveCookieSource(cfg Config) (cookieSource, string, error) {
	if cfg.CookieFile != "" {
		b, err := os.ReadFile(cfg.CookieFile)
		if err != nil {
			return cookieSourceFile, "", fmt.Errorf("%w: read %s: %v", ErrCookieRead, cfg.CookieFile, err)
		}
		return cookieSourceFile, string(b), nil
	}
	if cfg.CookieHeader != "" {
		return cookieSourceHeader, cfg.CookieHeader, nil
	}
	envName := cfg.CookieEnv
	if envName == "" {
		envName = DefaultEnvCookie
	}
	if v := os.Getenv(envName); v != "" {
		return cookieSourceEnv, v, nil
	}
	return cookieSourceNone, "", fmt.Errorf("%w: no CookieFile/CookieHeader, and env %s is empty", ErrNoCookies, envName)
}

const defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) " +
	"AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36"

// keep errors.Is in import set without an underscore import.
var _ = errors.Is
