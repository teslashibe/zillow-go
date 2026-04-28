package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

type EmptyInput struct{}

func savedHomes(ctx context.Context, c *zillow.Client, _ EmptyInput) (any, error) {
	return c.SavedHomes(ctx)
}

func savedSearches(ctx context.Context, c *zillow.Client, _ EmptyInput) (any, error) {
	return c.SavedSearches(ctx)
}

type SaveHomeInput struct {
	ZPID    string `json:"zpid" jsonschema:"description=Zillow property ID to save,required"`
	Note    string `json:"note,omitempty" jsonschema:"description=optional private note attached to the saved home"`
	Confirm bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func saveHome(ctx context.Context, c *zillow.Client, in SaveHomeInput) (any, error) {
	if err := c.SaveHome(ctx, zillow.SaveHomeParams{ZPID: in.ZPID, Note: in.Note, Confirm: in.Confirm}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

type UnsaveHomeInput struct {
	ZPID    string `json:"zpid" jsonschema:"description=Zillow property ID to remove,required"`
	Confirm bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func unsaveHome(ctx context.Context, c *zillow.Client, in UnsaveHomeInput) (any, error) {
	if err := c.UnsaveHome(ctx, zillow.UnsaveHomeParams{ZPID: in.ZPID, Confirm: in.Confirm}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

type CreateSavedSearchInput struct {
	Name         string `json:"name,omitempty"`
	Query        string `json:"query" jsonschema:"description=location query for the search,required"`
	AlertCadence string `json:"alert_cadence,omitempty" jsonschema:"description=how often Zillow should email new matches,enum=instant,enum=daily,enum=weekly,enum=off"`
	Confirm      bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func createSavedSearch(ctx context.Context, c *zillow.Client, in CreateSavedSearchInput) (any, error) {
	return c.CreateSavedSearch(ctx, zillow.CreateSavedSearchParams{
		Name: in.Name, Query: in.Query, AlertCadence: in.AlertCadence, Confirm: in.Confirm,
	})
}

type DeleteSavedSearchInput struct {
	ID      string `json:"id" jsonschema:"description=saved-search ID to delete,required"`
	Confirm bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func deleteSavedSearch(ctx context.Context, c *zillow.Client, in DeleteSavedSearchInput) (any, error) {
	if err := c.DeleteSavedSearch(ctx, zillow.DeleteSavedSearchParams{ID: in.ID, Confirm: in.Confirm}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

var savedTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, EmptyInput](
		"zillow_saved_homes",
		"List the authenticated user's saved (favorited) homes",
		"SavedHomes",
		savedHomes,
	),
	mcptool.Define[*zillow.Client, SaveHomeInput](
		"zillow_save_home",
		"Add a property to the authenticated user's saved homes (write; confirm-gated)",
		"SaveHome",
		saveHome,
	),
	mcptool.Define[*zillow.Client, UnsaveHomeInput](
		"zillow_unsave_home",
		"Remove a property from the authenticated user's saved homes (write; confirm-gated)",
		"UnsaveHome",
		unsaveHome,
	),
	mcptool.Define[*zillow.Client, EmptyInput](
		"zillow_saved_searches",
		"List the authenticated user's saved searches and their alert cadences",
		"SavedSearches",
		savedSearches,
	),
	mcptool.Define[*zillow.Client, CreateSavedSearchInput](
		"zillow_create_saved_search",
		"Create a new saved search with optional alert cadence (write; confirm-gated)",
		"CreateSavedSearch",
		createSavedSearch,
	),
	mcptool.Define[*zillow.Client, DeleteSavedSearchInput](
		"zillow_delete_saved_search",
		"Delete a saved search by ID (write; confirm-gated)",
		"DeleteSavedSearch",
		deleteSavedSearch,
	),
}
