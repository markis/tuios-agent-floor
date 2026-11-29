package theme

import (
	"reflect"
	"sync"
	"sync/atomic"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/pix"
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

// colors is where in a Theme each single color lies, by its name in a variant
// file: its group's table and its key, "ui.neon_brand".
var colors = sync.OnceValue(func() map[string][]int {
	out := map[string][]int{}
	rgb := reflect.TypeFor[pix.RGB]()
	for g := range reflect.TypeFor[Theme]().Fields() {
		if g.Type.Kind() != reflect.Struct {
			continue
		}
		for f := range g.Type.Fields() {
			if f.Type == rgb {
				out[snake(g.Name)+"."+snake(f.Name)] = []int{g.Index[0], f.Index[0]}
			}
		}
	}
	return out
})

// IsColor reports whether field names one color of every variant, as its file
// spells it: its table and its key, "ui.neon_brand". A list of colors is none.
func IsColor(field string) bool {
	_, ok := colors()[field]
	return ok
}

// Color is t's color that field names (IsColor); false for none.
func (t *Theme) Color(field string) (pix.RGB, bool) {
	at, ok := colors()[field]
	if !ok {
		return pix.RGB{}, false
	}
	return reflect.TypeAssert[pix.RGB](reflect.ValueOf(t).Elem().FieldByIndex(at))
}
