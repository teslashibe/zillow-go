// Package mcp exposes the zillow-go [zillow.Client] surface as a set
// of MCP (Model Context Protocol) tools that any host application can
// mount on its own MCP server.
//
// Tools are defined via [mcptool.Define] so JSON input schemas are
// reflected from typed input structs — no hand-maintained schemas, no
// drift. The coverage test in mcp_test.go fails if a new exported
// method is added to *zillow.Client without either being wrapped by a
// tool or appearing in [Excluded] (with a reason).
package mcp

import "github.com/teslashibe/mcptool"

// Provider implements [mcptool.Provider] for zillow-go.
type Provider struct{}

// Platform returns "zillow".
func (Provider) Platform() string { return "zillow" }

// Tools returns every zillow-go MCP tool, in registration order.
func (Provider) Tools() []mcptool.Tool {
	out := make([]mcptool.Tool, 0,
		len(statusTools)+len(rateLimitTools)+len(searchTools)+
			len(propertyTools)+len(savedTools)+len(inboxTools)+
			len(agentTools)+len(rentalTools))
	out = append(out, statusTools...)
	out = append(out, rateLimitTools...)
	out = append(out, searchTools...)
	out = append(out, propertyTools...)
	out = append(out, savedTools...)
	out = append(out, inboxTools...)
	out = append(out, agentTools...)
	out = append(out, rentalTools...)
	return out
}
