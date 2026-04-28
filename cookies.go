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
// "Cookie: …" header value into []*http.Cookie. Heuristic: if the input
// contains a tab or starts with "# Netscape", treat it as Netscape;
// else parse as a header.
func parseCookies(src cookieSource, raw string) ([]*http.Cookie, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	switch {
	case src == cookieSourceFile,
		strings.HasPrefix(raw, "# Netscape"),
		strings.Contains(firstNonBlankLine(raw), "\t"):
		return parseNetscapeCookies(raw)
	default:
		return parseCookieHeader(raw), nil
	}
}

func firstNonBlankLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t != "" && !strings.HasPrefix(t, "#") {
			return line
		}
	}
	return ""
}

// parseCookieHeader parses "name=value; name2=value2; …" into cookies
// scoped to .zillow.com. Lenient on whitespace.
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
		out = append(out, &http.Cookie{
			Name:   name,
			Value:  val,
			Path:   "/",
			Domain: ".zillow.com",
		})
	}
	return out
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
		out = append(out, &http.Cookie{
			Name:    name,
			Value:   value,
			Path:    path,
			Domain:  domain,
			Secure:  secure,
			Expires: expires,
		})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCookieParse, err)
	}
	return out, nil
}
