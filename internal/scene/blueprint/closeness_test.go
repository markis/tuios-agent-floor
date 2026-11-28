package blueprint

import (
	"strings"
	"testing"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/layout/layouttest"
)

// todaysAsAFile is today's office of the floor as a layout would build it:
// lifted into a plain floor and built back.
func todaysAsAFile(t *testing.T, v layout.Viewport, floor int, change func(*layout.Floor)) (*layout.Scene, bool) {
	t.Helper()
	s, ok := layout.Compute(v, nil, layout.FloorSeed(floor))
	if !ok {
		return nil, false
	}
	f := layout.Lift(s)
	if change != nil {
		change(f)
	}
	built, err := layout.Build(f)
	if err != nil {
		t.Fatalf("building the lifted floor on %v: %v", v.Size, err)
	}
	return built, true
}

// somePanes is a few panes where today's office lays out, the golden ones.
func somePanes() []layout.Viewport { return layouttest.ShortPanes()[:9] }

func sum(c *Closeness) int {
	n := c.Identical + c.FurnitureOnly + c.Unbuilt
	for _, k := range c.FirstPart {
		n += k
	}
	return n
}

func TestTodaysOfficeIsIdenticalToItself(t *testing.T) {
	same := func(v layout.Viewport, floor int) (*layout.Scene, bool) { return todaysAsAFile(t, v, floor, nil) }
	c := measure(same, "itself", []int{0}, somePanes())
	if c.Panes == 0 || c.Identical != c.Panes {
		t.Fatalf("Identical %d of %d panes: %+v", c.Identical, c.Panes, c)
	}
	if c.WalkableAgree != 1 || c.DeskDelta.Mean != 0 || c.DeskDelta.Worst != 0 {
		t.Errorf("agreement %v, desk delta %+v; want 1 and 0", c.WalkableAgree, c.DeskDelta)
	}
}

func TestClosenessCountsWhatDiffers(t *testing.T) {
	t.Run("a dropped desk", func(t *testing.T) {
		drop := func(v layout.Viewport, floor int) (*layout.Scene, bool) {
			s, ok := layout.Compute(v, nil, layout.FloorSeed(floor))
			if ok {
				s.HomeDesks = s.HomeDesks[:len(s.HomeDesks)-1]
			}
			return s, ok
		}
		c := measure(drop, "drop", []int{0}, somePanes())
		if c.Panes == 0 || c.FirstPart["desk count"] != c.Panes {
			t.Fatalf("desk count %d of %d panes: %+v", c.FirstPart["desk count"], c.Panes, c)
		}
		if c.DeskDelta.Mean != -1 || c.DeskDelta.Worst != -1 {
			t.Errorf("desk delta %+v, want -1 and -1", c.DeskDelta)
		}
	})
	t.Run("a moved plant", func(t *testing.T) {
		move := func(v layout.Viewport, floor int) (*layout.Scene, bool) {
			return todaysAsAFile(t, v, floor, func(f *layout.Floor) {
				for i := range f.Pieces {
					if f.Pieces[i].Piece.Name == "plant" {
						f.Pieces[i].At.X++
						return
					}
				}
			})
		}
		c := measure(move, "plant", []int{0}, somePanes())
		if c.Panes == 0 || c.FurnitureOnly == 0 {
			t.Fatalf("no pane differs in furniture only: %+v", c)
		}
		if c.Identical+c.FurnitureOnly != c.Panes {
			t.Errorf("a moved plant must differ in furniture only: %+v", c)
		}
	})
}

func TestClosenessCountsWhatIsUnbuilt(t *testing.T) {
	{
		panes := somePanes()
		n := 0
		half := func(v layout.Viewport, floor int) (*layout.Scene, bool) {
			n++
			if n%2 == 0 {
				return nil, false
			}
			return todaysAsAFile(t, v, floor, nil)
		}
		c := measure(half, "half", []int{0}, panes)
		if c.Unbuilt != c.Panes/2 || c.Unbuilt == 0 {
			t.Errorf("Unbuilt %d of %d panes", c.Unbuilt, c.Panes)
		}
		if c.Identical != c.Panes-c.Unbuilt {
			t.Errorf("Identical %d, want %d: %+v", c.Identical, c.Panes-c.Unbuilt, c)
		}
		if sum(&c) != c.Panes {
			t.Errorf("counts sum to %d, not %d", sum(&c), c.Panes)
		}
	}
}

