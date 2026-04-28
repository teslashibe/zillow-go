package mcp_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
	zmcp "github.com/teslashibe/zillow-go/mcp"
)

func TestEveryClientMethodIsWrappedOrExcluded(t *testing.T) {
	rep := mcptool.Coverage(
		reflect.TypeOf(&zillow.Client{}),
		zmcp.Provider{}.Tools(),
		zmcp.Excluded,
	)
	if len(rep.Missing) > 0 {
		t.Fatalf("methods missing MCP exposure (add a tool or list in excluded.go): %v", rep.Missing)
	}
	if len(rep.UnknownExclusions) > 0 {
		t.Fatalf("excluded.go references methods that don't exist on *Client (rename?): %v", rep.UnknownExclusions)
	}
	if len(rep.Wrapped)+len(rep.Excluded) == 0 {
		t.Fatal("no wrapped or excluded methods detected — coverage helper is mis-configured")
	}
}

func TestToolsValidate(t *testing.T) {
	if err := mcptool.ValidateTools(zmcp.Provider{}.Tools()); err != nil {
		t.Fatal(err)
	}
}

func TestPlatformName(t *testing.T) {
	if got := (zmcp.Provider{}).Platform(); got != "zillow" {
		t.Errorf("Platform() = %q, want zillow", got)
	}
}

func TestToolsHaveZillowPrefix(t *testing.T) {
	const prefix = "zillow_"
	for _, tool := range (zmcp.Provider{}).Tools() {
		if !strings.HasPrefix(tool.Name, prefix) {
			t.Errorf("tool %q lacks %s prefix", tool.Name, prefix)
		}
	}
}
