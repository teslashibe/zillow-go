package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

type StatusInput struct{}

func status(ctx context.Context, c *zillow.Client, _ StatusInput) (any, error) {
	return c.Status(ctx)
}

var statusTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, StatusInput](
		"zillow_status",
		"Verify the Zillow cookie session is alive; returns ZUID, displayName, and which critical cookies are present",
		"Status",
		status,
	),
}
