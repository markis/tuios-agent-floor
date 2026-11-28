package theme

import (
	"fmt"

	"tuios-office/assets"
	"tuios-office/internal/agent"
	"tuios-office/internal/scene/pix"
)

// order is the picker order of All; the variant files are named after it.
var order = []string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"}

// All lists every theme in picker order. The variants are the embedded files
// under themes/office/variants, parsed once when the package loads; a bundled
// file that does not parse is a build defect, so it panics.
var All = func() []*Theme {
	all, err := load()
	if err != nil {
		panic("theme: bundled variants: " + err.Error())
	}
	return all
}()

func load() ([]*Theme, error) {
	all := make([]*Theme, 0, len(order))
	for _, name := range order {
		src, err := assets.FS.ReadFile(variantDir + name + ".toml")
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		t, err := Parse(name, src)
		if err != nil {
			return nil, err
		}
		all = append(all, t)
	}
	return all, nil
}

const variantDir = "themes/office/variants/"

// ByName returns the theme whose Name is name, or nil when there is none.
func ByName(name string) *Theme {
	for _, t := range All {
		if t.Name == name {
			return t
		}
	}
	return nil
}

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
