package zillow

import (
	"bufio"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// parseCookies converts either a Netscape cookies.txt or an inline
// "Cookie: …" header value into []*http.Cookie. The parser is chosen
// strictly by source — files are always Netscape, headers/env are
// always inline — so a stray tab in a header value can't trick us.
func parseCookies(src cookieSource, raw string) ([]*http.Cookie, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	switch src {
	case cookieSourceFile:
		return parseNetscapeCookies(raw)
	case cookieSourceHeader, cookieSourceEnv:
		return parseCookieHeader(raw), nil
	default:
		// Best-effort heuristic for callers using parseCookies directly.
		if strings.HasPrefix(raw, "# Netscape") {
			return parseNetscapeCookies(raw)
		}
		return parseCookieHeader(raw), nil
	}
}

// parseCookieHeader parses "name=value; name2=value2; …". Cookies with
// the __Host- prefix are returned as host-only (no Domain, Secure,
// Path=/), per RFC 6265bis. Cookies that the browser would send only to
// www.zillow.com (session cookies that look host-bound) are tagged with
// hostOnly so the caller can install them under the right URL. All
// other cookies are scoped to .zillow.com (subdomain-wide).
func parseCookieHeader(h string) []*http.Cookie {
	var out []*http.Cookie
	for _, part := range strings.Split(h, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		eq := strings.IndexByte(part, '=')
		if eq < 0 {
			continue
		}
		name := strings.TrimSpace(part[:eq])
		val := strings.TrimSpace(part[eq+1:])
		if name == "" {
			continue
		}
		out = append(out, buildCookie(name, val))
	}
	return out
}

// buildCookie constructs an http.Cookie with sensible defaults for the
// Zillow domain rules.
func buildCookie(name, value string) *http.Cookie {
	c := &http.Cookie{
		Name:  name,
		Value: value,
		Path:  "/",
	}
	switch {
	case strings.HasPrefix(name, "__Host-"):
		// __Host- cookies MUST be Secure, Path=/, and have no Domain.
		c.Secure = true
		// no Domain — host-only by definition
	case isWWWOnlyCookie(name):
		// Server-bound session cookies that the browser only sends to
		// www.zillow.com. Leave Domain unset so the jar treats them as
		// host-only when we install via the www.zillow.com URL.
		c.Secure = true
	default:
		c.Domain = ".zillow.com"
	}
	return c
}

// isWWWOnlyCookie returns true for cookies the browser scopes to
// www.zillow.com only (no leading dot in the Set-Cookie). These need
// to be installed under https://www.zillow.com without a Domain attr.
func isWWWOnlyCookie(name string) bool {
	switch name {
	case "ZILLOW_SID", "ZILLOW_SSID", "JSESSIONID", "loginmemento",
		"userid", "AWSALB", "AWSALBCORS", "zgcus_aeut", "zgcus_lbut",
		"zgcus_ludi":
		return true
	}
	return false
}

// parseNetscapeCookies parses the Netscape cookies.txt format that
// browsers (and curl) export. Lines look like:
//
//	.zillow.com	TRUE	/	TRUE	1777415556	ZILLOW_SID	abc…
//
// 7 tab-separated fields: domain, includeSubdomains, path, secure,
// expires (unix), name, value.
func parseNetscapeCookies(raw string) ([]*http.Cookie, error) {
	var out []*http.Cookie
	sc := bufio.NewScanner(strings.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 7 {
			return nil, fmt.Errorf("%w: line %d: expected >=7 tab-separated fields, got %d", ErrCookieParse, lineNo, len(fields))
		}
		domain := strings.TrimSpace(fields[0])
		path := strings.TrimSpace(fields[2])
		secure := strings.EqualFold(strings.TrimSpace(fields[3]), "TRUE")
		var expires time.Time
		if v := strings.TrimSpace(fields[4]); v != "" && v != "0" {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				expires = time.Unix(n, 0)
			}
		}
		name := strings.TrimSpace(fields[5])
		value := strings.TrimSpace(fields[6])
		if name == "" {
			continue
		}
		c := buildCookie(name, value)
		if path != "" {
			c.Path = path
		}
		if !expires.IsZero() {
			c.Expires = expires
		}
		// Honour the explicit Netscape domain unless this is a
		// __Host- cookie (which must be host-only) or a known
		// www-only session cookie.
		if !strings.HasPrefix(name, "__Host-") && !isWWWOnlyCookie(name) {
			if strings.HasPrefix(domain, ".") || strings.Contains(domain, "zillow") {
				c.Domain = domain
			}
		}
		if secure {
			c.Secure = true
		}
		out = append(out, c)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCookieParse, err)
	}
	return out, nil
}
