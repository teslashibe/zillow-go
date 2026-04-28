package zillow

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestNew_NoCookies(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "")
	_, err := New(Config{})
	if !errors.Is(err, ErrNoCookies) {
		t.Fatalf("expected ErrNoCookies, got %v", err)
	}
}

func TestNew_FromEnv(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "ZILLOW_SID=abc; ZILLOW_SSID=def")
	c, err := New(Config{})
	if err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
	defer c.Close()
	hasSID, hasSSID, count := c.cookieSnapshot()
	if !hasSID || !hasSSID {
		t.Errorf("expected both session cookies; sid=%v ssid=%v count=%d", hasSID, hasSSID, count)
	}
}

func TestNew_FromFile(t *testing.T) {
	dir := t.TempDir()
	f := dir + "/cookies.txt"
	if err := os.WriteFile(f, []byte("# Netscape HTTP Cookie File\n.zillow.com\tTRUE\t/\tTRUE\t0\tZILLOW_SID\tabc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := New(Config{CookieFile: f})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer c.Close()
	hasSID, _, _ := c.cookieSnapshot()
	if !hasSID {
		t.Error("ZILLOW_SID should be loaded from file")
	}
}

func TestEndpointSubstitution(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "ZILLOW_SID=abc")
	c, _ := New(Config{})
	defer c.Close()
	got, err := c.endpoint(EndpointInboxThread, "id", "12345")
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://www.zillow.com/messaging/v2/conversations/12345/messages"; got != want {
		t.Errorf("endpoint: got %q, want %q", got, want)
	}
}

func TestEndpointOverride(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "ZILLOW_SID=abc")
	c, _ := New(Config{Endpoints: map[EndpointKey]string{
		EndpointInboxList: "https://example.com/inbox",
	}})
	defer c.Close()
	got, _ := c.endpoint(EndpointInboxList)
	if got != "https://example.com/inbox" {
		t.Errorf("override failed: %q", got)
	}
}

func TestRequireConfirm(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "ZILLOW_SID=abc")
	c, _ := New(Config{}, WithRequireConfirm(true))
	defer c.Close()
	if err := c.requireConfirm(false); !errors.Is(err, ErrConfirmRequired) {
		t.Errorf("require=true, confirm=false: want ErrConfirmRequired, got %v", err)
	}
	if err := c.requireConfirm(true); err != nil {
		t.Errorf("require=true, confirm=true: want nil, got %v", err)
	}

	c2, _ := New(Config{}, WithRequireConfirm(false))
	defer c2.Close()
	if err := c2.requireConfirm(false); err != nil {
		t.Errorf("require=false: confirm=false should be ok, got %v", err)
	}
}

func TestStatus_Closed(t *testing.T) {
	t.Setenv(DefaultEnvCookie, "ZILLOW_SID=abc")
	c, _ := New(Config{})
	c.Close()
	if _, err := c.Status(context.Background()); !errors.Is(err, ErrClosed) {
		t.Errorf("expected ErrClosed, got %v", err)
	}
}
