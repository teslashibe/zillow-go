package zillow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Search calls Zillow's async-create-search-page-state endpoint, which
// is the JSON API powering the public search page. Either Query (free
// text) or MapBounds (lat/long box) must be set.
func (c *Client) Search(ctx context.Context, p SearchParams) (SearchResult, error) {
	if err := c.checkClosed(); err != nil {
		return SearchResult{}, err
	}
	if strings.TrimSpace(p.Query) == "" && p.MapBounds == (MapBounds{}) {
		return SearchResult{}, fmt.Errorf("%w: Query or MapBounds is required", ErrInvalidParams)
	}
	url, err := c.endpoint(EndpointSearch)
	if err != nil {
		return SearchResult{}, err
	}
	body := buildSearchBody(p)
	var raw struct {
		Cat1 struct {
			SearchResults struct {
				ListResults []rawListing `json:"listResults"`
			} `json:"searchResults"`
			SearchList struct {
				TotalResultCount int `json:"totalResultCount"`
			} `json:"searchList"`
		} `json:"cat1"`
	}
	if err := c.doer.PostJSON(ctx, url, body, &raw); err != nil {
		return SearchResult{}, classifyHTTPError(err)
	}
	out := SearchResult{
		Listings:  make([]Listing, 0, len(raw.Cat1.SearchResults.ListResults)),
		Total:     raw.Cat1.SearchList.TotalResultCount,
		Page:      ifZero(p.Page, 1),
		MapBounds: p.MapBounds,
	}
	for _, r := range raw.Cat1.SearchResults.ListResults {
		out.Listings = append(out.Listings, r.toListing())
	}
	// HasMore: Zillow returns at most 40 per page on this endpoint.
	// We can compute "fetched so far" from page * pageSize and compare
	// against Total without assuming the current page is full — the
	// last page is often partial which would otherwise misreport.
	const pageSize = 40
	fetched := (out.Page - 1) * pageSize + len(out.Listings)
	out.HasMore = len(out.Listings) > 0 && fetched < out.Total
	return out, nil
}

type rawListing struct {
	ZPID              json.Number `json:"zpid"`
	Address           string      `json:"address"`
	AddressStreet     string      `json:"addressStreet"`
	AddressCity       string      `json:"addressCity"`
	AddressState      string      `json:"addressState"`
	AddressZipcode    string      `json:"addressZipcode"`
	Latitude          float64     `json:"latLong_latitude"`
	Longitude         float64     `json:"latLong_longitude"`
	Price             json.Number `json:"unformattedPrice"`
	PriceText         string      `json:"price"`
	Beds              json.Number `json:"beds"`
	Baths             float64     `json:"baths"`
	Area              json.Number `json:"area"`
	HomeType          string      `json:"hdpData_homeInfo_homeType"`
	HomeStatus        string      `json:"hdpData_homeInfo_homeStatus"`
	DetailURL         string      `json:"detailUrl"`
	ImgSrc            string      `json:"imgSrc"`
	DaysOnZillow      json.Number `json:"days"`
}

func (r rawListing) toListing() Listing {
	street := r.AddressStreet
	if street == "" {
		street = r.Address
	}
	return Listing{
		ZPID:         r.ZPID.String(),
		StreetAddr:   street,
		City:         r.AddressCity,
		State:        r.AddressState,
		ZIP:          r.AddressZipcode,
		Latitude:     r.Latitude,
		Longitude:    r.Longitude,
		Price:        atoiOr(r.Price.String(), 0),
		PriceText:    r.PriceText,
		Beds:         atoiOr(r.Beds.String(), 0),
		Baths:        r.Baths,
		Sqft:         atoiOr(r.Area.String(), 0),
		HomeType:     r.HomeType,
		HomeStatus:   r.HomeStatus,
		URL:          absoluteZillowURL(r.DetailURL),
		ImageURL:     r.ImgSrc,
		DaysOnZillow: atoiOr(r.DaysOnZillow.String(), 0),
	}
}

