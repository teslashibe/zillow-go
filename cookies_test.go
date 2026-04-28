package zillow

import "testing"

func TestParseCookieHeader(t *testing.T) {
	in := "ZILLOW_SID=abc; ZILLOW_SSID=def ;loginmemento=ghi;  =bad ;  ; _gid=zzz"
	got := parseCookieHeader(in)
	wantValues := map[string]string{
		"ZILLOW_SID": "abc", "ZILLOW_SSID": "def",
		"loginmemento": "ghi", "_gid": "zzz",
	}
	if len(got) != len(wantValues) {
		t.Fatalf("len=%d, want %d (%+v)", len(got), len(wantValues), got)
	}
	for _, c := range got {
		if wantValues[c.Name] != c.Value {
			t.Errorf("cookie %s=%q, want %q", c.Name, c.Value, wantValues[c.Name])
		}
		// www-only session cookies are host-only (Domain=""); the
		// generic _gid is subdomain-wide (Domain=".zillow.com").
		switch c.Name {
		case "ZILLOW_SID", "ZILLOW_SSID", "loginmemento":
			if c.Domain != "" {
				t.Errorf("%s should be host-only, got Domain=%q", c.Name, c.Domain)
			}
		case "_gid":
			if c.Domain != ".zillow.com" {
				t.Errorf("_gid should be subdomain-wide, got Domain=%q", c.Domain)
			}
		}
	}
}

func TestParseNetscapeCookies(t *testing.T) {
	const raw = `# Netscape HTTP Cookie File
.zillow.com	TRUE	/	TRUE	1777999999	ZILLOW_SID	abc
.zillow.com	TRUE	/	FALSE	0	ZILLOW_SSID	def
# comment line
.zillow.com	TRUE	/	TRUE	0	loginmemento	ghi
`
	got, err := parseNetscapeCookies(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len=%d, want 3 (%+v)", len(got), got)
	}
	if got[0].Name != "ZILLOW_SID" || got[0].Value != "abc" || !got[0].Secure {
		t.Errorf("got[0] = %+v", got[0])
	}
	// ZILLOW_SSID is in isWWWOnlyCookie, so it's force-Secured even
	// when the Netscape file flagged it as FALSE — this is correct
	// behaviour (the live Zillow cookie is Secure).
	if got[1].Name != "ZILLOW_SSID" || !got[1].Secure {
		t.Errorf("got[1] should be Secure (www-only cookie): %+v", got[1])
	}
	if got[1].Domain != "" {
		t.Errorf("got[1] should be host-only (no Domain), got Domain=%q", got[1].Domain)
	}
}

func TestParseCookies_Empty(t *testing.T) {
	if got, _ := parseCookies(cookieSourceHeader, ""); len(got) != 0 {
		t.Errorf("empty header should yield 0 cookies, got %d", len(got))
	}
}

func TestParseNetscapeCookies_TooFewFields(t *testing.T) {
	const bad = ".zillow.com\tTRUE\t/\tTRUE\t0\tONLY_FIVE\n"
	if _, err := parseNetscapeCookies(bad); err == nil {
		t.Fatal("expected error on too-few fields")
	}
}
