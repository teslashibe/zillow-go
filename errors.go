package zillow

import "errors"

var (
	ErrClosed              = errors.New("zillow: client is closed")
	ErrNoCookies           = errors.New("zillow: no cookies provided")
	ErrCookieRead          = errors.New("zillow: failed to read cookie source")
	ErrCookieParse         = errors.New("zillow: failed to parse cookies")
	ErrInvalidParams       = errors.New("zillow: invalid parameters")
	ErrConfirmRequired     = errors.New("zillow: confirm=true required for write operations")
	ErrUnauthenticated     = errors.New("zillow: session is not authenticated (cookies expired or missing required entries)")
	ErrBlockedByBot        = errors.New("zillow: blocked by PerimeterX bot protection (HTTP 403/captcha); rotate cookies or slow request rate")
	ErrEndpointDrift       = errors.New("zillow: endpoint returned an unexpected shape; URL may have moved (override via WithEndpoints)")
	ErrUnknownEndpoint     = errors.New("zillow: unknown endpoint key")
	ErrNotFound            = errors.New("zillow: not found")
	ErrServerError         = errors.New("zillow: server error")
	ErrRateLimited         = errors.New("zillow: rate-limited (HTTP 429)")
	ErrEndpointNotVerified = errors.New("zillow: this endpoint is best-known but unverified; capture it from a real session and pin via WithEndpoints if it fails")
)
