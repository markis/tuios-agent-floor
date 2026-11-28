package blueprint

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"tuios-office/internal/scene/layout"
)

func TestEveryBuiltInLayoutLoads(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !slices.Contains(Names(), "open-floor") {
		t.Errorf("Names() = %v; want it to hold open-floor", Names())
	}
	if !slices.IsSorted(Names()) {
		t.Errorf("Names() = %v; want them sorted", Names())
	}
	f, ok := Named("open-floor")
	if !ok || f.Name != "open-floor" {
		t.Errorf("Named(open-floor) = %v, %v; want that layout", f, ok)
	}
	if _, ok := Named("no-such-layout"); ok {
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
		"a file that does not parse": {
			map[string]string{"a": "@layout a\n@bogus\n"},
			[]string{"a", "line 2"},
		},
		"a file named for another layout": {
			map[string]string{"b": layoutText(t, "a", "")},
			[]string{"b"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := load(tc.files)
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
		s, err := load(map[string]string{"a": layoutText(t, "a", "b"), "b": layoutText(t, "b", "")})
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if !slices.Equal(s.names, []string{"a", "b"}) {
			t.Errorf("names %v; want a, b", s.names)
		}
	})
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
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, name := range Names() {
		f, _ := Named(name)
		least := f.MinSize()
		fits := 0
		for _, v := range builtInViewports() {
			box, ok := layout.FloorBox(v)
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

// openFloorAt is the open-floor layout built on a w by h pane.
func openFloorAt(t *testing.T, w, h int) *layout.Scene {
	t.Helper()
	f, ok := Named("open-floor")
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
	f, _ := Named("open-floor")
	box, ok := layout.FloorBox(layout.Full(100, 78))
	if least := f.MinSize(); !ok || least.W > box.W || least.H > box.H {
		t.Errorf("MinSize %v does not fit the floor box %v of a 100x78 pane", least, box)
	}
}
