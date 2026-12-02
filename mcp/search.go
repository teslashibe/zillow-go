package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

type SearchInput struct {
	Query         string   `json:"query,omitempty" jsonschema:"description=free-form location (city\\, ZIP\\, neighborhood) — required unless map_bounds is set"`
	North         float64  `json:"north,omitempty" jsonschema:"description=north latitude of the map bounding box"`
	South         float64  `json:"south,omitempty" jsonschema:"description=south latitude of the map bounding box"`
	East          float64  `json:"east,omitempty" jsonschema:"description=east longitude of the map bounding box"`
	West          float64  `json:"west,omitempty" jsonschema:"description=west longitude of the map bounding box"`
	ListingStatus string   `json:"listing_status,omitempty" jsonschema:"description=listing kind to search,enum=for_sale,enum=for_rent,enum=sold"`
	MinPrice      int      `json:"min_price,omitempty" jsonschema:"minimum=0"`
	MaxPrice      int      `json:"max_price,omitempty" jsonschema:"minimum=0"`
	MinBedrooms   int      `json:"min_bedrooms,omitempty" jsonschema:"minimum=0"`
	MaxBedrooms   int      `json:"max_bedrooms,omitempty" jsonschema:"minimum=0"`
	MinBathrooms  float64  `json:"min_bathrooms,omitempty" jsonschema:"minimum=0"`
	MaxBathrooms  float64  `json:"max_bathrooms,omitempty" jsonschema:"minimum=0"`
	MinSqft       int      `json:"min_sqft,omitempty" jsonschema:"minimum=0"`
	MaxSqft       int      `json:"max_sqft,omitempty" jsonschema:"minimum=0"`
	MinYearBuilt  int      `json:"min_year_built,omitempty" jsonschema:"minimum=1800"`
	MaxYearBuilt  int      `json:"max_year_built,omitempty" jsonschema:"minimum=1800"`
	HomeTypes     []string `json:"home_types,omitempty" jsonschema:"description=optional list of home types,enum=house,enum=condo,enum=townhouse,enum=multifamily,enum=apartment,enum=manufactured,enum=lot"`
	OpenHouseOnly bool     `json:"open_house_only,omitempty"`
	NewConstruct  bool     `json:"new_construction,omitempty"`
	PriceReduced  bool     `json:"price_reduced,omitempty"`
	Page          int      `json:"page,omitempty" jsonschema:"minimum=1,default=1"`
	SortBy        string   `json:"sort_by,omitempty" jsonschema:"description=Zillow sort key,enum=globalrelevanceex,enum=days,enum=price,enum=price_high,enum=beds,enum=baths,enum=size_sqft"`
}

func search(ctx context.Context, c *zillow.Client, in SearchInput) (any, error) {
	homeTypes := make([]zillow.HomeType, 0, len(in.HomeTypes))
	for _, t := range in.HomeTypes {
		homeTypes = append(homeTypes, zillow.HomeType(t))
	}
	p := zillow.SearchParams{
		Query: in.Query,
		MapBounds: zillow.MapBounds{
			North: in.North, South: in.South, East: in.East, West: in.West,
		},
		Filter: zillow.SearchFilter{
			ListingStatus: zillow.ListingStatus(in.ListingStatus),
			MinPrice:      in.MinPrice, MaxPrice: in.MaxPrice,
			MinBedrooms: in.MinBedrooms, MaxBedrooms: in.MaxBedrooms,
			MinBathrooms: in.MinBathrooms, MaxBathrooms: in.MaxBathrooms,
			MinSqft: in.MinSqft, MaxSqft: in.MaxSqft,
			MinYearBuilt: in.MinYearBuilt, MaxYearBuilt: in.MaxYearBuilt,
			HomeTypes:     homeTypes,
			OpenHouseOnly: in.OpenHouseOnly, NewConstruct: in.NewConstruct,
			PriceReduced: in.PriceReduced,
		},
		Page: in.Page, SortBy: in.SortBy,
	}
	return c.Search(ctx, p)
}

var searchTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, SearchInput](
		"zillow_search",
		"Search Zillow listings by query or map bounds with full filters (price, beds, baths, sqft, year, type, status)",
		"Search",
		search,
	),
}
