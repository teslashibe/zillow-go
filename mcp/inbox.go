package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

type InboxListInput struct {
	Limit      int    `json:"limit,omitempty" jsonschema:"minimum=1,maximum=200,default=20"`
	Cursor     string `json:"cursor,omitempty" jsonschema:"description=pagination cursor returned by the previous call"`
	OnlyUnread bool   `json:"only_unread,omitempty"`
}

func inboxList(ctx context.Context, c *zillow.Client, in InboxListInput) (any, error) {
	return c.InboxListThreads(ctx, zillow.InboxListParams{
		Limit: in.Limit, Cursor: in.Cursor, OnlyUnread: in.OnlyUnread,
	})
}

type InboxThreadInput struct {
	ThreadID string `json:"thread_id" jsonschema:"description=ID of the thread to fetch messages for,required"`
	Limit    int    `json:"limit,omitempty" jsonschema:"minimum=1,maximum=500,default=50"`
}

func inboxThread(ctx context.Context, c *zillow.Client, in InboxThreadInput) (any, error) {
	return c.InboxGetThread(ctx, zillow.InboxThreadParams{ThreadID: in.ThreadID, Limit: in.Limit})
}

type InboxSendInput struct {
	ThreadID string `json:"thread_id" jsonschema:"description=ID of the thread to reply in,required"`
	Body     string `json:"body" jsonschema:"description=plain-text reply body,required"`
	Confirm  bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func inboxSend(ctx context.Context, c *zillow.Client, in InboxSendInput) (any, error) {
	if err := c.InboxSendMessage(ctx, zillow.InboxSendParams{
		ThreadID: in.ThreadID, Body: in.Body, Confirm: in.Confirm,
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

type InboxMarkReadInput struct {
	ThreadID string `json:"thread_id" jsonschema:"description=ID of the thread to mark read,required"`
	Confirm  bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func inboxMarkRead(ctx context.Context, c *zillow.Client, in InboxMarkReadInput) (any, error) {
	if err := c.InboxMarkRead(ctx, zillow.InboxMarkReadParams{ThreadID: in.ThreadID, Confirm: in.Confirm}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

var inboxTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, InboxListInput](
		"zillow_inbox_list_threads",
		"List consumer-side message threads (replies to listings, agent conversations)",
		"InboxListThreads",
		inboxList,
	),
	mcptool.Define[*zillow.Client, InboxThreadInput](
		"zillow_inbox_get_thread",
		"Fetch the messages in one inbox thread, newest first",
		"InboxGetThread",
		inboxThread,
	),
	mcptool.Define[*zillow.Client, InboxSendInput](
		"zillow_inbox_send_message",
		"Post a reply in an inbox thread (write; confirm-gated)",
		"InboxSendMessage",
		inboxSend,
	),
	mcptool.Define[*zillow.Client, InboxMarkReadInput](
		"zillow_inbox_mark_read",
		"Mark all messages in an inbox thread as read (write; confirm-gated)",
		"InboxMarkRead",
		inboxMarkRead,
	),
}
