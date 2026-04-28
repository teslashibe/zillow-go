package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

func rentalListings(ctx context.Context, c *zillow.Client, _ EmptyInput) (any, error) {
	return c.RentalListListings(ctx)
}

type RentalApplicationsInput struct {
	ListingID string `json:"listing_id,omitempty" jsonschema:"description=optional listing filter"`
	Status    string `json:"status,omitempty" jsonschema:"description=optional status filter,enum=submitted,enum=approved,enum=rejected,enum=withdrawn"`
	Limit     int    `json:"limit,omitempty" jsonschema:"minimum=1,maximum=200,default=50"`
}

func rentalApps(ctx context.Context, c *zillow.Client, in RentalApplicationsInput) (any, error) {
	return c.RentalListApplications(ctx, zillow.RentalApplicationsParams{
		ListingID: in.ListingID, Status: in.Status, Limit: in.Limit,
	})
}

type RentalAppDecisionInput struct {
	ApplicationID string `json:"application_id" jsonschema:"description=tenant application ID,required"`
	Decision      string `json:"decision" jsonschema:"description=decision to record,enum=approve,enum=reject,required"`
	Reason        string `json:"reason,omitempty"`
	Confirm       bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func rentalDecision(ctx context.Context, c *zillow.Client, in RentalAppDecisionInput) (any, error) {
	if err := c.RentalApplicationDecision(ctx, zillow.RentalAppDecisionParams{
		ApplicationID: in.ApplicationID, Decision: in.Decision, Reason: in.Reason, Confirm: in.Confirm,
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

func rentalInboxList(ctx context.Context, c *zillow.Client, in InboxListInput) (any, error) {
	return c.RentalInboxListThreads(ctx, zillow.InboxListParams{
		Limit: in.Limit, Cursor: in.Cursor, OnlyUnread: in.OnlyUnread,
	})
}

func rentalInboxThread(ctx context.Context, c *zillow.Client, in InboxThreadInput) (any, error) {
	return c.RentalInboxGetThread(ctx, zillow.InboxThreadParams{ThreadID: in.ThreadID, Limit: in.Limit})
}

type RentalInboxSendInput struct {
	ThreadID string `json:"thread_id" jsonschema:"description=ID of the rental thread to reply in,required"`
	Body     string `json:"body" jsonschema:"description=plain-text reply body,required"`
	Confirm  bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func rentalInboxSend(ctx context.Context, c *zillow.Client, in RentalInboxSendInput) (any, error) {
	if err := c.RentalInboxSendMessage(ctx, zillow.RentalInboxSendParams{
		ThreadID: in.ThreadID, Body: in.Body, Confirm: in.Confirm,
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

var rentalTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, EmptyInput](
		"zillow_rental_list_listings",
		"List the units the authenticated user manages in Zillow Rental Manager",
		"RentalListListings",
		rentalListings,
	),
	mcptool.Define[*zillow.Client, RentalApplicationsInput](
		"zillow_rental_list_applications",
		"List tenant applications, optionally filtered by listing or status",
		"RentalListApplications",
		rentalApps,
	),
	mcptool.Define[*zillow.Client, RentalAppDecisionInput](
		"zillow_rental_application_decision",
		"Approve or reject a tenant application (write; confirm-gated)",
		"RentalApplicationDecision",
		rentalDecision,
	),
	mcptool.Define[*zillow.Client, InboxListInput](
		"zillow_rental_inbox_list_threads",
		"List landlord-side message threads in Rental Manager",
		"RentalInboxListThreads",
		rentalInboxList,
	),
	mcptool.Define[*zillow.Client, InboxThreadInput](
		"zillow_rental_inbox_get_thread",
		"Fetch the messages in one Rental Manager thread, newest first",
		"RentalInboxGetThread",
		rentalInboxThread,
	),
	mcptool.Define[*zillow.Client, RentalInboxSendInput](
		"zillow_rental_inbox_send_message",
		"Post a reply in a Rental Manager thread (write; confirm-gated)",
		"RentalInboxSendMessage",
		rentalInboxSend,
	),
}
