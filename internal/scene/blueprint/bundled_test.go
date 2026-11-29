package blueprint

import (
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func TestEveryBuiltInLayoutLoads(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	// Against the office pack no file is set aside but the themes' own, which
	// name an entry only their theme's pack has (themesOwn): each other
	// parses, and its @exact drawings fit their floor boxes. A theme's own
	// loads against its theme's pack.
	s, err := bundled(worldtest.Office().Pack)
	if err != nil {
		t.Fatal(err)
	}
	texts, err := embedded()
	if err != nil {
		t.Fatal(err)
	}
	own, err := themesOwn()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := slices.Sorted(maps.Keys(s.aside)), slices.Sorted(maps.Keys(own)); !slices.Equal(got, want) {
		t.Errorf("the office pack sets aside %v; want the themes' own layouts, %v", got, want)
	}
	for name := range texts {
		pack := packOf(t, name)
		if _, ok := Named(pack, name); !ok {
			t.Errorf("Named(%s) is no layout of theme %s's pack: %v", name, pack.Theme(), Check(pack, name))
		}
	}
	if !slices.Contains(Names(), "open-floor") {
		t.Errorf("Names() = %v; want it to hold open-floor", Names())
	}
	if !slices.IsSorted(Names()) {
		t.Errorf("Names() = %v; want them sorted", Names())
	}
	f, ok := Named(worldtest.Office().Pack, "open-floor")
	if !ok || f.Name != "open-floor" {
		t.Errorf("Named(open-floor) = %v, %v; want that layout", f, ok)
	}
	if _, ok := Named(worldtest.Office().Pack, "no-such-layout"); ok {
		t.Error("Named(no-such-layout) found a layout")
	}
}

// layoutText is the smallest file that parses, called name and falling back to
// fallback where that is not empty.
func layoutText(t *testing.T, name, fallback string) string {
	t.Helper()
	text := strings.Replace(plainText(t), "@layout plain", "@layout "+name, 1)
	if fallback != "" {
		text = strings.Replace(text, "@lane lane", "@lane lane\n@fallback "+fallback, 1)
	}
	return text
}

func TestWhatIsWrongWithTheSetOfLayouts(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		want  []string
	}{
		"a fallback naming no layout": {
			map[string]string{"a": layoutText(t, "a", "nope")},
			[]string{"a", "nope"},
		},
		"a ring of two": {
			map[string]string{"a": layoutText(t, "a", "b"), "b": layoutText(t, "b", "a")},
			[]string{"ring", "a -> b -> a"},
		},
		"a ring that is entered from outside": {
			map[string]string{"a": layoutText(t, "a", "b"), "b": layoutText(t, "b", "c"), "c": layoutText(t, "c", "b")},
			[]string{"ring", "b -> c -> b"},
		},
		"a layout falling back to itself": {
			map[string]string{"a": layoutText(t, "a", "a")},
			[]string{"ring", "a -> a"},
		},
		"a file named office, the name that gives each floor its variant's file": {
			map[string]string{"office": layoutText(t, "office", "")},
			[]string{"office", "the name office is taken"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := load(tc.files, worldtest.Office().Pack)
			if err == nil {
				t.Fatal("load succeeded; want an error")
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
		})
	}
	t.Run("a chain of fallbacks loads", func(t *testing.T) {
		s, err := load(map[string]string{"a": layoutText(t, "a", "b"), "b": layoutText(t, "b", "")}, worldtest.Office().Pack)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if !slices.Equal(s.names, []string{"a", "b"}) {
			t.Errorf("names %v; want a, b", s.names)
		}
	})
}

// A file that does not parse is set aside alone: the set loads, the layouts
// whose chains hold it are refused with its line, and the others lay out.
func TestAFileThatDoesNotParseIsSetAsideAlone(t *testing.T) {
	s, err := load(map[string]string{
		"a": "@layout a\n@bogus\n",
		"b": layoutText(t, "b", ""),
		"c": layoutText(t, "c", "a"),
		"e": layoutText(t, "d", ""),
	}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load = %v; want the files that parse loaded", err)
	}
	for name, want := range map[string][]string{
		"a": {"layout a ", "unknown directive", "(line 2)"},
		"c": {"layout a ", "unknown directive", "(line 2)"},
		"e": {"layout e ", "is not the file's name"},
	} {
		err := s.check(name)
		for _, w := range want {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("check(%s) = %v; want it to say %q", name, err, w)
			}
		}
	}
	if err := s.check("b"); err != nil {
		t.Errorf("check(b) = %v; want nil", err)
	}
	if _, ok := s.scene("b", layout.Full(168, 116), nil); !ok {
		t.Error("b, which parses, lays out nothing")
	}
	if _, ok := s.scene("c", layout.Full(168, 116), nil); !ok {
		t.Error("c, which parses and falls back to a file set aside, lays out nothing where it fits")
	}
}

