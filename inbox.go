package zillow

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// InboxListThreads returns the authenticated user's consumer-side
// message threads (replies to listings, agent conversations, etc.).
func (c *Client) InboxListThreads(ctx context.Context, p InboxListParams) ([]InboxThread, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	endpoint, err := c.endpoint(EndpointInboxList)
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
		Conversations []rawThread `json:"conversations"`
	}
	if err := c.doer.Get(ctx, endpoint, &raw); err != nil {
		return nil, classifyHTTPError(err)
	}
	out := make([]InboxThread, 0, len(raw.Conversations))
	for _, t := range raw.Conversations {
		out = append(out, t.toThread())
	}
	return out, nil
}

// InboxGetThread returns the messages in one thread, newest first.
func (c *Client) InboxGetThread(ctx context.Context, p InboxThreadParams) ([]InboxMessage, error) {
	if err := c.checkClosed(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.ThreadID) == "" {
		return nil, fmt.Errorf("%w: ThreadID required", ErrInvalidParams)
	}
	endpoint, err := c.endpoint(EndpointInboxThread, "id", urlEscape(p.ThreadID))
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

// InboxSendMessage posts a reply to a thread.
func (c *Client) InboxSendMessage(ctx context.Context, p InboxSendParams) error {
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
	endpoint, err := c.endpoint(EndpointInboxSend, "id", urlEscape(p.ThreadID))
	if err != nil {
		return err
	}
	return classifyHTTPError(c.doer.PostJSON(ctx, endpoint, map[string]any{"body": p.Body}, nil))
}

// InboxMarkRead clears the unread flag on a thread.
func (c *Client) InboxMarkRead(ctx context.Context, p InboxMarkReadParams) error {
	if err := c.checkClosed(); err != nil {
		return err
	}
	if strings.TrimSpace(p.ThreadID) == "" {
		return fmt.Errorf("%w: ThreadID required", ErrInvalidParams)
	}
	if err := c.requireConfirm(p.Confirm); err != nil {
		return err
	}
	if c.dryRun {
		return nil
	}
	endpoint, err := c.endpoint(EndpointInboxMarkRead, "id", urlEscape(p.ThreadID))
	if err != nil {
		return err
	}
	return classifyHTTPError(c.doer.PostJSON(ctx, endpoint, map[string]any{"read": true}, nil))
}

// ContactAgent submits a lead form against a property listing.
func (c *Client) ContactAgent(ctx context.Context, p ContactAgentParams) error {
	if err := c.checkClosed(); err != nil {
		return err
	}
	if strings.TrimSpace(p.ZPID) == "" {
		return fmt.Errorf("%w: ZPID required", ErrInvalidParams)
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
	endpoint, err := c.endpoint(EndpointContactAgent)
	if err != nil {
		return err
	}
	body := map[string]any{
		"zpid":    atoiOr(p.ZPID, 0),
		"name":    p.Name,
		"email":   p.Email,
		"phone":   p.Phone,
		"message": p.Body,
		"source":  "PROPERTY_DETAIL_LEAD_FORM",
	}
	return classifyHTTPError(c.doer.PostJSON(ctx, endpoint, body, nil))
}

type rawThread struct {
	ID            string `json:"id"`
	Subject       string `json:"subject"`
	Counterparty  string `json:"counterpartyDisplayName"`
	ListingZPID   int    `json:"listingZpid"`
	UnreadCount   int    `json:"unreadCount"`
	LastMessageAt int64  `json:"lastMessageEpochMs"`
	Preview       string `json:"previewText"`
}

func (t rawThread) toThread() InboxThread {
	out := InboxThread{
		ID: t.ID, Subject: t.Subject, Counterparty: t.Counterparty,
		UnreadCount: t.UnreadCount, Preview: t.Preview,
	}
	if t.ListingZPID > 0 {
		out.ListingZPID = fmt.Sprintf("%d", t.ListingZPID)
	}
	if t.LastMessageAt > 0 {
		out.LastMessageAt = time.UnixMilli(t.LastMessageAt)
	}
	return out
}

type rawMessage struct {
	ID         string `json:"id"`
	Sender     string `json:"senderDisplayName"`
	IsFromMe   bool   `json:"isFromMe"`
	Body       string `json:"body"`
	SentAt     int64  `json:"sentEpochMs"`
	IsRead     bool   `json:"isRead"`
}

func (m rawMessage) toMessage(threadID string) InboxMessage {
	out := InboxMessage{
		ID: m.ID, ThreadID: threadID, Sender: m.Sender,
		IsFromMe: m.IsFromMe, Body: m.Body, IsRead: m.IsRead,
	}
	if m.SentAt > 0 {
		out.SentAt = time.UnixMilli(m.SentAt)
	}
	return out
}

func urlEscape(s string) string { return url.PathEscape(s) }
