package zillow

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// RentalListListings returns the units the authenticated user manages
// in Zillow Rental Manager.
func (c *Client) RentalListListings(ctx context.Context) ([]RentalListing, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	endpoint, err := c.endpoint(EndpointRentalListings)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Properties []struct {
			ID         string  `json:"id"`
			ZPID       int     `json:"zpid"`
			Street     string  `json:"streetAddress"`
			City       string  `json:"city"`
			State      string  `json:"state"`
			Status     string  `json:"status"`
			Rent       int     `json:"rent"`
			Beds       int     `json:"bedrooms"`
			Baths      float64 `json:"bathrooms"`
			Sqft       int     `json:"livingArea"`
		} `json:"properties"`
	}
	if err := c.doer.Get(ctx, endpoint, &raw); err != nil {
		return nil, classifyHTTPError(err)
	}
	out := make([]RentalListing, 0, len(raw.Properties))
	for _, p := range raw.Properties {
		l := RentalListing{
			ID: p.ID, StreetAddr: p.Street, City: p.City, State: p.State,
			Status: p.Status, Rent: p.Rent, Beds: p.Beds, Baths: p.Baths, Sqft: p.Sqft,
		}
		if p.ZPID > 0 {
			l.ZPID = fmt.Sprintf("%d", p.ZPID)
		}
		out = append(out, l)
	}
	return out, nil
}

// RentalListApplications lists tenant applications, optionally filtered
// by listing or status.
func (c *Client) RentalListApplications(ctx context.Context, p RentalApplicationsParams) ([]RentalApplication, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	endpoint, err := c.endpoint(EndpointRentalApplications)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if p.ListingID != "" {
		q.Set("listingId", p.ListingID)
	}
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	if p.Limit > 0 {
		q.Set("limit", fmt.Sprintf("%d", p.Limit))
	}
	if encoded := q.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	var raw struct {
		Applications []struct {
			ID            string `json:"id"`
			ListingID     string `json:"listingId"`
			ApplicantID   string `json:"applicantId"`
			Name          string `json:"applicantName"`
			Email         string `json:"applicantEmail"`
			Phone         string `json:"applicantPhone"`
			Status        string `json:"status"`
			SubmittedAt   int64  `json:"submittedEpochMs"`
			Income        int    `json:"reportedIncome"`
			CreditScore   int    `json:"creditScore"`
		} `json:"applications"`
	}
	if err := c.doer.Get(ctx, endpoint, &raw); err != nil {
		return nil, classifyHTTPError(err)
	}
	out := make([]RentalApplication, 0, len(raw.Applications))
	for _, a := range raw.Applications {
		ra := RentalApplication{
			ID: a.ID, ListingID: a.ListingID, ApplicantID: a.ApplicantID,
			Name: a.Name, Email: a.Email, Phone: a.Phone,
			Status: a.Status, Income: a.Income, CreditScore: a.CreditScore,
		}
		if a.SubmittedAt > 0 {
			ra.SubmittedAt = time.UnixMilli(a.SubmittedAt)
		}
		out = append(out, ra)
	}
	return out, nil
}

// RentalApplicationDecision approves or rejects a tenant application.
// Decision must be "approve" or "reject"; "withdraw" is a tenant-only
// action and isn't accepted here.
func (c *Client) RentalApplicationDecision(ctx context.Context, p RentalAppDecisionParams) error {
	if err := c.checkClosed(); err != nil {
		return err
	}
	if strings.TrimSpace(p.ApplicationID) == "" {
		return fmt.Errorf("%w: ApplicationID required", ErrInvalidParams)
	}
	switch strings.ToLower(strings.TrimSpace(p.Decision)) {
	case "approve", "reject":
	default:
		return fmt.Errorf("%w: Decision must be 'approve' or 'reject'", ErrInvalidParams)
	}
	if err := c.requireConfirm(p.Confirm); err != nil {
		return err
	}
	if c.dryRun {
		return nil
	}
	endpoint, err := c.endpoint(EndpointRentalAppDecision, "id", urlEscape(p.ApplicationID))
	if err != nil {
		return err
	}
	body := map[string]any{"decision": strings.ToLower(p.Decision), "reason": p.Reason}
	return classifyHTTPError(c.doer.PostJSON(ctx, endpoint, body, nil))
}

// RentalInboxListThreads returns the landlord-side message threads.
func (c *Client) RentalInboxListThreads(ctx context.Context, p InboxListParams) ([]RentalThread, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	endpoint, err := c.endpoint(EndpointRentalInboxList)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", fmt.Sprintf("%d", p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if p.OnlyUnread {
		q.Set("unread", "true")
	}
	if encoded := q.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}
	var raw struct {
		Threads []struct {
			ID            string `json:"id"`
			ListingID     string `json:"listingId"`
			Counterparty  string `json:"counterpartyName"`
			UnreadCount   int    `json:"unreadCount"`
			LastMessageAt int64  `json:"lastMessageEpochMs"`
			Preview       string `json:"previewText"`
		} `json:"threads"`
	}
	if err := c.doer.Get(ctx, endpoint, &raw); err != nil {
		return nil, classifyHTTPError(err)
	}
	out := make([]RentalThread, 0, len(raw.Threads))
	for _, t := range raw.Threads {
		rt := RentalThread{
			ID: t.ID, ListingID: t.ListingID, Counterparty: t.Counterparty,
			UnreadCount: t.UnreadCount, Preview: t.Preview,
		}
		if t.LastMessageAt > 0 {
			rt.LastMessageAt = time.UnixMilli(t.LastMessageAt)
		}
		out = append(out, rt)
	}
	return out, nil
}

// RentalInboxGetThread returns the messages in a rental-inbox thread.
func (c *Client) RentalInboxGetThread(ctx context.Context, p InboxThreadParams) ([]InboxMessage, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.ThreadID) == "" {
		return nil, fmt.Errorf("%w: ThreadID required", ErrInvalidParams)
	}
	endpoint, err := c.endpoint(EndpointRentalInboxThread, "id", urlEscape(p.ThreadID))
	if err != nil {
		return nil, err
	}
	if p.Limit > 0 {
		endpoint += "?limit=" + fmt.Sprintf("%d", p.Limit)
	}
	var raw struct {
		Messages []rawMessage `json:"messages"`
	}
	if err := c.doer.Get(ctx, endpoint, &raw); err != nil {
		return nil, classifyHTTPError(err)
	}
	out := make([]InboxMessage, 0, len(raw.Messages))
	for _, m := range raw.Messages {
		out = append(out, m.toMessage(p.ThreadID))
	}
	return out, nil
}

// RentalInboxSendMessage posts a reply in a rental-inbox thread.
func (c *Client) RentalInboxSendMessage(ctx context.Context, p RentalInboxSendParams) error {
	if err := c.checkClosed(); err != nil {
		return err
	}
	if strings.TrimSpace(p.ThreadID) == "" {
		return fmt.Errorf("%w: ThreadID required", ErrInvalidParams)
	}
	if strings.TrimSpace(p.Body) == "" {
		return fmt.Errorf("%w: Body required", ErrInvalidParams)
	}
	if err := c.requireConfirm(p.Confirm); err != nil {
		return err
	}
	if c.dryRun {
		return nil
	}
	endpoint, err := c.endpoint(EndpointRentalInboxSend, "id", urlEscape(p.ThreadID))
	if err != nil {
		return err
	}
	return classifyHTTPError(c.doer.PostJSON(ctx, endpoint, map[string]any{"body": p.Body}, nil))
}
