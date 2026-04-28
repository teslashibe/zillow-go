package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

func rateLimit(ctx context.Context, c *zillow.Client, _ EmptyInput) (any, error) {
	return c.RateLimit(), nil
}

var rateLimitTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, EmptyInput](
		"zillow_rate_limit",
		"Report the most recently observed rate-limit headers (Limit, Remaining, Reset, Retry-After)",
		"RateLimit",
		rateLimit,
	),
}
