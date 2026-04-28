package zillow

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// SavedHomes lists the authenticated user's saved/favorited homes.
//
// NOTE: this calls a private session endpoint. If you see
// ErrEndpointDrift, capture the request from your browser's Network tab
// and override via WithEndpoints(EndpointSavedHomes).
func (c *Client) SavedHomes(ctx context.Context) ([]SavedHome, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	url, err := c.endpoint(EndpointSavedHomes)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Homes []struct {
			ZPID    int    `json:"zpid"`
			Street  string `json:"streetAddress"`
			City    string `json:"city"`
			State   string `json:"state"`
			SavedAt int64  `json:"dateSaved"`
			Note    string `json:"note"`
		} `json:"savedHomes"`
	}
	if err := c.doer.Get(ctx, url, &raw); err != nil {
		return nil, classifyHTTPError(err)
	}
	out := make([]SavedHome, 0, len(raw.Homes))
	for _, h := range raw.Homes {
		s := SavedHome{
			ZPID:       fmt.Sprintf("%d", h.ZPID),
			StreetAddr: h.Street,
			City:       h.City,
			State:      h.State,
			Note:       h.Note,
		}
		if h.SavedAt > 0 {
			s.SavedAt = time.UnixMilli(h.SavedAt)
		}
		out = append(out, s)
	}
	return out, nil
}

// SaveHome adds a property to the user's saved homes.
func (c *Client) SaveHome(ctx context.Context, p SaveHomeParams) error {
	if err := c.checkClosed(); err != nil {
		return err
	}
	if strings.TrimSpace(p.ZPID) == "" {
		return fmt.Errorf("%w: ZPID required", ErrInvalidParams)
	}
	if err := c.requireConfirm(p.Confirm); err != nil {
		return err
	}
	if c.dryRun {
		return nil
	}
	url, err := c.endpoint(EndpointSavedHomeAdd)
	if err != nil {
		return err
	}
	body := map[string]any{"zpid": atoiOr(p.ZPID, 0), "note": p.Note}
	return classifyHTTPError(c.doer.PostJSON(ctx, url, body, nil))
}

// UnsaveHome removes a property from the user's saved homes.
func (c *Client) UnsaveHome(ctx context.Context, p UnsaveHomeParams) error {
	if err := c.checkClosed(); err != nil {
		return err
	}
	if strings.TrimSpace(p.ZPID) == "" {
		return fmt.Errorf("%w: ZPID required", ErrInvalidParams)
	}
	if err := c.requireConfirm(p.Confirm); err != nil {
		return err
	}
	if c.dryRun {
		return nil
	}
	url, err := c.endpoint(EndpointSavedHomeRemove)
	if err != nil {
		return err
	}
	body := map[string]any{"zpid": atoiOr(p.ZPID, 0)}
	return classifyHTTPError(c.doer.PostJSON(ctx, url, body, nil))
}

// SavedSearches lists the authenticated user's saved searches.
func (c *Client) SavedSearches(ctx context.Context) ([]SavedSearch, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	url, err := c.endpoint(EndpointSavedSearches)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Searches []struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			Query        string `json:"query"`
			AlertCadence string `json:"alertCadence"`
			CreatedAt    int64  `json:"createdAt"`
		} `json:"savedSearches"`
	}
	if err := c.doer.Get(ctx, url, &raw); err != nil {
		return nil, classifyHTTPError(err)
	}
	out := make([]SavedSearch, 0, len(raw.Searches))
	for _, s := range raw.Searches {
		ss := SavedSearch{
			ID: s.ID, Name: s.Name, Query: s.Query, AlertCadence: s.AlertCadence,
		}
		if s.CreatedAt > 0 {
			ss.CreatedAt = time.UnixMilli(s.CreatedAt)
		}
		out = append(out, ss)
	}
	return out, nil
}

// CreateSavedSearch persists a search the user can return to.
func (c *Client) CreateSavedSearch(ctx context.Context, p CreateSavedSearchParams) (SavedSearch, error) {
	if err := c.checkClosed(); err != nil {
		return SavedSearch{}, err
	}
	if strings.TrimSpace(p.Query) == "" && strings.TrimSpace(p.Name) == "" {
		return SavedSearch{}, fmt.Errorf("%w: Name or Query required", ErrInvalidParams)
	}
	if err := c.requireConfirm(p.Confirm); err != nil {
		return SavedSearch{}, err
	}
	if c.dryRun {
		return SavedSearch{Name: p.Name, Query: p.Query, AlertCadence: p.AlertCadence}, nil
	}
	url, err := c.endpoint(EndpointSavedSearchCreate)
	if err != nil {
		return SavedSearch{}, err
	}
	body := map[string]any{
		"name":         p.Name,
		"query":        p.Query,
		"filterState":  buildSearchBody(SearchParams{Query: p.Query, Filter: p.Filter})["searchQueryState"].(map[string]any)["filterState"],
		"alertCadence": p.AlertCadence,
	}
	var resp struct {
		ID        string `json:"id"`
		CreatedAt int64  `json:"createdAt"`
	}
	if err := c.doer.PostJSON(ctx, url, body, &resp); err != nil {
		return SavedSearch{}, classifyHTTPError(err)
	}
	out := SavedSearch{ID: resp.ID, Name: p.Name, Query: p.Query, Filter: p.Filter, AlertCadence: p.AlertCadence}
	if resp.CreatedAt > 0 {
		out.CreatedAt = time.UnixMilli(resp.CreatedAt)
	}
	return out, nil
}

// DeleteSavedSearch removes a saved search by ID.
func (c *Client) DeleteSavedSearch(ctx context.Context, p DeleteSavedSearchParams) error {
	if err := c.checkClosed(); err != nil {
		return err
	}
	if strings.TrimSpace(p.ID) == "" {
		return fmt.Errorf("%w: ID required", ErrInvalidParams)
	}
	if err := c.requireConfirm(p.Confirm); err != nil {
		return err
	}
	if c.dryRun {
		return nil
	}
	url, err := c.endpoint(EndpointSavedSearchDelete)
	if err != nil {
		return err
	}
	body := map[string]any{"id": p.ID}
	return classifyHTTPError(c.doer.PostJSON(ctx, url, body, nil))
}
