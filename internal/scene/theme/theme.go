package theme

import (
	"fmt"
	"io/fs"
	"sync"
	"sync/atomic"

	"tuios-office/assets"
	"tuios-office/internal/agent"
	"tuios-office/internal/scene/pix"
)

// order is the picker order of All; the variant files are named after it.
var order = [...]string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"}

// all is the office theme's variants, parsed the first time they are asked for.
var all = sync.OnceValue(func() []*Theme {
	themes, err := load()
	if err != nil {
		panic("theme: bundled variants: " + err.Error())
	}
	return themes
})

// All lists the office theme's variants in picker order: the embedded files
// under themes/office/variants, parsed the first time they are asked for, and
// the same ones at every call after. A bundled file that does not parse is a
// build defect, so it panics. The program does not ask for them: it draws the
// variants of the theme it loads (world.Load), and parses none before then.
// Every caller shares them, so none may change them.
func All() []*Theme { return all() }

func load() ([]*Theme, error) {
	themes := make([]*Theme, 0, len(order))
	for _, name := range order {
		src, err := fs.ReadFile(assets.FS, variantDir+name+".toml")
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		t, err := Parse(name, src)
		if err != nil {
			return nil, err
		}
		themes = append(themes, t)
	}
	return themes, nil
}

const variantDir = "themes/office/variants/"

// ByName returns the variant of All whose Name is name, or nil when there is
// none. Like All, it parses the variants the first time it is asked.
func ByName(name string) *Theme {
	for _, t := range All() {
		if t.Name == name {
			return t
		}
	}
	return nil
}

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
