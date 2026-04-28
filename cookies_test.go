package zillow

import "testing"

func TestParseCookieHeader(t *testing.T) {
	in := "ZILLOW_SID=abc; ZILLOW_SSID=def ;loginmemento=ghi;  =bad ;  ;"
	got := parseCookieHeader(in)
	want := map[string]string{"ZILLOW_SID": "abc", "ZILLOW_SSID": "def", "loginmemento": "ghi"}
	if len(got) != len(want) {
		t.Fatalf("len=%d, want %d (%+v)", len(got), len(want), got)
	}
	for _, c := range got {
		if want[c.Name] != c.Value {
			t.Errorf("cookie %s=%q, want %q", c.Name, c.Value, want[c.Name])
		}
		if c.Domain != ".zillow.com" {
			t.Errorf("cookie %s domain=%q, want .zillow.com", c.Name, c.Domain)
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
	if got[1].Secure {
		t.Errorf("got[1] should not be secure: %+v", got[1])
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
