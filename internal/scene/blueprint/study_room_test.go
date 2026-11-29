package blueprint

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// studyRoomChain is study-room and its fallbacks, in the order the office
// tries them.
var studyRoomChain = []string{"study-room", "study-room-2", "study-room-3"}

// The study room is a layout to choose; its fallbacks are loadable parts of it,
// not listed.
func TestTheStudyRoomIsListedAndItsFallbacksAreNot(t *testing.T) {
	if err := Load(worldtest.Office().Pack); err != nil {
		t.Fatalf("Load: %v", err)
	}
	names := Names()
	if !slices.Contains(names, "study-room") {
		t.Errorf("Names() = %v; want it to hold study-room", names)
	}
	for i, name := range studyRoomChain {
		f, ok := Named(worldtest.Office().Pack, name)
		if !ok {
			t.Fatalf("Named(%s) found no layout", name)
		}
		if i > 0 && slices.Contains(names, name) {
			t.Errorf("Names() lists %s, a fallback of study-room", name)
		}
		next := ""
		if i+1 < len(studyRoomChain) {
			next = studyRoomChain[i+1]
		}
		if f.Fallback != next {
			t.Errorf("%s falls back to %q; want %q", name, f.Fallback, next)
		}
	}
}

// The study room lays out at every pane of the short sweep whose floor holds
// the smallest floor of its chain, on floors 0 to 4 alike, and on none whose
// floor doesn't. Agents can reach every seat wherever it lays out: Build, which
// Scene runs, refuses a floor where a desk's seat is cut off from the elevator.
func TestTheStudyRoomBuildsAtEveryShortPane(t *testing.T) {
	least, _ := Named(worldtest.Office().Pack, studyRoomChain[len(studyRoomChain)-1])
	floor := least.MinSize()
	laidOut := 0
	for _, v := range layouttest.ShortPanes() {
		box, ok := layout.FloorBoxIn(worldtest.Office().Pack.Room(), v)
		fits := ok && box.W >= floor.W && box.H >= floor.H
		for f := range 5 {
			sc, ok := Scene(worldtest.Office().Pack, "study-room", v, f, nil)
			switch {
			case fits && !ok:
				t.Errorf("study-room at %v, insets %v, floor %d: no office", v.Size, v.Insets, f)
			case !fits && ok:
				t.Errorf("study-room at %v, insets %v, floor %d: an office on a floor %v under %v", v.Size, v.Insets, f, box, floor)
			case ok && len(sc.HomeDesks) < 4:
				t.Errorf("study-room at %v, floor %d: %d desks; want a pair of facing pairs at least", v.Size, f, len(sc.HomeDesks))
			case ok:
				laidOut++
			}
		}
	}
	if laidOut == 0 {
		t.Fatal("study-room laid out on no pane of the short sweep")
	}
}

// Every desk of each file of the chain faces as it is drawn wherever the file
// lays out over the short sweep: a north desk, its sitter's back to us across
// the table, is never turned south because its seat has no way in. Every stop
// has a way in too.
func TestTheStudyRoomsSeatsFaceAsDrawn(t *testing.T) {
	checkSeatsFaceAsDrawn(t, worldtest.Office().Pack, studyRoomChain)
}

// checkSeatsFaceAsDrawn is that every desk of each file of chain, read with
// pack, faces as it is drawn wherever the file lays out over the short sweep,
// and that every stop has a way in (TestTheStudyRoomsSeatsFaceAsDrawn). It
// fails t for a file that lays out on no pane of the sweep, which would check
// nothing there.
func checkSeatsFaceAsDrawn(t *testing.T, pack *art.Pack, chain []string) {
	t.Helper()
	for _, name := range chain {
		f, ok := Named(pack, name)
		if !ok {
			t.Fatalf("layout %s does not lay out with theme %s's pack: %v", name, pack.Theme(), Check(pack, name))
		}
		least := f.MinSize()
		built := 0
		for _, v := range layouttest.ShortPanes() {
			if box, ok := layout.FloorBoxIn(pack.Room(), v); !ok || box.W < least.W || box.H < least.H {
				continue
			}
			fl, err := f.Resolve(v, nil)
			if err != nil {
				t.Errorf("%s at %v: Resolve: %v", name, v.Size, err)
				continue
			}
			sc, err := layout.Build(fl)
			if err != nil {
				t.Errorf("%s at %v: Build: %v", name, v.Size, err)
				continue
			}
			built++
			for i, d := range sc.HomeDesks {
				if d.Facing != fl.Desks[i].Facing {
					t.Errorf("%s at %v: desk %d at %v faces %d; drawn %d", name, v.Size, i, d.At, d.Facing, fl.Desks[i].Facing)
				}
			}
			for i := range sc.Waypoints {
				w := &sc.Waypoints[i]
				if a := sc.Approach(w, w.Pos); a == w.Pos || !sc.Reachable.Reaches(a) {
					t.Errorf("%s at %v: the %s at %v has no way in", name, v.Size, w.Piece.Name, w.Pos)
				}
			}
		}
		if built == 0 {
			t.Errorf("%s laid out on no pane of the short sweep", name)
		}
	}
}

// The study room seats at least the desks it was drawn for at the three
// reference panes: two pairs of facing pairs at 100x78, four at 168x116, and
// five and a half at 226x148.
func TestTheStudyRoomSeatsItsDesksAtTheReferencePanes(t *testing.T) {
	for _, c := range []struct {
		w, h, desks int
	}{{100, 78, 8}, {168, 116, 16}, {226, 148, 22}} {
		sc, ok := Scene(worldtest.Office().Pack, "study-room", layout.Full(c.w, c.h), 0, nil)
		if !ok {
			t.Errorf("study-room at %dx%d: no office", c.w, c.h)
			continue
		}
		if got := len(sc.HomeDesks); got < c.desks {
			t.Errorf("study-room at %dx%d: %d desks; want at least %d", c.w, c.h, got, c.desks)
		}
	}
}

// Every catalog entry drawn from [sprites] art, which only a layout file places,
// is placed by some built-in layout: none is a stray, in the office's catalog
// or any other built-in theme's. A theme's own layout is read against its
// theme's pack (packOf).
func TestEverySpritesEntryIsPlacedByABuiltInLayout(t *testing.T) {
	placed := map[string]bool{}
	for _, name := range bundledNames(t) {
		f, _ := fileOf(t, name)
		for _, m := range f.Legend {
			if m.Entry != nil {
				placed[m.Entry.Name] = true
			}
		}
	}
	for _, pack := range allPacks(t) {
		for name, e := range pack.Catalog() {
			if e.HasSprite && !placed[name] {
				t.Errorf("theme %s's %s is drawn from [sprites.%s], and no built-in layout places it", pack.Theme(), name, e.Sprite)
			}
		}
	}
}
