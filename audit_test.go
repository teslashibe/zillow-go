package zillow

import (
	"strings"
	"testing"
)

// H1: __Host- prefixed cookies must be host-only and Secure.
func TestParseCookies_HostPrefix(t *testing.T) {
	got := parseCookieHeader("__Host-ciam.ZESSIONID=abc; ZILLOW_SID=def; _gid=ghi")
	by := map[string]*struct {
		Domain string
		Secure bool
	}{}
	for _, c := range got {
		by[c.Name] = &struct {
			Domain string
			Secure bool
		}{c.Domain, c.Secure}
	}
	host := by["__Host-ciam.ZESSIONID"]
	if host == nil {
		t.Fatal("__Host- cookie was dropped")
	}
	if host.Domain != "" {
		t.Errorf("__Host- cookie must have no Domain, got %q", host.Domain)
	}
	if !host.Secure {
		t.Error("__Host- cookie must be Secure")
	}
	sid := by["ZILLOW_SID"]
	if sid == nil {
		t.Fatal("ZILLOW_SID was dropped")
	}
	if sid.Domain != "" {
		t.Errorf("ZILLOW_SID is www-only and must have no Domain, got %q", sid.Domain)
	}
	if !sid.Secure {
		t.Error("ZILLOW_SID should be Secure")
	}
	gid := by["_gid"]
	if gid == nil || gid.Domain != ".zillow.com" {
		t.Errorf("_gid should be subdomain-wide, got %+v", gid)
	}
}

// M3: endpoint substitution must escape user-supplied IDs.
func TestEndpoint_EscapesPathTraversal(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "ZILLOW_SID=x")
	c, _ := New(Config{})
	defer c.Close()
	got, err := c.endpoint(EndpointInboxThread, "id", "1/../admin")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "../") {
		t.Errorf("endpoint substitution did not escape traversal: %q", got)
	}
	if !strings.Contains(got, "%2F..%2F") {
		t.Errorf("expected escaped slashes, got %q", got)
	}
}

// M5: WithEndpoints with an unknown key records it for callers.
func TestWithEndpoints_RecordsUnknownKeys(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "ZILLOW_SID=x")
	c, _ := New(Config{}, WithEndpoints(map[EndpointKey]string{
		EndpointInboxList: "https://example.com/x",
		"savedhomes":      "https://example.com/typo", // wrong case
	}))
	defer c.Close()
	keys := c.UnknownEndpointKeys()
	if len(keys) != 1 || keys[0] != "savedhomes" {
		t.Errorf("expected [savedhomes], got %v", keys)
	}
	// Known key should still apply.
	got, _ := c.endpoint(EndpointInboxList)
	if got != "https://example.com/x" {
		t.Errorf("known key not applied: %q", got)
	}
}

// M4: buildFilterState is reachable directly and stable.
func TestBuildFilterState_ForRent(t *testing.T) {
	fs := buildFilterState(SearchFilter{ListingStatus: StatusForRent}, "")
	if _, ok := fs["isForRent"]; !ok {
		t.Error("expected isForRent flag for ForRent status")
	}
}
