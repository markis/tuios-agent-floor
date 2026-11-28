package blueprint

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"

	"tuios-office/assets"
	"tuios-office/internal/scene/layout"
)

// The layouts built into the binary: assets/layouts/*.layout, each named for
// its file.

const (
	layoutsDir = "layouts"
	layoutExt  = ".layout"
)

// What can be wrong with the built-in layouts as a set.
var (
	errNoFallback   = errors.New("its fallback is no layout")
	errFallbackRing = errors.New("layouts fall back in a ring")
)

// set is every built-in layout, by name. Every fallback names one of them, and
// no fallbacks make a ring (load).
type set struct {
	names []string // sorted
	files map[string]*File
}

// bundled is the built-in layouts, parsed once.
var bundled = sync.OnceValues(func() (set, error) {
	entries, err := fs.ReadDir(assets.FS, layoutsDir)
	if err != nil {
		return set{}, fmt.Errorf("reading the embedded layouts: %w", err)
	}
	texts := make(map[string]string, len(entries))
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), layoutExt)
		if !ok {
			continue
		}
		b, err := fs.ReadFile(assets.FS, layoutsDir+"/"+e.Name())
		if err != nil {
			return set{}, fmt.Errorf("reading the embedded layout %s: %w", name, err)
		}
		texts[name] = string(b)
	}
	return load(texts)
})

// load parses files, each layout's text by its name, and checks the layouts
// together: every fallback names a layout, and no fallbacks make a ring. The
// files are parsed in name order, so the same broken one is reported first.
func load(files map[string]string) (set, error) {
	s := set{names: slices.Sorted(maps.Keys(files)), files: make(map[string]*File, len(files))}
	for _, name := range s.names {
		f, err := Parse(name, files[name])
		if err != nil {
			return set{}, fmt.Errorf("layout %s: %w", name, err)
		}
		s.files[name] = f
	}
	for _, name := range s.names {
		if fb := s.files[name].Fallback; fb != "" && s.files[fb] == nil {
			return set{}, fmt.Errorf("layout %s: %q: %w", name, fb, errNoFallback)
		}
	}
	for _, name := range s.names {
		if ring := s.ringFrom(name); ring != nil {
			return set{}, fmt.Errorf("%w: %s", errFallbackRing, strings.Join(ring, " -> "))
		}
	}
	return s, nil
}

// ringFrom is the ring of fallbacks that name leads into, as the names from
// where it closes round to where it closes again (b, c, b), or nil.
func (s set) ringFrom(name string) []string {
	var path []string
	for name != "" {
		if i := slices.Index(path, name); i >= 0 {
			return append(path[i:], name)
		}
		path = append(path, name)
		name = s.files[name].Fallback
	}
	return nil
}

// Names is the built-in layouts' names, sorted.
func Names() []string {
	s, err := bundled()
	if err != nil {
		return nil
	}
	return slices.Clone(s.names)
}

// Named is the built-in layout called name.
func Named(name string) (*File, bool) {
	s, err := bundled()
	if err != nil {
		return nil, false
	}
	f, ok := s.files[name]
	return f, ok
}

// Load parses every built-in layout and checks them together. It is called
// once, with the pack, so a broken one stops the office as it starts. The
// functions that read the layouts load them on first use whether or not it was
// called, and find none where they don't load.
func Load() error {
	_, err := bundled()
	return err
}

// Scene is the office of floor on v under the layout called name: today's office for "",
// and the built-in layout's for any other name. Where the layout doesn't fit v, or Build
// refuses it, the layout's fallback is tried, and its fallback in turn. False where none fits.
// A built-in layout lays out every floor alike, so only today's office reads floor.
// maxDesks caps the desks; nil seats every desk the office has.
func Scene(name string, v layout.Viewport, floor int, maxDesks *int) (*layout.Scene, bool) {
	if name == "" {
		return layout.Compute(v, maxDesks, layout.FloorSeed(floor))
	}
	s, err := bundled()
	if err != nil {
		return nil, false
	}
	return s.scene(name, v, maxDesks)
}

// scene is the office on v of the layout called name, or of the first of its
// fallbacks that has one there. Whatever stops a layout, a pane it doesn't fit
// or a floor that Build finds sealed, passes on to its fallback.
func (s set) scene(name string, v layout.Viewport, maxDesks *int) (*layout.Scene, bool) {
	for name != "" {
		f, ok := s.files[name]
		if !ok {
			return nil, false
		}
		if fl, err := f.Resolve(v, maxDesks); err == nil {
			if sc, err := layout.Build(fl); err == nil {
				return sc, true
			}
		}
		name = f.Fallback
	}
	return nil, false
}

// MinSize is the smallest viewport the layout called name lays out on, with no insets:
// layout.MinSize() for "", and for a file the smallest of its own and its fallbacks'.
// Where none of those is the smallest on both axes it is the least of them on each, a
// size under which none of them fits. It is the zero Size for a name no layout has.
func MinSize(name string) layout.Size {
	if name == "" {
		return layout.MinSize()
	}
	s, err := bundled()
	if err != nil {
		return layout.Size{}
	}
	return s.minSize(name)
}

// minSize is MinSize for a layout of s: the least, on each axis, of the panes
// that hold the smallest floors of name and of its fallbacks.
func (s set) minSize(name string) layout.Size {
	var least layout.Size
	for first := true; name != ""; first = false {
		f, ok := s.files[name]
		if !ok {
			break
		}
		pane := paneOf(f.MinSize())
		if first {
			least = pane
		} else {
			least = layout.Size{W: min(least.W, pane.W), H: min(least.H, pane.H)}
		}
		name = f.Fallback
	}
	return least
}

// paneOf is the smallest viewport with no insets whose floor box holds a floor
// of size box. The floor spans the pane's width, where the north wall has room
// for its door, and lies below the top margin, which is a share of the pane's
// height; so each side is found by trying the next pixel until it fits.
func paneOf(box layout.Size) layout.Size {
	w := max(box.W, 1)
	for ; w < maxSide; w++ {
		if b, ok := layout.FloorBox(layout.Full(w, maxSide)); ok && b.W >= box.W {
			break
		}
	}
	h := max(box.H, 1)
	for ; h < maxSide; h++ {
		if b, ok := layout.FloorBox(layout.Full(w, h)); ok && b.H >= box.H {
			break
		}
	}
	return layout.Size{W: w, H: h}
}
