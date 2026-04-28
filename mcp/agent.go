package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zillow "github.com/teslashibe/zillow-go"
)

type ContactAgentInput struct {
	ZPID    string `json:"zpid" jsonschema:"description=ZPID of the listing whose agent you want to contact,required"`
	Name    string `json:"name,omitempty" jsonschema:"description=your name (defaults to the account name when blank)"`
	Email   string `json:"email,omitempty" jsonschema:"description=your email (defaults to the account email when blank)"`
	Phone   string `json:"phone,omitempty"`
	Body    string `json:"body" jsonschema:"description=your message to the agent,required"`
	Confirm bool   `json:"confirm" jsonschema:"description=must be true when the host enforces confirm-on-write,required"`
}

func contactAgent(ctx context.Context, c *zillow.Client, in ContactAgentInput) (any, error) {
	if err := c.ContactAgent(ctx, zillow.ContactAgentParams{
		ZPID: in.ZPID, Name: in.Name, Email: in.Email, Phone: in.Phone,
		Body: in.Body, Confirm: in.Confirm,
	}); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

var agentTools = []mcptool.Tool{
	mcptool.Define[*zillow.Client, ContactAgentInput](
		"zillow_contact_agent",
		"Submit a lead form to the listing agent for a property (write; confirm-gated)",
		"ContactAgent",
		contactAgent,
	),
}
