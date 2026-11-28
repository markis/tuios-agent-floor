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
	errNoExact      = errors.New("which is no layout")
	errExactLeaf    = errors.New("which is no leaf: an @exact drawing has no @exact or @fallback of its own")
	errExactLarge   = errors.New("is larger than the floor box it is named for")
	errOfficeName   = errors.New("the name office is taken: it gives each floor its variant's office file")
)

// set is every built-in layout, by name. Every fallback names one of them, and
// no fallbacks make a ring; every @exact names one of them that is a leaf and
// fits its floor box (load).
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
// together: none is called Office, every fallback names a layout, no fallbacks
// make a ring, and every @exact names a layout with no @exact or @fallback of
// its own whose smallest floor is no larger than the floor box it is named for.
// The files are parsed in name order, so the same broken one is reported first.
func load(files map[string]string) (set, error) {
	if _, ok := files[Office]; ok {
		return set{}, fmt.Errorf("layout %s: %w", Office, errOfficeName)
	}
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
	for _, name := range s.names {
		for _, e := range s.files[name].Exacts {
			if err := s.exactFault(e); err != nil {
				return set{}, fmt.Errorf("layout %s: %w", name, &LineError{Line: e.Line, Err: err})
			}
		}
	}
	return s, nil
}

// exactFault is what is wrong with e, an @exact line: the layout it names is
// none of s, or has an @exact or a @fallback of its own, or its smallest floor
// is larger than e's floor box.
func (s set) exactFault(e Exact) error {
	t := s.files[e.Layout]
	switch {
	case t == nil:
		return fmt.Errorf("@exact %dx%d names %q, %w", e.Size.W, e.Size.H, e.Layout, errNoExact)
	case len(t.Exacts) > 0 || t.Fallback != "":
		return fmt.Errorf("@exact %dx%d names %q, %w", e.Size.W, e.Size.H, e.Layout, errExactLeaf)
	}
	if least := t.MinSize(); least.W > e.Size.W || least.H > e.Size.H {
		return fmt.Errorf("@exact %dx%d names %q, whose smallest floor, %dx%d, %w", e.Size.W, e.Size.H, e.Layout, least.W, least.H, errExactLarge)
	}
	return nil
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

// Office is the name of the layout that gives each floor the office file of
// the variant layout.Compute gives it. It has no file of its own. It is the
// office where no layout is chosen, the name "" (Scene).
const Office = "office"

// officeFile is the head of the chain that draws floor's office under Office.
func officeFile(floor int) string { return "office-" + layout.VariantName(floor) }

// officeFiles is the head of each variant's chain, floors 0 to 4 in turn:
// every variant Compute gives a floor.
func officeFiles() []string {
	heads := make([]string, 5)
	for floor := range heads {
		heads[floor] = officeFile(floor)
	}
	return heads
}

// listed is the names Names gives: the office, and every layout that is not a
// part of another, a fallback or an @exact drawing. The parts are loadable
// but are not offices to choose.
func (s set) listed() []string {
	parts := map[string]bool{}
	for _, f := range s.files {
		if f.Fallback != "" {
			parts[f.Fallback] = true
		}
		for _, e := range f.Exacts {
			parts[e.Layout] = true
		}
	}
	names := []string{Office}
	for _, n := range s.names {
		if !parts[n] {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	return names
}

// Names is the layouts that can be chosen, sorted: "office", which is also the
// office where none is chosen, the five office files' heads, and the other
// built-in layouts. The numbered fallbacks and the exact drawings that make up an
// office are loadable (Named) but not listed.
func Names() []string {
	s, err := bundled()
	if err != nil {
		return nil
	}
	return s.listed()
}

// Named is the built-in layout file called name, any of them, listed or not.
// "office" has no file of its own, so it is none.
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

// Scene is the office of floor on v under the layout called name: the file of floor's
// variant for "office" and for "", which is no layout chosen, and the built-in layout's
// for any other name. Where v's floor box is one a layout's @exact line names, that
// drawing is tried first. Where the layout doesn't fit v, or Build refuses it, the
// layout's fallback is tried, and its fallback in turn. False where none fits. Any other
// built-in layout lays out every floor alike, so only "office" reads floor. maxDesks caps
// the desks; nil seats every desk the office has.
func Scene(name string, v layout.Viewport, floor int, maxDesks *int) (*layout.Scene, bool) {
	if name == "" || name == Office {
		name = officeFile(floor)
	}
	s, err := bundled()
	if err != nil {
		return nil, false
	}
	return s.scene(name, v, maxDesks)
}

// scene is the office on v of the layout called name, or of the first of its
// fallbacks that has one there; for each, where v's floor box is one its
// @exact lines name, that drawing's office first. Whatever stops a layout, a
// pane it doesn't fit or a floor that Build finds sealed, passes on: from an
// exact drawing to the layout's own, from the layout to its fallback.
func (s set) scene(name string, v layout.Viewport, maxDesks *int) (*layout.Scene, bool) {
	box, _ := layout.FloorBox(v)
	for name != "" {
		f, ok := s.files[name]
		if !ok {
			return nil, false
		}
		for _, e := range f.Exacts {
			if t := s.files[e.Layout]; t != nil && e.Size == (layout.Size{W: box.W, H: box.H}) {
				if sc, ok := built(t, v, maxDesks); ok {
					return sc, true
				}
			}
		}
		if sc, ok := built(f, v, maxDesks); ok {
			return sc, true
		}
		name = f.Fallback
	}
	return nil, false
}

// built is f's office on v; false where f doesn't resolve there or Build
// refuses its floor.
func built(f *File, v layout.Viewport, maxDesks *int) (*layout.Scene, bool) {
	fl, err := f.Resolve(v, maxDesks)
	if err != nil {
		return nil, false
	}
	sc, err := layout.Build(fl)
	return sc, err == nil
}

// MinSize is the smallest viewport the layout called name lays out on, with no insets:
// the smallest of the five office files' for "office" and for "", which is no layout
// chosen, and for a file the smallest of its own and its fallbacks'. Where none of those
// is the smallest on both axes it is the least of them on each, a size under which none
// of them fits. It is the zero Size for a name no layout has.
func MinSize(name string) layout.Size {
	s, err := bundled()
	if err != nil {
		return layout.Size{}
	}
	if name == "" || name == Office {
		return s.minSizeOf(officeFiles())
	}
	return s.minSize(name)
}

// minSizeOf is the least, on each axis, of the MinSize of the layouts called names.
func (s set) minSizeOf(names []string) layout.Size {
	var least layout.Size
	for i, name := range names {
		m := s.minSize(name)
		if i == 0 {
			least = m
		}
		least = layout.Size{W: min(least.W, m.W), H: min(least.H, m.H)}
	}
	return least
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