func TestAPaneWhereTodaysOfficeDoesNotLayOutIsNotCompared(t *testing.T) {
	called := 0
	spy := func(_ layout.Viewport, _ int) (*layout.Scene, bool) { called++; return nil, false }
	tiny := []layout.Viewport{layout.Full(5, 5)}
	c := measure(spy, "spy", []int{0}, tiny)
	if c.Panes != 0 || called != 0 {
		t.Errorf("Panes %d, scene asked %d times, want 0 and 0", c.Panes, called)
	}
}

func parts(names ...string) []layout.Difference {
	ds := make([]layout.Difference, 0, len(names))
	for _, n := range names {
		ds = append(ds, layout.Difference{Part: n})
	}
	return ds
}

func TestTheFirstPartIsTheFirstNonFurnitureOne(t *testing.T) {
	cases := []struct {
		diffs []layout.Difference
		kind  string
		only  bool
	}{
		{nil, "", false},
		{[]layout.Difference{{Part: "fixture 3"}, {Part: "desk 2"}}, "desk", false},
		{parts("mask", "waypoint 4 seat foot", "reach set", "routing graph", "fixture count"), "", true},
		{[]layout.Difference{{Part: "desk count"}}, "desk count", false},
		{[]layout.Difference{{Part: "desk 2 approach"}}, "desk", false},
		{[]layout.Difference{{Part: "Lane"}}, "Lane", false},
		{[]layout.Difference{{Part: "wander zone 1"}}, "wander zone", false},
		{[]layout.Difference{{Part: "wall piece count"}}, "wall piece count", false},
		{[]layout.Difference{{Part: "more desks"}}, "desk", false},
		{parts("extra fixture 4", "paint order of fixtures 1 and 2", "more fixtures", "fixtures",
			"waypoint 1 from desk origin 0", "waypoint count"), "", true},
	}
	for _, c := range cases {
		kind, only := firstPart(c.diffs)
		if kind != c.kind || only != c.only {
			t.Errorf("%v: kind %q furniture-only %t, want %q %t", c.diffs, kind, only, c.kind, c.only)
		}
	}
}

func TestOpenFloorIsMeasured(t *testing.T) {
	c := Measure("open-floor", []int{0}, layouttest.ShortPanes())
	if c.Panes == 0 {
		t.Fatal("no pane compared")
	}
	if sum(&c) != c.Panes {
		t.Errorf("counts sum to %d of %d panes: %+v", sum(&c), c.Panes, c)
	}
	if c.WalkableAgree < 0 || c.WalkableAgree > 1 {
		t.Errorf("walkable agreement %v outside 0..1", c.WalkableAgree)
	}
}

func TestTheReportSaysHowItWasMeasured(t *testing.T) {
	cs := []Closeness{
		{
			Layout: "alpha", Floors: []int{0, 3}, Panes: 40, Unbuilt: 2, Identical: 10, FurnitureOnly: 5,
			FirstPart: map[string]int{"desk": 20, "lane": 3}, DeskDelta: DeskDelta{-0.25, -2}, WalkableAgree: 0.875,
		},
		{Layout: "beta", Floors: []int{1}, Panes: 8, Identical: 8, FirstPart: map[string]int{}, WalkableAgree: 1},
	}
	md := Markdown(cs, "The panes are the short form.")
	for _, want := range []string{
		"The panes are the short form.", "alpha", "beta", "floors 0, 3", "floors 1",
		"40", "2", "10", "5", "desk", "20", "lane", "-0.25", "-2", "87.5%", "100.0%", "furniture only", "identical",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("the report lacks %q:\n%s", want, md)
		}
	}
	if md != Markdown(cs, "The panes are the short form.") {
		t.Error("the report is not deterministic")
	}
	if i, j := strings.Index(md, "| desk "), strings.Index(md, "| lane "); i < 0 || j < 0 || j < i {
		t.Errorf("the kinds are not listed in sorted order:\n%s", md)
	}
}
