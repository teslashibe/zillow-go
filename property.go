package zillow

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// GetProperty fetches deep property details by zpid using Zillow's
// public GraphQL endpoint (the same query the property page makes).
func (c *Client) GetProperty(ctx context.Context, zpid string) (Property, error) {
	if err := c.checkClosed(); err != nil {
		return Property{}, err
	}
	zpid = strings.TrimSpace(zpid)
	if zpid == "" {
		return Property{}, fmt.Errorf("%w: zpid is required", ErrInvalidParams)
	}
	url, err := c.endpoint(EndpointPropertyGraphQL)
	if err != nil {
		return Property{}, err
	}
	body := map[string]any{
		"operationName": "ForSaleShopperPlatformFullRenderQuery",
		"variables": map[string]any{
			"zpid":         atoiOr(zpid, 0),
			"contactFormRenderParameter": map[string]any{
				"zpid":         atoiOr(zpid, 0),
				"platform":     "desktop",
				"isDoubleScroll": true,
			},
		},
		"clientVersion": "home-details/6.0.0.0.master.f23b8b9",
		"queryId":       "5dba8c87f4af5c5d4b3b8b3a8c4f6e9b",
	}
	var raw struct {
		Data struct {
			Property struct {
				ZPID            int     `json:"zpid"`
				StreetAddress   string  `json:"streetAddress"`
				City            string  `json:"city"`
				State           string  `json:"state"`
				Zipcode         string  `json:"zipcode"`
				Latitude        float64 `json:"latitude"`
				Longitude       float64 `json:"longitude"`
				HomeType        string  `json:"homeType"`
				HomeStatus      string  `json:"homeStatus"`
				Price           int     `json:"price"`
				Zestimate       int     `json:"zestimate"`
				RentZestimate   int     `json:"rentZestimate"`
				Bedrooms        int     `json:"bedrooms"`
				Bathrooms       float64 `json:"bathrooms"`
				LivingArea      int     `json:"livingArea"`
				LotSize         int     `json:"lotSize"`
				YearBuilt       int     `json:"yearBuilt"`
				Description     string  `json:"description"`
				HdpURL          string  `json:"hdpUrl"`
				DateListedEpoch int64   `json:"datePostedString"`
				Photos          []struct {
					URL string `json:"url"`
				} `json:"originalPhotos"`
			} `json:"property"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := c.doer.PostJSON(ctx, url, body, &raw); err != nil {
		return Property{}, classifyHTTPError(err)
	}
	if len(raw.Errors) > 0 {
		return Property{}, fmt.Errorf("%w: %s", ErrEndpointDrift, raw.Errors[0].Message)
	}
	p := raw.Data.Property
	if p.ZPID == 0 {
		return Property{}, ErrNotFound
	}
	out := Property{
		ZPID:          fmt.Sprintf("%d", p.ZPID),
		StreetAddr:    p.StreetAddress,
		City:          p.City,
		State:         p.State,
		ZIP:           p.Zipcode,
		Latitude:      p.Latitude,
		Longitude:     p.Longitude,
		HomeType:      p.HomeType,
		HomeStatus:    p.HomeStatus,
		Price:         p.Price,
		Zestimate:     p.Zestimate,
		RentZestimate: p.RentZestimate,
		Beds:          p.Bedrooms,
		Baths:         p.Bathrooms,
		Sqft:          p.LivingArea,
		LotSize:       p.LotSize,
		YearBuilt:     p.YearBuilt,
		Description:   p.Description,
		URL:           absoluteZillowURL(p.HdpURL),
	}
	if p.DateListedEpoch > 0 {
		out.DateListed = time.Unix(p.DateListedEpoch, 0)
	}
	for _, ph := range p.Photos {
		if ph.URL != "" {
			out.Photos = append(out.Photos, ph.URL)
		}
	}
	return out, nil
}

// GetZestimate is a convenience wrapper around GetProperty that returns
// just the Zestimate and rent-Zestimate values.
func (c *Client) GetZestimate(ctx context.Context, zpid string) (struct {
	ZPID          string `json:"zpid"`
	Zestimate     int    `json:"zestimate"`
	RentZestimate int    `json:"rentZestimate"`
}, error) {
	type result = struct {
		ZPID          string `json:"zpid"`
		Zestimate     int    `json:"zestimate"`
		RentZestimate int    `json:"rentZestimate"`
	}
	p, err := c.GetProperty(ctx, zpid)
	if err != nil {
		return result{}, err
	}
	return result{ZPID: p.ZPID, Zestimate: p.Zestimate, RentZestimate: p.RentZestimate}, nil
}
