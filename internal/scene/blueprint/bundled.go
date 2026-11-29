package blueprint

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)

// The layouts built into the binary: assets/layouts/*.layout, each named for
// its file.

const (
	layoutsDir = "layouts"
	layoutExt  = ".layout"
)

// What can be wrong with the built-in layouts as a set, and with a layout
// chosen for a theme.
var (
	errNoFallback   = errors.New("its fallback is no layout")
	errFallbackRing = errors.New("layouts fall back in a ring")
	errNoExact      = errors.New("which is no layout")
	errExactLeaf    = errors.New("which is no leaf: an @exact drawing has no @exact or @fallback of its own")
	errExactLarge   = errors.New("is larger than the floor box it is named for")
	errOfficeName   = errors.New("the name office is taken: it gives each floor its variant's office file")
	errNoSuchLayout = errors.New("is no built-in layout")
	errThemeLacks   = errors.New("has no entry for")
	errCache        = errors.New("the cache of parsed layouts holds what is no parse")
)

// set is every built-in layout, parsed against one pack, by name. Every
// fallback names one of them, and no fallbacks make a ring; every @exact names
// one of them that is a leaf (load). A layout that fails against the pack is
// set aside, in aside, not files: one that names an entry the pack's catalog
// lacks, that does not parse against the pack in any other way (the room, and
// its entries' traits and seats, are the theme's), or one of whose @exact
// drawings is larger, in the pack's room, than the floor box it is named for.
// A fallback or an @exact may name it, and a layout whose chain holds it lays
// out nothing with that pack (Check); the others lay out as they would.
type set struct {
	pack  *art.Pack // the pack they are parsed against, in whose room they lay out
	names []string  // sorted
	files map[string]*File
	// aside is, for each layout set aside, by its name, what Check says of it:
	// the layout, and the entry the pack lacks or the fault and its line.
	aside map[string]error
}

// has reports whether name is a layout of s, whether or not it lays out with
// s's pack.
func (s set) has(name string) bool {
	return s.files[name] != nil || s.aside[name] != nil
}

// asideError is what Check says of the layout called name, set aside because
// err, its fault against the pack of theme, keeps it from laying out.
func asideError(name, theme string, err error) error {
	if lack, ok := errors.AsType[*lackError](err); ok {
		return fmt.Errorf("layout %s uses piece %s, which theme %s %w", name, lack.entry, theme, errThemeLacks)
	}
	return fmt.Errorf("layout %s does not lay out with theme %s: %w", name, theme, err)
}

// sets is the built-in layouts parsed against each pack they have been asked
// of, keyed by the pack's pointer: a func() (set, error) that parses them the
// first time it is called, once, whichever goroutines call it.
var sets sync.Map

// setLoads counts the times the built-in layouts have been parsed, which the
// tests read.
var setLoads atomic.Int64

// bundled is the built-in layouts parsed against pack, parsed the first time
// they are asked of it.
func bundled(pack *art.Pack) (set, error) {
	if pack == nil {
		return set{}, errNoPack
	}
	v, ok := sets.Load(pack)
	if !ok {
		v, _ = sets.LoadOrStore(pack, sync.OnceValues(func() (set, error) { return loadBundled(pack) }))
	}
	parsed, isParse := v.(func() (set, error))
	if !isParse {
		return set{}, errCache // never: sets holds nothing else
	}
	return parsed()
}

// loadBundled reads the built-in layouts and parses them against pack.
func loadBundled(pack *art.Pack) (set, error) {
	setLoads.Add(1)
	texts, err := embedded()
	if err != nil {
		return set{}, err
	}
	return load(texts, pack)
}

// embedded is the text of every built-in layout, by its name.
func embedded() (map[string]string, error) {
	entries, err := fs.ReadDir(assets.FS, layoutsDir)
	if err != nil {
		return nil, fmt.Errorf("reading the embedded layouts: %w", err)
	}
	texts := make(map[string]string, len(entries))
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), layoutExt)
		if !ok {
			continue
		}
		b, err := fs.ReadFile(assets.FS, layoutsDir+"/"+e.Name())
		if err != nil {
			return nil, fmt.Errorf("reading the embedded layout %s: %w", name, err)
		}
		texts[name] = string(b)
	}
	return texts, nil
}

