package blueprint

import (
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// todaysAsAFile is today's office of the floor as a layout would build it:
// lifted into a plain floor and built back.
func todaysAsAFile(t *testing.T, v layout.Viewport, floor int, change func(*layout.Floor)) (*layout.Scene, bool) {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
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

// todaysOffice is today's office of floor on v, the yardstick a layout is
// measured against.
func todaysOffice(v layout.Viewport, floor int) (*layout.Scene, bool) {
	return layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
}

// somePanes is a few panes where today's office lays out, the golden ones.
func somePanes() []layout.Viewport { return layouttest.ShortPanes()[:9] }

func sum(c *Closeness) int {
	n := c.Identical + c.FurnitureOnly + c.StopsDiffer + c.Unbuilt
	for _, k := range c.FirstPart {
		n += k
	}
	return n
}

func TestTodaysOfficeIsIdenticalToItself(t *testing.T) {
	same := func(v layout.Viewport, floor int) (*layout.Scene, bool) { return todaysAsAFile(t, v, floor, nil) }
	c := measure(same, todaysOffice, "itself", []int{0}, somePanes())
	if c.Panes == 0 || c.Identical != c.Panes {
		t.Fatalf("Identical %d of %d panes: %+v", c.Identical, c.Panes, c)
	}
	if c.WalkableAgree != 1 || c.DeskDelta.Mean != 0 || c.DeskDelta.Worst != 0 {
		t.Errorf("agreement %v, desk delta %+v; want 1 and 0", c.WalkableAgree, c.DeskDelta)
	}
	allToday := c.DeskCountSame == c.Panes && c.DeskPlacesSame == c.Panes && c.DesksSame == c.Panes &&
		c.FirstSeatsSame == c.Panes && c.StopsSame == c.Panes
	if !allToday || c.StopsDiffer != 0 {
		t.Errorf("against itself the desks, seats and stops must be today's on every pane: %+v", c)
	}
}

// todaysWith is today's office of the floor with change made to it, where it
// lays out.
func todaysWith(change func(*layout.Scene)) func(v layout.Viewport, floor int) (*layout.Scene, bool) {
	return func(v layout.Viewport, floor int) (*layout.Scene, bool) {
		s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
		if ok {
			change(s)
		}
		return s, ok
	}
}

// paneCount is how many panes something holds on, of how many.
type paneCount struct{ n, of int }

// todaysPanes is how many of panes today's floor 0 lays out on where is holds
// of its office, of how many it lays out on.
func todaysPanes(t *testing.T, panes []layout.Viewport, is func(*layout.Scene) bool) paneCount {
	t.Helper()
	var c paneCount
	for _, v := range panes {
		s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
		if !ok {
			continue
		}
		c.of++
		if is(s) {
			c.n++
		}
	}
	return c
}

// fewerDesks is whether an office has fewer than n desks.
func fewerDesks(n int) func(*layout.Scene) bool {
	return func(s *layout.Scene) bool { return len(s.HomeDesks) < n }
}

func noStops(s *layout.Scene) bool { return len(s.Waypoints) == 0 }

func TestClosenessCountsWhatDiffers(t *testing.T) {
	t.Run("a dropped desk", func(t *testing.T) {
		drop := func(v layout.Viewport, floor int) (*layout.Scene, bool) {
			s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
			if ok {
				s.HomeDesks = s.HomeDesks[:len(s.HomeDesks)-1]
			}
			return s, ok
		}
		c := measure(drop, todaysOffice, "drop", []int{0}, somePanes())
		if c.Panes == 0 || c.FirstPart["desk count"] != c.Panes {
			t.Fatalf("desk count %d of %d panes: %+v", c.FirstPart["desk count"], c.Panes, c)
		}
		if c.DeskDelta.Mean != -1 || c.DeskDelta.Worst != -1 {
			t.Errorf("desk delta %+v, want -1 and -1", c.DeskDelta)
		}
		if c.DeskCountSame != 0 || c.DeskPlacesSame != 0 || c.DesksSame != 0 || c.StopsSame != c.Panes {
			t.Errorf("a desk short: desk count, places and desks today's on %d, %d and %d panes, want 0; stops on %d, want %d",
				c.DeskCountSame, c.DeskPlacesSame, c.DesksSame, c.StopsSame, c.Panes)
		}
		// The first six seats are today's where today's office has more than six
		// desks, and not where the last of them is one of the six.
		upToSix := todaysPanes(t, somePanes(), fewerDesks(firstSeats+1)).n
		if c.FirstSeatsSame != c.Panes-upToSix {
			t.Errorf("first seats today's on %d panes, want %d (%d of %d have six desks or fewer)",
				c.FirstSeatsSame, c.Panes-upToSix, upToSix, c.Panes)
		}
	})
	t.Run("a moved plant", testAMovedPlant)
}

func TestClosenessCountsDesksInAnotherOrder(t *testing.T) {
	swap := func(i, j int) func(*layout.Scene) {
		return func(s *layout.Scene) {
			if len(s.HomeDesks) > j {
				s.HomeDesks[i], s.HomeDesks[j] = s.HomeDesks[j], s.HomeDesks[i]
			}
		}
	}
	one := todaysPanes(t, somePanes(), fewerDesks(2))
	lone := one.n
	if one.n == one.of {
		t.Fatal("premise: no pane has two desks")
	}
	c := measure(todaysWith(swap(0, 1)), todaysOffice, "swap 0 1", []int{0}, somePanes())
	if c.DeskCountSame != c.Panes || c.DeskPlacesSame != c.Panes || c.StopsSame != c.Panes {
		t.Errorf("the first two desks swapped: count, places and stops must stay today's: %+v", c)
	}
	if c.DesksSame != lone || c.FirstSeatsSame != lone {
		t.Errorf("the first two desks swapped: desks today's on %d, first seats on %d; want %d, the panes with one desk",
			c.DesksSame, c.FirstSeatsSame, lone)
	}
	seven := todaysPanes(t, somePanes(), fewerDesks(8))
	fewer := seven.n
	if seven.n == seven.of {
		t.Fatal("premise: no pane has eight desks")
	}
	c = measure(todaysWith(swap(6, 7)), todaysOffice, "swap 6 7", []int{0}, somePanes())
	if c.FirstSeatsSame != c.Panes || c.DesksSame != fewer {
		t.Errorf("the seventh and eighth desks swapped: first seats today's on %d of %d, desks on %d; want all and %d",
			c.FirstSeatsSame, c.Panes, c.DesksSame, fewer)
	}
}

func TestClosenessCountsStopsApartFromFurniture(t *testing.T) {
	none := todaysPanes(t, somePanes(), noStops)
	bare := none.n
	if none.n == none.of {
		t.Fatal("premise: no pane has a stop")
	}
	t.Run("a stop lost or repeated", func(t *testing.T) {
		for name, change := range map[string]func(*layout.Scene){
			"lost":     func(s *layout.Scene) { s.Waypoints = s.Waypoints[:max(len(s.Waypoints)-1, 0)] },
			"repeated": func(s *layout.Scene) { s.Waypoints = append(s.Waypoints, s.Waypoints[:min(len(s.Waypoints), 1)]...) },
		} {
			c := measure(todaysWith(change), todaysOffice, name, []int{0}, somePanes())
			if c.StopsDiffer != c.Panes-bare || c.FurnitureOnly != 0 || c.StopsSame != bare || c.Identical != bare {
				t.Errorf("a stop %s: stops differ on %d of %d panes, furniture only on %d, stops today's on %d, identical on %d; "+
					"want all but the %d with no stop, 0, %[6]d and %[6]d",
					name, c.StopsDiffer, c.Panes, c.FurnitureOnly, c.StopsSame, c.Identical, bare)
			}
			if c.DesksSame != c.Panes || sum(&c) != c.Panes {
				t.Errorf("a stop %s: desks today's on %d of %d panes, the counts sum to %d", name, c.DesksSame, c.Panes, sum(&c))
			}
		}
	})
	t.Run("a stop moved", func(t *testing.T) {
		moved := func(s *layout.Scene) {
			if len(s.Waypoints) > 0 {
				s.Waypoints[0].Pos.X++
			}
		}
		c := measure(todaysWith(moved), todaysOffice, "moved", []int{0}, somePanes())
		if c.FurnitureOnly != c.Panes-bare || c.StopsSame != c.Panes || c.StopsDiffer != 0 {
			t.Errorf("a stop moved is furniture only, its stops today's: %+v", c)
		}
	})
}

func testAMovedPlant(t *testing.T) {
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
	c := measure(move, todaysOffice, "plant", []int{0}, somePanes())
	if c.Panes == 0 || c.FurnitureOnly == 0 {
		t.Fatalf("no pane differs in furniture only: %+v", c)
	}
	if c.Identical+c.FurnitureOnly != c.Panes || c.StopsDiffer != 0 || c.StopsSame != c.Panes {
		t.Errorf("a moved plant must differ in furniture only, the stops today's: %+v", c)
	}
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
		c := measure(half, todaysOffice, "half", []int{0}, panes)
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
	c := measure(spy, todaysOffice, "spy", []int{0}, tiny)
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
	c := Measure(worldtest.Office().Pack, "open-floor", []int{0}, layouttest.ShortPanes(), todaysOffice)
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
			Layout: "alpha", Floors: []int{0, 3}, Panes: 40, Unbuilt: 2, Identical: 10, FurnitureOnly: 5, StopsDiffer: 1,
			FirstPart: map[string]int{"desk": 19, "lane": 3}, DeskDelta: DeskDelta{-0.25, -2}, WalkableAgree: 0.875,
			DeskCountSame: 37, DeskPlacesSame: 31, DesksSame: 23, FirstSeatsSame: 29, StopsSame: 17,
		},
		{Layout: "beta", Floors: []int{1}, Panes: 8, Identical: 8, FirstPart: map[string]int{}, WalkableAgree: 1},
	}
	md := Markdown(cs, "The files are close.", "The panes are the short form.")
	for _, want := range []string{
		"The panes are the short form.", "alpha", "beta", "floors 0, 3", "floors 1",
		"40", "2", "10", "5", "desk", "19", "lane", "-0.25", "-2", "87.5%", "100.0%", "furniture only", "identical",
		"| stops differ", "| 1 | 2.5% |",
		"| today's desk count | 37 | 92.5% |",
		"| the desks at today's places, in any order | 31 | 77.5% |",
		"| every desk at today's place, in today's order | 23 | 57.5% |",
		"| the first six desks today's (the seats the first agents take) | 29 | 72.5% |",
		"| the stops today's (the same pieces, as many of each) | 17 | 42.5% |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("the report lacks %q:\n%s", want, md)
		}
	}
	if md != Markdown(cs, "The files are close.", "The panes are the short form.") {
		t.Error("the report is not deterministic")
	}
	if title, lead, method := strings.Index(md, "# How close"), strings.Index(md, "The files are close."),
		strings.Index(md, "## How it was measured"); title != 0 || lead < title || method < lead {
		t.Errorf("the lead is not between the title and the method:\n%s", md)
	}
	if i, j := strings.Index(md, "| desk "), strings.Index(md, "| lane "); i < 0 || j < 0 || j < i {
		t.Errorf("the kinds are not listed in sorted order:\n%s", md)
	}
}
