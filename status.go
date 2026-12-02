package zillow

import (
	"context"
	"errors"

	"github.com/teslashibe/zillow-go/internal/transport"
)

// Status fetches a "whoami"-style payload to verify the cookie session
// is alive. Even when the call fails, returns a partial StatusReport
// describing what the client has on hand.
func (c *Client) Status(ctx context.Context) (StatusReport, error) {
	if err := c.checkClosed(); err != nil {
		return StatusReport{}, err
	}
	rep := StatusReport{
		UserAgent: defaultUserAgent,
		DryRun:    c.dryRun,
	}
	rep.HasZSID, rep.HasZSSID, rep.CookieCount = c.cookieSnapshot()

	url, err := c.endpoint(EndpointWhoAmI)
	if err != nil {
		return rep, err
	}
	var raw struct {
		User struct {
			ZUID       string `json:"zuid"`
			Email      string `json:"emailAddress"`
			Name       string `json:"displayName"`
			IsLoggedIn bool   `json:"isLoggedIn"`
		} `json:"user"`
		// Some Zillow whoami variants return a flat shape; tolerate it.
		ZUID       string `json:"zuid"`
		Email      string `json:"emailAddress"`
		Name       string `json:"displayName"`
		IsLoggedIn bool   `json:"isLoggedIn"`
	}
	if err := c.doer.Get(ctx, url, &raw); err != nil {
		// Hard transport-layer failures (network, 5xx, 401/403) are
		// returned as errors *with* the partial diagnostic report so
		// agents can still tell which cookies are loaded. We don't
		// promote "I got a 200 with no ZUID" to an error — that's the
		// not-authenticated signal and Authenticated=false carries it.
		return rep, classifyHTTPError(err)
	}
	zuid := raw.User.ZUID
	if zuid == "" {
		zuid = raw.ZUID
	}
	email := raw.User.Email
	if email == "" {
		email = raw.Email
	}
	name := raw.User.Name
	if name == "" {
		name = raw.Name
	}
	rep.ZUID = zuid
	rep.UserEmail = email
	rep.UserName = name
	rep.Authenticated = zuid != "" || raw.User.IsLoggedIn || raw.IsLoggedIn
	return rep, nil
}

// cookieSnapshot reports whether the critical session cookies are
// present (without exposing values).
func (c *Client) cookieSnapshot() (hasSID, hasSSID bool, count int) {
	if c.doer == nil {
		return
	}
	u, _ := transport.ParseURL("https://www.zillow.com/")
	for _, ck := range c.doer.CookiesFor(u) {
		count++
		switch ck.Name {
		case "ZILLOW_SID":
			hasSID = true
		case "ZILLOW_SSID":
			hasSSID = true
		}
	}
	return
}

// classifyHTTPError converts a transport.HTTPError into a richer
// sentinel where it can — keeping the original error chain intact.
func classifyHTTPError(err error) error {
	if err == nil {
		return nil
	}
	if transport.IsBotBlock(err) {
		return errors.Join(ErrBlockedByBot, err)
	}
	var he *transport.HTTPError
	if errors.As(err, &he) {
		switch he.Status {
		case 401, 403:
			return errors.Join(ErrUnauthenticated, err)
		case 404:
			return errors.Join(ErrNotFound, err)
		case 429:
			return errors.Join(ErrRateLimited, err)
		default:
			if he.Status >= 500 {
				return errors.Join(ErrServerError, err)
			}
		}
	}
	return err
}