// load parses files, each layout's text by its name, against pack, and checks
// the layouts together: none is called Office, every fallback names a layout,
// no fallbacks make a ring, and every @exact names a layout with no @exact or
// @fallback of its own. Those are faults of the set, whatever the pack, and
// load fails on the first. A file that fails against pack is no error here: it
// is set aside, with its fault, for Check to refuse the layouts whose chains
// hold it, and the layouts that fall back to it or name it in an @exact are not
// checked against it. A file fails against pack where it does not parse with
// pack, unread past its first fault, or where an @exact of its names a drawing
// whose smallest floor, in pack's room, is larger than the floor box the line
// names. The files are parsed in name order, so the same broken one is reported
// first.
func load(files map[string]string, pack *art.Pack) (set, error) {
	if _, ok := files[Office]; ok {
		return set{}, fmt.Errorf("layout %s: %w", Office, errOfficeName)
	}
	s := set{pack: pack, names: slices.Sorted(maps.Keys(files)), files: make(map[string]*File, len(files)), aside: map[string]error{}}
	for _, name := range s.names {
		f, err := parse(name, files[name], pack)
		if err != nil {
			s.aside[name] = asideError(name, pack.Theme(), err)
			continue
		}
		s.files[name] = f
	}
	for _, name := range s.names {
		if f := s.files[name]; f != nil && f.Fallback != "" && !s.has(f.Fallback) {
			return set{}, fmt.Errorf("layout %s: %q: %w", name, f.Fallback, errNoFallback)
		}
	}
	for _, name := range s.names {
		if ring := s.ringFrom(name); ring != nil {
			return set{}, fmt.Errorf("%w: %s", errFallbackRing, strings.Join(ring, " -> "))
		}
	}
	if err := s.checkExacts(); err != nil {
		return set{}, err
	}
	return s, nil
}

// checkExacts checks every @exact line of s's files: an error where one names
// no layout or no leaf, and a file one of whose lines names a drawing larger
// than its floor box, in the pack's room, set aside. Each file is checked
// against the others as parsed, and only then are those set aside, so none is
// checked against a file another check set aside.
func (s set) checkExacts() error {
	tooLarge := map[string]error{}
	for _, name := range s.names {
		f := s.files[name]
		if f == nil {
			continue
		}
		for _, e := range f.Exacts {
			err := s.exactFault(e)
			switch {
			case errors.Is(err, errExactLarge):
				if tooLarge[name] == nil {
					tooLarge[name] = asideError(name, s.pack.Theme(), &LineError{Line: e.Line, Err: err})
				}
			case err != nil:
				return fmt.Errorf("layout %s: %w", name, &LineError{Line: e.Line, Err: err})
			}
		}
	}
	for name, err := range tooLarge {
		delete(s.files, name)
		s.aside[name] = err
	}
	return nil
}