// builtInViewports is the sweep's panes and the three reference ones.
func builtInViewports() []layout.Viewport {
	var vs []layout.Viewport
	for w := 55; w <= 320; w += 7 {
		for h := 45; h <= 220; h += 11 {
			vs = append(vs, layout.Full(w, h))
		}
	}
	return append(vs, layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148))
}

func TestEveryBuiltInLayoutBuildsAtEverySize(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, name := range bundledNames(t) {
		f, pack := fileOf(t, name)
		least := f.MinSize()
		fits := 0
		for _, v := range builtInViewports() {
			box, ok := layout.FloorBoxIn(pack.Room(), v)
			if !ok {
				continue
			}
			fl, err := f.Resolve(v, nil)
			if box.W < least.W || box.H < least.H {
				if !errors.Is(err, errTooSmall) {
					t.Errorf("%s at %dx%d: Resolve = %v; want too small", name, v.Size.W, v.Size.H, err)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s at %dx%d: Resolve: %v", name, v.Size.W, v.Size.H, err)
				continue
			}
			if _, err := layout.Build(fl); err != nil {
				t.Errorf("%s at %dx%d: Build: %v", name, v.Size.W, v.Size.H, err)
				continue
			}
			fits++
		}
		if fits == 0 {
			t.Errorf("%s fits no pane in the sweep", name)
		}
	}
}

var updateOpenFloor = flag.Bool("update-open-floor", false, "rewrite testdata/open-floor.golden")

// openFloorGolden holds one SHA-256 of layout's digest of open-floor's office a
// line, for each of openFloorPanes.
const openFloorGolden = "testdata/open-floor.golden"

// openFloorPanes is the panes open-floor's office is pinned at: the three
// reference panes and a large one.
var openFloorPanes = []layout.Viewport{layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148), layout.Full(300, 200)}

