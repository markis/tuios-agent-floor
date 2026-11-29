package layout

import (
	"testing"

	"tuios-agent-floor/internal/scene/world/worldtest"
)

const u16Max = 65535

func TestBoundsOverlapIsHalfOpenAndAZeroSizedBoxOverlapsNothing(t *testing.T) {
	b := func(x, y, w, h int) Bounds { return Bounds{x, y, w, h} }
	a := b(10, 10, 4, 4)
	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"one shared pixel", a.Overlaps(b(13, 13, 4, 4)), true},
		{"touching edges share none", a.Overlaps(b(14, 10, 4, 4)), false},
		{"zero width, inside", a.Overlaps(b(11, 11, 0, 2)), false},
		{"zero width, around", b(11, 11, 0, 2).Overlaps(a), false},
		{"zero height, inside", a.Overlaps(b(11, 11, 2, 0)), false},
		{"zero height, around", b(11, 11, 2, 0).Overlaps(a), false},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestABoxOnTheFarEdgeOverlapsByItsPixels(t *testing.T) {
	b := func(x, y, w, h int) Bounds { return Bounds{x, y, w, h} }
	edge := b(u16Max, u16Max, 1, 1)
	near := b(u16Max-1, u16Max-1, 2, 2)
	if !edge.Overlaps(near) || !near.Overlaps(edge) {
		t.Error("edge and near must overlap")
	}
	if edge.Overlaps(b(0, 0, 4, 4)) {
		t.Error("edge must not overlap the origin box")
	}
}

func TestAUnionHoldsBothBoxesToTheFarEdge(t *testing.T) {
	b := func(x, y, w, h int) Bounds { return Bounds{x, y, w, h} }
	if got, want := b(10, 10, 4, 4).Union(b(13, 2, 4, 4)), b(10, 2, 7, 12); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := b(0, 0, 1, 1).Union(b(5, 5, 1, 1)), b(0, 0, 6, 6); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	edge := b(u16Max, u16Max, 1, 1)
	if got, want := edge.Union(b(u16Max-3, u16Max-3, 2, 2)), b(u16Max-3, u16Max-3, 4, 4); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUnionClampsItsSizeToTheLargestCoordinate(t *testing.T) {
	got := Bounds{0, 0, 1, 1}.Union(Bounds{0, 0, 70000, 70000})
	if got.W != u16Max || got.H != u16Max {
		t.Errorf("got %v, want a 65535 square", got)
	}
}

func TestWideningAgainstColumn0KeepsTheEastEdge(t *testing.T) {
	b := func(x, w int) Bounds { return Bounds{x, 5, w, 3} }
	if got, want := b(4, 6).Widened(2), b(2, 10); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got, want := b(0, 6).Widened(2), b(0, 8); got != want {
		t.Errorf("the east edge stays at 6 + 2: got %v, want %v", got, want)
	}
	if got, want := b(1, 6).Widened(2), b(0, 9); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestContainsIsAOnePixelOverlap(t *testing.T) {
	b := Bounds{2, 3, 4, 5}
	for _, c := range []struct {
		p    Point
		want bool
	}{{Point{2, 3}, true}, {Point{5, 7}, true}, {Point{6, 3}, false}, {Point{2, 8}, false}, {Point{1, 3}, false}} {
		if got := b.Contains(c.p); got != c.want {
			t.Errorf("%v: got %v", c.p, got)
		}
	}
}

func TestViewportInnerIsTheAreaInsideTheInsets(t *testing.T) {
	v := Viewport{Size{100, 50}, Insets{Top: 4, Right: 6, Bottom: 8, Left: 10}}
	got, ok := v.Inner()
	if want := (Bounds{10, 4, 84, 38}); !ok || got != want {
		t.Errorf("got %v %v, want %v", got, ok, want)
	}
	if got, ok := Full(7, 9).Inner(); !ok || got != (Bounds{0, 0, 7, 9}) {
		t.Errorf("full: got %v %v", got, ok)
	}
	for _, tight := range []Viewport{
		{Size{10, 50}, Insets{Left: 6, Right: 4}},
		{Size{10, 50}, Insets{Left: 11}},
		{Size{10, 50}, Insets{Left: 6, Right: 5}},
		{Size{10, 5}, Insets{Top: 5}},
		{Size{0, 5}, Insets{}},
	} {
		if b, ok := tight.Inner(); ok {
			t.Errorf("%v: want no area, got %v", tight, b)
		}
	}
}

func TestPctFloorsAndKeepsIntermediateProductsWide(t *testing.T) {
	if got := Pct(200, 15); got != 30 {
		t.Errorf("got %d", got)
	}
	if got := Pct(7, 50); got != 3 {
		t.Errorf("got %d", got)
	}
	if got := Pct(u16Max, 100); got != u16Max {
		t.Errorf("got %d", got)
	}
}

func TestFloorIndicatorRowsAndExitSignPos(t *testing.T) {
	r := FloorIndicatorRows(officeRoom(), 20, 0)
	if r != (Span{18, 20}) {
		t.Errorf("rows: %v", r)
	}
	if got := FloorIndicatorRows(officeRoom(), 1, 0); got != (Span{0, 2}) {
		t.Errorf("a door in the first cell saturates the cell above at 0: %v", got)
	}
	if got := FloorIndicatorRows(officeRoom(), 23, 3); got != (Span{21, 23}) {
		t.Errorf("odd offset from inner top: %v", got)
	}
	p, ok := ExitSignPos(worldtest.Office().Pack, Point{X: 100, Y: 30}, 0)
	if !ok || p != (Point{X: 100 + (ElevatorW-5)/2, Y: 25}) {
		t.Errorf("exit sign: %v %v", p, ok)
	}
	if _, ok := ExitSignPos(worldtest.Office().Pack, Point{X: 100, Y: 4}, 0); ok {
		t.Error("a sign that would climb above the window top has no place")
	}
}

// The pod grid prices a desk at DeskW slot columns and the rows its art draws:
// the catalog's desk is those columns and two more each side, and exactly those
// rows tall.
func TestTheCatalogsDeskIsThePodGridsDesk(t *testing.T) {
	want := Size{DeskW + 4, DeskSurfaceRows + DeskFrontRows + DeskLegRows}
	if got := Def(worldtest.Office().Pack, Desk).Visual; got != want {
		t.Errorf("the desk entry's visual is %v, the pod grid's constants make %v", got, want)
	}
}

func TestTheReferenceCompileTimeAssertionsHold(t *testing.T) {
	if DeskH+2 != DeskSurfaceRows+DeskFrontRows+DeskLegRows {
		t.Error("the desk's visual height must equal the rows its art draws")
	}
	if (DeskH+IntraPodGapY)%2 != 0 {
		t.Error("the pod's row step must stay even")
	}
	if WindowW < ElevatorW {
		t.Error("the door must fit its slot")
	}
}
