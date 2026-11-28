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

// set is every built-in layout, by name.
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
// once, with the pack.
func Load() error {
	_, err := bundled()
	return err
}
