package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

type GetPropertyInput struct {
	ZPID string `json:"zpid" jsonschema:"description=Zillow property ID,required"`
}

func getProperty(ctx context.Context, c *zillow.Client, in GetPropertyInput) (any, error) {
	return c.GetProperty(ctx, in.ZPID)
}

func getZestimate(ctx context.Context, c *zillow.Client, in GetPropertyInput) (any, error) {
	return c.GetZestimate(ctx, in.ZPID)
}

var propertyTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, GetPropertyInput](
		"zillow_get_property",
		"Fetch deep property details (price, Zestimate, beds/baths/sqft, lot size, year built, photos, description) for a ZPID",
		"GetProperty",
		getProperty,
	),
	mcptool.Define[*zillow.Client, GetPropertyInput](
		"zillow_get_zestimate",
		"Fetch just the Zestimate (sale value) and rent-Zestimate for a ZPID",
		"GetZestimate",
		getZestimate,
	),
}
