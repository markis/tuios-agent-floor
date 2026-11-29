package theme

import (
	"fmt"
	"io/fs"
	"sync"

	"tuios-agent-floor/assets"
)

// order is the office theme's variants in its order, as its theme.toml lists
// them; each is the file of its name under themes/office/variants.
var order = [...]string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"}

// office is the office theme's variants in that order, parsed once for the
// package's tests. An embedded file that does not parse panics, which
// TestEveryVariantParses reports first.
var office = sync.OnceValue(func() []*Theme {
	themes := make([]*Theme, 0, len(order))
	for _, name := range order {
		src, err := fs.ReadFile(assets.FS, "themes/office/variants/"+name+".toml")
		if err != nil {
			panic(fmt.Sprintf("theme: reading %s: %v", name, err))
		}
		t, err := Parse(name, src)
		if err != nil {
			panic(fmt.Sprintf("theme: %v", err))
		}
		themes = append(themes, t)
	}
	return themes
})

// byName is the office's variant called name, nil for none.
func byName(name string) *Theme {
	for _, t := range office() {
		if t.Name == name {
			return t
		}
	}
	return nil
}