// open-floor's office does not change while Build learns new abilities: a floor
// that uses none of them builds exactly as before.
func TestTheOpenFloorsOfficeIsPinned(t *testing.T) {
	lines := make([]string, 0, len(openFloorPanes))
	for _, v := range openFloorPanes {
		s, ok := Scene(worldtest.Office().Pack, "open-floor", v, 0, nil)
		if !ok {
			t.Fatalf("open-floor has no office at %dx%d", v.Size.W, v.Size.H)
		}
		lines = append(lines, fmt.Sprintf("%dx%d %x", v.Size.W, v.Size.H, sha256.Sum256([]byte(layouttest.Digest(s)))))
	}
	got := strings.Join(lines, "\n") + "\n"
	if *updateOpenFloor {
		if err := os.WriteFile(openFloorGolden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(openFloorGolden)
	if err != nil {
		t.Fatalf("no record %s (write it once with -update-open-floor): %v", openFloorGolden, err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(lines) {
		t.Fatalf("%s has %d lines; open-floor's panes give %d", openFloorGolden, len(want), len(lines))
	}
	for i, l := range lines {
		if l != want[i] {
			t.Errorf("open-floor's office has changed:\n got  %s\n want %s", l, want[i])
		}
	}
}

// openFloorAt is the open-floor layout built on a w by h pane.
func openFloorAt(t *testing.T, w, h int) *layout.Scene {
	t.Helper()
	f, ok := Named(worldtest.Office().Pack, "open-floor")
	if !ok {
		t.Fatal("no open-floor layout")
	}
	fl, err := f.Resolve(layout.Full(w, h), nil)
	if err != nil {
		t.Fatalf("Resolve at %dx%d: %v", w, h, err)
	}
	sc, err := layout.Build(fl)
	if err != nil {
		t.Fatalf("Build at %dx%d: %v", w, h, err)
	}
	return sc
}

func TestTheOpenFloorIsAnOffice(t *testing.T) {
	sc := openFloorAt(t, 168, 116)
	if len(sc.HomeDesks) < 8 {
		t.Errorf("%d desks at 168x116; want at least 8", len(sc.HomeDesks))
	}
	couch := map[int]int{}
	stops := map[string]bool{}
	for _, w := range sc.Waypoints {
		stops[w.Piece.Name] = true
		if w.Piece.Name == "couch_seat" && w.HasGroup {
			couch[w.Group]++
		}
	}
	if len(couch) != 1 {
		t.Errorf("couch seats join groups %v; want one group", couch)
	}
	for _, n := range couch {
		if n != 3 {
			t.Errorf("the couch group has %d seats; want 3", n)
		}
	}
	for _, want := range []string{"printer", "vending_machine", "pantry_counter_small", "snack_shelf"} {
		if !stops[want] {
			t.Errorf("no %s among the waypoints", want)
		}
	}
	if len(sc.WanderZones) != 3 {
		t.Errorf("%d wander zones; want 3", len(sc.WanderZones))
	}
	if len(sc.Lamps) == 0 {
		t.Error("no lamp")
	}
	if big := openFloorAt(t, 300, 200); len(big.HomeDesks) <= len(sc.HomeDesks) {
		t.Errorf("%d desks at 300x200, %d at 168x116; want more on the larger pane", len(big.HomeDesks), len(sc.HomeDesks))
	}
}

func TestTheOpenFloorFitsTheSmallestReferencePane(t *testing.T) {
	f, _ := Named(worldtest.Office().Pack, "open-floor")
	box, ok := layout.FloorBoxIn(worldtest.Office().Pack.Room(), layout.Full(100, 78))
	if least := f.MinSize(); !ok || least.W > box.W || least.H > box.H {
		t.Errorf("MinSize %v does not fit the floor box %v of a 100x78 pane", least, box)
	}
}

// sameOffice reports whether a and b have the same desks, waypoints and masks.
func sameOffice(a, b *layout.Scene) bool {
	return reflect.DeepEqual(a.HomeDesks, b.HomeDesks) && reflect.DeepEqual(a.Waypoints, b.Waypoints) &&
		reflect.DeepEqual(a.Walkable, b.Walkable) && reflect.DeepEqual(a.Reachable, b.Reachable)
}

// referencePanes is the three panes the reference images are drawn at, where
// floor 0 of office is today's office exactly.
var referencePanes = []layout.Viewport{layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148)}

// With no layout chosen the office is the layout office: each floor its
// variant's office file, laid out down to office's MinSize, and capped alike at
// the three reference panes (which the short sweep holds too) and at 20x12,
// which holds no office.
func TestTheEmptyNameIsTheOfficeLayout(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	same := func(v layout.Viewport, floor int, most *int) {
		t.Helper()
		got, ok := Scene(worldtest.Office().Pack, "", v, floor, most)
		want, wantOK := Scene(worldtest.Office().Pack, Office, v, floor, most)
		if ok != wantOK {
			t.Errorf("%dx%d floor %d, cap %s: Scene(\"\") ok %v; office's %v", v.Size.W, v.Size.H, floor, capText(most), ok, wantOK)
		} else if diffs := layout.Differences(got, want); diffs != nil {
			t.Errorf("%dx%d floor %d, cap %s: Scene(\"\") differs from office's in %d ways, the first %s",
				v.Size.W, v.Size.H, floor, capText(most), len(diffs), diffs[0].Part)
		}
	}
	none := layout.Full(20, 12)
	four := 4
	for floor := range 10 {
		for _, v := range append(layouttest.ShortPanes(), none) {
			same(v, floor, nil)
		}
		for _, v := range append(slices.Clone(referencePanes), none) {
			same(v, floor, &four)
		}
	}
	got, ok := MinSize(worldtest.Office().Pack, "")
	if want, _ := MinSize(worldtest.Office().Pack, Office); !ok || got != want || got.Size.W == 0 {
		t.Errorf("MinSize(\"\") = %v, %v; want office's %v", got, ok, want)
	}
}

// The switch takes no office away: wherever today's office laid out a floor,
// on the short sweep's panes, the office with no layout chosen lays one out.
func TestNoLayoutChosenStillBuildsWhereverTodaysOfficeDid(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, v := range layouttest.ShortPanes() {
		for floor := range 10 {
			if _, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor)); !ok {
				continue
			}
			if _, ok := Scene(worldtest.Office().Pack, "", v, floor, nil); !ok {
				t.Errorf("%dx%d floor %d: today's office lays out, the office with no layout chosen does not", v.Size.W, v.Size.H, floor)
			}
		}
	}
}

// The cap on desks reaches the office files with no layout chosen: a floor
// seats its first desks, as many as the cap allows, and at the reference panes
// as many as today's office seated under the same cap.
func TestNoLayoutChosenCapsTheDesksAsBefore(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, v := range referencePanes {
		for floor := range 10 {
			whole, ok := Scene(worldtest.Office().Pack, "", v, floor, nil)
			if !ok {
				t.Fatalf("%dx%d floor %d: no office", v.Size.W, v.Size.H, floor)
			}
			all := len(whole.HomeDesks)
			for _, most := range []int{1, 4, all, all + 5} {
				capped, ok := Scene(worldtest.Office().Pack, "", v, floor, &most)
				if !ok {
					t.Errorf("%dx%d floor %d, cap %d: no office", v.Size.W, v.Size.H, floor, most)
					continue
				}
				if want := whole.HomeDesks[:min(most, all)]; !slices.Equal(capped.HomeDesks, want) {
					t.Errorf("%dx%d floor %d, cap %d: desks %v; want the first %d of %v",
						v.Size.W, v.Size.H, floor, most, capped.HomeDesks, len(want), whole.HomeDesks)
				}
				today, ok := layout.Compute(worldtest.Office().Pack, v, &most, layout.FloorSeed(floor))
				if !ok || len(capped.HomeDesks) != len(today.HomeDesks) {
					t.Errorf("%dx%d floor %d, cap %d: %d desks; today's office seated %d",
						v.Size.W, v.Size.H, floor, most, len(capped.HomeDesks), len(today.HomeDesks))
				}
			}
		}
	}
}

func TestANamedLayoutIsItsFilesOffice(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	v := layout.Full(168, 116)
	ground, ok := Scene(worldtest.Office().Pack, "open-floor", v, 0, nil)
	if !ok {
		t.Fatal("open-floor does not lay out at 168x116")
	}
	if !sameOffice(ground, openFloorAt(t, 168, 116)) {
		t.Error("Scene(open-floor) is not the file's office")
	}
	if office, _ := Scene(worldtest.Office().Pack, "", v, 0, nil); sameOffice(ground, office) {
		t.Error("Scene(open-floor) is the office with no layout chosen")
	}
	if seventh, ok := Scene(worldtest.Office().Pack, "open-floor", v, 7, nil); !ok || !sameOffice(ground, seventh) {
		t.Error("floor 7 of open-floor is another office than floor 0")
	}
	two := 2
	if capped, ok := Scene(worldtest.Office().Pack, "open-floor", v, 0, &two); !ok || len(capped.HomeDesks) != 2 {
		t.Errorf("open-floor capped at 2 desks: ok %v", ok)
	}
	if _, ok := Scene(worldtest.Office().Pack, "nope", v, 0, nil); ok {
		t.Error("Scene(nope) lays out")
	}
	if _, ok := Scene(worldtest.Office().Pack, "open-floor", layout.Full(40, 30), 0, nil); ok {
		t.Error("open-floor lays out at 40x30")
	}
}

// openFloorText is the open-floor layout's text, called name.
func openFloorText(t *testing.T, name string) string {
	t.Helper()
	b, err := fs.ReadFile(assets.FS, "layouts/open-floor.layout")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Replace(string(b), "@layout open-floor", "@layout "+name, 1)
}

func TestALayoutThatDoesntFitFallsBack(t *testing.T) {
	s, err := load(map[string]string{"big": layoutText(t, "big", "small"), "small": openFloorText(t, "small")}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	big, small := s.files["big"].MinSize(), s.files["small"].MinSize()
	if small.W >= big.W || small.H > big.H {
		t.Fatalf("premise: small's floor %v is not narrower than big's %v", small, big)
	}
	built := func(name string, v layout.Viewport) *layout.Scene {
		t.Helper()
		fl, err := s.files[name].Resolve(v, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		sc, err := layout.Build(fl)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return sc
	}
	onlySmall := layout.Full(big.W-1, 140)
	if sc, ok := s.scene("big", onlySmall, nil); !ok || !sameOffice(sc, built("small", onlySmall)) {
		t.Errorf("big at %v, which only small fits: ok %v; want small's office", onlySmall.Size, ok)
	}
	both := layout.Full(168, 116)
	if sc, ok := s.scene("big", both, nil); !ok || !sameOffice(sc, built("big", both)) || sameOffice(sc, built("small", both)) {
		t.Errorf("big at %v, which it fits: ok %v; want its own office", both.Size, ok)
	}
	if _, ok := s.scene("big", layout.Full(small.W-1, 140), nil); ok {
		t.Error("big lays out where neither it nor its fallback fits")
	}
	if got, want := s.minSize("big"), s.minSize("small"); got != want {
		t.Errorf("minSize(big) = %v; want small's %v", got, want)
	}
}

// Where no layout of a chain is the smallest on both axes, its MinSize is the
// least of each: under it on either axis, none of them fits.
func TestTheMinSizeOfAChainIsTheLeastOnEachAxis(t *testing.T) {
	pack := worldtest.Office().Pack
	room := pack.Room()
	drawn := func(name, fallback string, w, h int) *File {
		return &File{Name: name, Fallback: fallback, Panels: []Panel{{Cols: make([]Mark, w), Rows: make([]Mark, h)}}}
	}
	s := set{pack: pack, names: []string{"tall", "wide"}, files: map[string]*File{
		"wide": drawn("wide", "tall", 150, 30),
		"tall": drawn("tall", "", 60, 80),
	}}
	wide, tall := s.minSize("wide"), s.minSize("tall")
	if tall != paneOf(room, layout.Size{W: 60, H: 80}) {
		t.Errorf("minSize(tall) = %v; want the pane of its own floor, %v", tall, paneOf(room, layout.Size{W: 60, H: 80}))
	}
	if want := (layout.Size{W: tall.W, H: paneOf(room, layout.Size{W: 150, H: 30}).H}); wide != want {
		t.Errorf("minSize(wide) = %v; want %v", wide, want)
	}
}

// The pane MinSize names is the smallest the layout lays out on: one pixel less
// on either axis, and it does not.
func TestALayoutsMinSizeIsTheSmallestPaneItLaysOutOn(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, name := range bundledNames(t) {
		f, pack := fileOf(t, name)
		if f.Fallback != "" {
			continue
		}
		pane, ok := MinSize(pack, name)
		if !ok {
			t.Errorf("MinSize(%s) is none", name)
		}
		least := pane.Size
		if _, ok := Scene(pack, name, pane, 0, nil); !ok {
			t.Errorf("%s does not lay out at its MinSize %v", name, least)
		}
		for _, short := range []layout.Size{{W: least.W - 1, H: least.H}, {W: least.W, H: least.H - 1}} {
			if _, ok := Scene(pack, name, layout.Full(short.W, short.H), 0, nil); ok {
				t.Errorf("%s lays out at %v, under its MinSize %v", name, short, least)
			}
		}
	}
	s, err := load(map[string]string{"plain": plainText(t)}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got, want := s.minSize("plain"), (layout.Size{W: 100, H: 71}); got != want {
		t.Errorf("minSize(plain) = %v; want %v", got, want)
	}
	if got, ok := MinSize(worldtest.Office().Pack, "nope"); ok || got != (layout.Viewport{}) {
		t.Errorf("MinSize(nope) = %v, %v; want none", got, ok)
	}
}

// A layout that resolves but whose floor Build refuses, here a lounge walled in
// with no door, passes on to its fallback; with none, it has no office.
func TestALayoutBuildRefusesFallsBack(t *testing.T) {
	sealed := strings.Replace(layoutText(t, "sealed", "small"),
		"@wall lounge east door 50", "@wall lounge east\n@wall lounge south", 1)
	if sealed == layoutText(t, "sealed", "small") {
		t.Fatal("premise: the sealing edit changed nothing")
	}
	s, err := load(map[string]string{"sealed": sealed, "small": openFloorText(t, "small")}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	v := layout.Full(168, 116)
	fl, err := s.files["sealed"].Resolve(v, nil)
	if err != nil {
		t.Fatalf("premise: sealed does not resolve at %v: %v", v.Size, err)
	}
	if _, err = layout.Build(fl); err == nil {
		t.Fatal("premise: Build accepts the sealed floor")
	}
	fl, err = s.files["small"].Resolve(v, nil)
	if err != nil {
		t.Fatalf("small: %v", err)
	}
	want, err := layout.Build(fl)
	if err != nil {
		t.Fatalf("small: %v", err)
	}
	if got, ok := s.scene("sealed", v, nil); !ok || !sameOffice(got, want) {
		t.Errorf("sealed at %v: ok %v; want small's office", v.Size, ok)
	}

	bare := strings.Replace(sealed, "@fallback small\n", "", 1)
	if bare == sealed {
		t.Fatal("premise: no @fallback line to drop")
	}
	s, err = load(map[string]string{"sealed": bare}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if _, ok := s.scene("sealed", v, nil); ok {
		t.Error("sealed with no fallback lays out")
	}
}

// A layout with a fallback lays out at its MinSize. That holds where the
// fallback is smaller on both axes, as here; a chain whose layouts cross, one
// narrower and the other shorter, has a MinSize no layout of it fits, and would
// fail this by design.
func TestAChainsMinSizeLaysOut(t *testing.T) {
	s, err := load(map[string]string{"big": layoutText(t, "big", "small"), "small": openFloorText(t, "small")}, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	big, small := s.files["big"].MinSize(), s.files["small"].MinSize()
	if small.W >= big.W || small.H >= big.H {
		t.Fatalf("premise: small's floor %v is not smaller than big's %v on both axes", small, big)
	}
	for _, name := range []string{"big", "small"} {
		least := s.minSize(name)
		if _, ok := s.scene(name, layout.Full(least.W, least.H), nil); !ok {
			t.Errorf("%s does not lay out at its MinSize %v", name, least)
		}
	}
	if got, want := s.minSize("big"), s.minSize("small"); got != want {
		t.Errorf("minSize(big) = %v; want small's %v", got, want)
	}
}

// leastPane is the size of MinSize(worldtest.Office().Pack, name), failing t where it
// has none.
func leastPane(t *testing.T, name string) layout.Size {
	t.Helper()
	v, ok := MinSize(worldtest.Office().Pack, name)
	if !ok {
		t.Fatalf("MinSize(%q) is none", name)
	}
	return v.Size
}

// bundledNames is every built-in layout file, the parts of an office too, which
// Names leaves out.
func bundledNames(t *testing.T) []string {
	t.Helper()
	s, err := bundled(worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return s.names
}

// themes is every built-in theme but the office, which worldtest holds, in
// world.Names' order: loaded once, as the program loads a theme once.
var themes = sync.OnceValues(func() ([]*world.World, error) {
	var out []*world.World
	for _, name := range world.Names() {
		if name == worldtest.Office().Name {
			continue
		}
		w, err := world.Load(name)
		if err != nil {
			return nil, fmt.Errorf("theme %s: %w", name, err)
		}
		out = append(out, w)
	}
	return out, nil
})

// allPacks is the office theme's pack, then every other built-in theme's.
func allPacks(t *testing.T) []*art.Pack {
	t.Helper()
	ws, err := themes()
	if err != nil {
		t.Fatal(err)
	}
	packs := make([]*art.Pack, 0, 1+len(ws))
	packs = append(packs, worldtest.Office().Pack)
	for _, w := range ws {
		packs = append(packs, w.Pack)
	}
	return packs
}

// themesOwn is each built-in layout that is a theme's own, by name, with that
// theme's pack: a file of the chain of a theme's layout, read with the theme's
// pack, that names a catalog entry the office theme's pack lacks. The office's
// pack sets exactly these aside (TestEveryBuiltInLayoutLoads). A file of a
// theme's chain that names only the office's entries, as the study room's
// three do, is not its own: the office lays it out, and it is checked against
// the office's pack like any other layout. Read once.
var themesOwn = sync.OnceValues(func() (map[string]*art.Pack, error) {
	ws, err := themes()
	if err != nil {
		return nil, err
	}
	office := worldtest.Office().Pack.Catalog()
	own := map[string]*art.Pack{}
	for _, w := range ws {
		chain, err := chainOf(w.Pack, w.Layout)
		if err != nil {
			return nil, fmt.Errorf("theme %s: %w", w.Name, err)
		}
		for _, f := range chain {
			for _, m := range f.Legend {
				if m.Entry != nil && office[m.Entry.Name] == nil {
					own[f.Name] = w.Pack
				}
			}
		}
	}
	return own, nil
})

// chainOf is the files the layout called name tries, read with pack: the
// layout, the drawings its @exact lines name and its fallback, then theirs;
// "" and "office" are the five office files. An error where one does not lay
// out with pack.
func chainOf(pack *art.Pack, name string) ([]*File, error) {
	todo := []string{name}
	if name == "" || name == Office {
		todo = officeFiles()
	}
	var out []*File
	seen := map[string]bool{}
	for len(todo) > 0 {
		n := todo[0]
		todo = todo[1:]
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		f, ok := Named(pack, n)
		if !ok {
			return nil, fmt.Errorf("layout %s does not lay out with its theme's pack: %w", n, Check(pack, n))
		}
		out = append(out, f)
		for _, e := range f.Exacts {
			todo = append(todo, e.Layout)
		}
		todo = append(todo, f.Fallback)
	}
	return out, nil
}

// packOf is the pack the built-in layout called name is checked against
// wherever a test sweeps every layout file: its theme's, for a theme's own
// (themesOwn), and the office theme's for every other, which the office lays
// out. "" and "office" are the office's.
func packOf(t *testing.T, name string) *art.Pack {
	t.Helper()
	own, err := themesOwn()
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := own[name]; ok {
		return p
	}
	return worldtest.Office().Pack
}

// fileOf is the built-in layout file called name, read with packOf's pack,
// and that pack; it fails t where the file does not lay out with that pack.
func fileOf(t *testing.T, name string) (*File, *art.Pack) {
	t.Helper()
	pack := packOf(t, name)
	f, ok := Named(pack, name)
	if !ok {
		t.Fatalf("layout %s does not lay out with theme %s's pack: %v", name, pack.Theme(), Check(pack, name))
	}
	return f, pack
}

// aligned is the alignment each catalog ground word names: where a footprint
// sits inside its art's box on one axis.
var aligned = map[string]layout.GroundAlign{"start": layout.GroundStart, "center": layout.GroundCenter, "end": layout.GroundEnd}

// standing is a fixture of an office that stands on ground: its catalog entry
// and its footprint.
type standing struct {
	entry  string
	ground layout.Bounds
}

// groundsOf is each fixture of s that stands on ground, in fixture order: a desk
// or a piece on the floor or the wall whose catalog entry has a footprint, the
// footprint placed in its art's box as the walkable mask places it. A piece on
// the band, whose art ends above the wall's last row, stands on no floor.
func groundsOf(s *layout.Scene) []standing {
	var out []standing
	fixtures := s.Fixtures()
	for i := range fixtures {
		f := &fixtures[i]
		e := s.Pack().Catalog()[f.Furniture]
		if e == nil || !e.HasFootprint || f.Visual.Bottom() < s.TopMargin {
			continue
		}
		g := layout.Bounds{
			X: f.Visual.X + aligned[e.GroundX].Offset(f.Visual.W, e.Footprint.X),
			Y: f.Visual.Y + aligned[e.GroundY].Offset(f.Visual.H, e.Footprint.Y),
			W: e.Footprint.X, H: e.Footprint.Y,
		}
		out = append(out, standing{e.Name, g})
	}
	return out
}

// sharedGround is each pair of fixtures of s whose footprints overlap, as
// "entry footprint and entry footprint".
func sharedGround(s *layout.Scene) []string {
	grounds := groundsOf(s)
	var out []string
	for i, a := range grounds {
		for _, b := range grounds[i+1:] {
			if a.ground.Overlaps(b.ground) {
				out = append(out, fmt.Sprintf("%s %v and %s %v", a.entry, a.ground, b.entry, b.ground))
			}
		}
	}
	return out
}

// On a 69x68 terminal, which paints a 69x134 floor (its footer row off, two
// pixels a cell), floor 0's file puts a succulent at rank 1 on the printer's
// footprint. The succulent gives way, and the printer stays.
func TestAnOptionalPieceGivesWayToThePrinterItWouldStandOn(t *testing.T) {
	v := layout.Full(69, 134)
	s, ok := Scene(worldtest.Office().Pack, Office, v, 0, nil)
	if !ok {
		t.Fatalf("no office at %v floor 0", v.Size)
	}
	if shared := sharedGround(s); len(shared) > 0 {
		t.Errorf("at %v floor 0, %d pairs of pieces share ground: %v", v.Size, len(shared), shared)
	}
	printers := 0
	for _, g := range groundsOf(s) {
		if g.entry == "printer" {
			printers++
		}
	}
	if printers != 1 {
		t.Errorf("at %v floor 0, %d printers; want the file's one", v.Size, printers)
	}
}

// No two pieces of any built-in layout share ground, on floors 0 to 4 of the
// short sweep: where a file draws an optional piece on another's footprint,
// Build drops it, and no file draws two pieces with no rank on one ground. The
// office reads the floor; the other layouts lay out every floor alike, so
// floor 0 is all of them. A theme's own layout is laid out with its theme's
// pack (packOf).
func TestNoTwoPiecesOfABuiltInLayoutShareGround(t *testing.T) {
	built := 0
	for _, name := range Names() {
		pack := packOf(t, name)
		if err := Check(pack, name); err != nil {
			t.Errorf("%s does not lay out with theme %s's pack: %v", name, pack.Theme(), err)
			continue
		}
		floors := 1
		if name == Office {
			floors = 5
		}
		for _, v := range layouttest.ShortPanes() {
			for floor := range floors {
				s, ok := Scene(pack, name, v, floor, nil)
				if !ok {
					continue
				}
				built++
				if shared := sharedGround(s); len(shared) > 0 {
					t.Errorf("%s at %v, insets %v, floor %d: %d pairs share ground, the first %s",
						name, v.Size, v.Insets, floor, len(shared), shared[0])
				}
			}
		}
	}
	if built == 0 {
		t.Fatal("no layout built on the short sweep")
	}
}