// exactFault is what is wrong with e, an @exact line: the layout it names is
// none of s, or has an @exact or a @fallback of its own, or its smallest floor
// is larger than e's floor box (errExactLarge, a fault against s's pack).
func (s set) exactFault(e Exact) error {
	t := s.files[e.Layout]
	switch {
	case t == nil && s.has(e.Layout):
		return nil // it is set aside: Check refuses it, and Scene passes it by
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
// where it closes round to where it closes again (b, c, b), or nil. A layout
// set aside ends the chain: its fallback is not read.
func (s set) ringFrom(name string) []string {
	var path []string
	for name != "" {
		if i := slices.Index(path, name); i >= 0 {
			return append(path[i:], name)
		}
		path = append(path, name)
		f := s.files[name]
		if f == nil {
			return nil
		}
		name = f.Fallback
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

// Names is the layouts that can be chosen, sorted: "office", which is also the
// office where none is chosen, the five office files' heads, and the other
// built-in layouts. The numbered fallbacks and the exact drawings that make up
// an office are loadable (Named) but not listed. It needs no pack and parses no
// layout: of each file it reads only the directives that name another layout,
// its @fallback and @exact lines, so the flags' usage and the config's check
// parse nothing, and a layout that does not load is listed.
func Names() []string { return slices.Clone(listedNames()) }

// listedNames is Names, read once.
var listedNames = sync.OnceValue(func() []string {
	texts, err := embedded()
	if err != nil {
		return nil
	}
	parts := map[string]bool{}
	for _, text := range texts {
		for _, n := range namedBy(text) {
			parts[n] = true
		}
	}
	return listed(slices.Sorted(maps.Keys(texts)), parts)
})

// namedBy is the layouts that text, a layout file's, names in its @fallback
// and @exact lines, each line read as Parse reads a directive: what comes before
// a '#', where it starts with '@'. A line that is not one of those two, given
// what they take, names none.
func namedBy(text string) []string {
	var named []string
	for line := range strings.Lines(strings.TrimPrefix(text, "\ufeff")) {
		content, _, _ := strings.Cut(line, "#")
		if !strings.HasPrefix(content, "@") {
			continue
		}
		switch fields := strings.Fields(content); {
		case fields[0] == dirFallback && len(fields) == 2:
			named = append(named, fields[1])
		case fields[0] == dirExact && len(fields) == 3:
			named = append(named, fields[2])
		}
	}
	return named
}

// listed is the names Names gives of the layouts called files: the office, and
// every one that is not one of parts, a part of another, its fallback or an
// @exact drawing. The parts are loadable but are not offices to choose.
func listed(files []string, parts map[string]bool) []string {
	out := []string{Office}
	for _, n := range files {
		if !parts[n] {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// Named is the built-in layout file called name, any of them, listed or not,
// parsed against pack: its entries are pack's. "office" has no file of its own,
// so it is none, and so is a layout set aside against pack (Check).
func Named(pack *art.Pack, name string) (*File, bool) {
	s, err := bundled(pack)
	if err != nil {
		return nil, false
	}
	f, ok := s.files[name]
	return f, ok
}

// Load parses every built-in layout against pack and checks them together,
// once for each pack: an error where the set is broken, whatever the pack, as
// where a fallback names no layout. A layout that fails against pack, naming an
// entry it lacks or not parsing in its room or with its entries, is set aside
// and is no error of Load's, as the others lay out without it (Check). The
// functions that read the layouts load them on first use whether or not it was
// called, and find none where they don't load.
func Load(pack *art.Pack) error {
	_, err := bundled(pack)
	return err
}

// Check is what keeps the layout called name from laying out with pack, the
// pack of the theme in use, or nil: the built-in layouts don't load as a set;
// name is no built-in layout; a file of name's, or of the drawings and the
// fallbacks it tries, was set aside against pack, the first such file with its
// fault (a piece pack's catalog lacks, or what does not parse with pack, and
// its line); or the catalog lacks a furniture kind's entry, which every office
// is built with. A file set aside in another layout's chain is no fault of
// name's. "" and "office" are the five office files'. The office checks the
// layout it is given as it starts, so a layout of pieces the theme has none of,
// or that doesn't suit the theme's room, is refused then, with the file and the
// theme named, and no frame meets it.
func Check(pack *art.Pack, name string) error {
	s, err := bundled(pack)
	if err != nil {
		return fmt.Errorf("loading the built-in layouts: %w", err)
	}
	return s.check(name)
}

// check is Check of the layouts of s, against s's pack.
func (s set) check(name string) error {
	heads := []string{name}
	if name == "" || name == Office {
		heads = officeFiles()
	}
	for _, head := range heads {
		if !s.has(head) {
			return fmt.Errorf("layout %q %w", name, errNoSuchLayout)
		}
		if err := s.asideIn(head); err != nil {
			return err
		}
	}
	if entry, ok := layout.LackedEntry(s.pack); ok {
		return fmt.Errorf("theme %s %w %s, a furniture kind: an office is built with every kind's entry, "+
			"whether its layout places the piece or not", s.pack.Theme(), errThemeLacks, entry)
	}
	return nil
}

// asideIn is what Check says of the first layout of name's chain that was set
// aside, where there is one. The chain is the layout, the drawings its @exact
// lines name, then its fallback, and so on.
func (s set) asideIn(name string) error {
	for name != "" {
		if err := s.aside[name]; err != nil {
			return err
		}
		f := s.files[name]
		if f == nil {
			return nil
		}
		for _, e := range f.Exacts {
			if err := s.aside[e.Layout]; err != nil {
				return err
			}
		}
		name = f.Fallback
	}
	return nil
}

// Scene is the office of floor on v under the layout called name, parsed
// against pack, the pack of the theme in use, whose entries the office's are:
// the file of floor's variant for "office" and for "", which is no layout
// chosen, and the built-in layout's for any other name. Where v's floor box is
// one a layout's @exact line names, that drawing is tried first. Where the
// layout doesn't fit v, or Build refuses it, the layout's fallback is tried, and
// its fallback in turn; a drawing set aside against pack is passed by. False
// where none fits before the chain reaches a layout set aside against pack,
// which ends it (Check refuses a layout whose chain holds one). Any other
// built-in layout lays out every
// floor alike, so only "office" reads floor. maxDesks caps the desks; nil seats
// every desk the office has.
func Scene(pack *art.Pack, name string, v layout.Viewport, floor int, maxDesks *int) (*layout.Scene, bool) {
	if name == "" || name == Office {
		name = officeFile(floor)
	}
	s, err := bundled(pack)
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
	box, _ := layout.FloorBoxIn(s.pack.Room(), v)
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

// MinSize is the smallest viewport the layout called name lays out on with
// pack, with no insets: the smallest of the five office files' for "office" and
// for "", which is no layout chosen, and for a file the smallest of its own and
// its fallbacks'. Where none of those is the smallest on both axes it is the
// least of them on each, a size under which none of them fits. False for a name
// no layout has, for a layout set aside against pack, and where pack lacks a
// furniture kind's entry, as no office is built with it at any size (Check).
func MinSize(pack *art.Pack, name string) (layout.Viewport, bool) {
	s, err := bundled(pack)
	if err != nil {
		return layout.Viewport{}, false
	}
	if _, lacked := layout.LackedEntry(pack); lacked {
		return layout.Viewport{}, false
	}
	heads := []string{name}
	if name == "" || name == Office {
		heads = officeFiles()
	}
	for _, head := range heads {
		if s.files[head] == nil {
			return layout.Viewport{}, false
		}
	}
	least := s.minSizeOf(heads)
	return layout.Full(least.W, least.H), true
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
// that hold the smallest floors of name and of its fallbacks, as far as one
// set aside against the pack. It is the zero Size where name is none of s's
// files.
func (s set) minSize(name string) layout.Size {
	var least layout.Size
	for first := true; name != ""; first = false {
		f, ok := s.files[name]
		if !ok {
			break
		}
		pane := paneOf(s.pack.Room(), f.MinSize())
		if first {
			least = pane
		} else {
			least = layout.Size{W: min(least.W, pane.W), H: min(least.H, pane.H)}
		}
		name = f.Fallback
	}
	return least
}

// paneOf is the smallest viewport with no insets whose floor box in room holds
// a floor of size box. The floor spans the pane's width, where the north wall
// has room for its door, and lies below the top margin, which is a share of the
// pane's height; so each side is found by trying the next pixel until it fits.
func paneOf(room *art.Room, box layout.Size) layout.Size {
	w := max(box.W, 1)
	for ; w < maxSide; w++ {
		if b, ok := layout.FloorBoxIn(room, layout.Full(w, maxSide)); ok && b.W >= box.W {
			break
		}
	}
	h := max(box.H, 1)
	for ; h < maxSide; h++ {
		if b, ok := layout.FloorBoxIn(room, layout.Full(w, h)); ok && b.H >= box.H {
			break
		}
	}
	return layout.Size{W: w, H: h}
}