// buildFilterState returns the inner Zillow filter-state object built
// from a SearchFilter + SortBy. Extracted so saved-search creation can
// reuse the exact same shape without a fragile type assertion against
// buildSearchBody.
func buildFilterState(f SearchFilter, sortBy string) map[string]any {
	fs := map[string]any{}
	addRange(fs, "price", f.MinPrice, f.MaxPrice)
	addRange(fs, "beds", f.MinBedrooms, f.MaxBedrooms)
	addRangeF(fs, "baths", f.MinBathrooms, f.MaxBathrooms)
	addRange(fs, "sqft", f.MinSqft, f.MaxSqft)
	addRange(fs, "built", f.MinYearBuilt, f.MaxYearBuilt)
	if len(f.HomeTypes) > 0 {
		ht := map[string]any{}
		for _, t := range f.HomeTypes {
			ht[string(t)] = map[string]bool{"value": true}
		}
		fs["ht"] = ht
	}
	if f.HasGarage {
		fs["gar"] = map[string]bool{"value": true}
	}
	if f.OpenHouseOnly {
		fs["openHouseFilter"] = map[string]bool{"value": true}
	}
	if f.NewConstruct {
		fs["nc"] = map[string]bool{"value": true}
	}
	if f.PriceReduced {
		fs["pricedReduced"] = map[string]bool{"value": true}
	}
	switch f.ListingStatus {
	case StatusForRent:
		fs["isForRent"] = map[string]bool{"value": true}
		fs["isForSaleByAgent"] = map[string]bool{"value": false}
		fs["isForSaleByOwner"] = map[string]bool{"value": false}
		fs["isNewConstruction"] = map[string]bool{"value": false}
	case StatusSold:
		fs["isRecentlySold"] = map[string]bool{"value": true}
		fs["isForSaleByAgent"] = map[string]bool{"value": false}
		fs["isForSaleByOwner"] = map[string]bool{"value": false}
	}
	if sortBy != "" {
		fs["sortSelection"] = map[string]string{"value": sortBy}
	}
	return fs
}

// buildSearchBody returns the JSON payload Zillow's
// async-create-search-page-state endpoint expects. The shape mirrors
// what the website's "search by query" call sends.
func buildSearchBody(p SearchParams) map[string]any {
	page := ifZero(p.Page, 1)
	searchQuery := map[string]any{
		"pagination":    map[string]any{"currentPage": page},
		"isMapVisible":  true,
		"isListVisible": true,
		"filterState":   buildFilterState(p.Filter, p.SortBy),
	}
	if p.MapBounds != (MapBounds{}) {
		searchQuery["mapBounds"] = map[string]float64{
			"north": p.MapBounds.North, "south": p.MapBounds.South,
			"east": p.MapBounds.East, "west": p.MapBounds.West,
		}
	} else {
		searchQuery["usersSearchTerm"] = p.Query
	}
	return map[string]any{
		"searchQueryState": searchQuery,
		"wants": map[string]any{
			"cat1": []string{"listResults", "mapResults"},
		},
		"requestId": page,
	}
}

func addRange(m map[string]any, key string, lo, hi int) {
	if lo == 0 && hi == 0 {
		return
	}
	v := map[string]int{}
	if lo > 0 {
		v["min"] = lo
	}
	if hi > 0 {
		v["max"] = hi
	}
	m[key] = map[string]any{"value": v}
}

func addRangeF(m map[string]any, key string, lo, hi float64) {
	if lo == 0 && hi == 0 {
		return
	}
	v := map[string]float64{}
	if lo > 0 {
		v["min"] = lo
	}
	if hi > 0 {
		v["max"] = hi
	}
	m[key] = map[string]any{"value": v}
}

func absoluteZillowURL(u string) string {
	if u == "" {
		return ""
	}
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return u
	}
	if strings.HasPrefix(u, "/") {
		return "https://www.zillow.com" + u
	}
	return "https://www.zillow.com/" + u
}

func ifZero(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

func atoiOr(s string, def int) int {
	if s == "" {
		return def
	}
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil {
		return def
	}
	return n
}
