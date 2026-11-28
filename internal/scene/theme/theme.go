package theme

import (
	"sync/atomic"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/pix"
)

// parses counts the runs of Parse, for the tests that hold that no process
// parses a palette before it draws an office.
var parses atomic.Int64

// ForKind is the hue a screen glows in while a tool of kind runs; Default for a
// kind with no hue of its own.
func (c *ToolGlowColors) ForKind(kind agent.ToolKind) pix.RGB {
	switch kind {
	case agent.ToolEdit:
		return c.Edit
	case agent.ToolRead:
		return c.Read
	case agent.ToolBash:
		return c.Bash
	case agent.ToolTask:
		return c.Agent
	case agent.ToolSearch:
		return c.Grep
	case agent.ToolOther:
	}
	return c.Default
}

// ByPrefix is the hue of the source with this label prefix (agent.LabelPrefix);
// false for any but those this office reads.
func (c *SourceColors) ByPrefix(prefix string) (pix.RGB, bool) {
	switch prefix {
	case "cc":
		return c.ClaudeCode, true
	case "oc":
		return c.Opencode, true
	}
	return pix.RGB{}, false
}
