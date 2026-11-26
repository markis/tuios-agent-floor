package layout

import "testing"

func TestASpriteCentredToStandOnARowSortsOnIt(t *testing.T) {
	for h := 1; h < 24; h++ {
		base := 40
		pos := Point{50, CentreYStandingOn(base, h)}
		if got := SortRowAt(PivotCenter, pos, h); got != base {
			t.Errorf("h=%d: got %d, want %d", h, got, base)
		}
	}
}

func TestSortRowAtIsTheSpriteSouthRowForEveryPivot(t *testing.T) {
	pos := Point{50, 40}
	for _, p := range []Pivot{PivotCenter, PivotTopLeft} {
		for h := 1; h < 24; h++ {
			tl := AnchoredTopLeft(p, pos, 8, h)
			if got := SortRowAt(p, pos, h); got != tl.Y+h-1 {
				t.Errorf("%v h=%d: sort row %d must equal the box south row %d", p, h, got, tl.Y+h-1)
			}
		}
	}
}

func TestCenterSortRowIsHLessOneHalvedBelowPos(t *testing.T) {
	pos := Point{30, 25}
	for h := 1; h < 24; h++ {
		if got, want := SortRowAt(PivotCenter, pos, h), pos.Y+(h-1)/2; got != want {
			t.Errorf("h=%d: got %d, want %d", h, got, want)
		}
	}
}

func TestTopleftOriginIsPos(t *testing.T) {
	pos := Point{7, 9}
	if got := AnchoredTopLeft(PivotTopLeft, pos, 14, 11); got != pos {
		t.Errorf("got %v", got)
	}
	if got := SortRowAt(PivotTopLeft, pos, 11); got != pos.Y+10 {
		t.Errorf("got %d", got)
	}
}

func TestCenterOriginIsPosMinusHalf(t *testing.T) {
	if got := AnchoredTopLeft(PivotCenter, Point{40, 30}, 8, 6); got != (Point{36, 27}) {
		t.Errorf("got %v", got)
	}
}

func TestCenterOriginSaturatesAtZero(t *testing.T) {
	if got := AnchoredTopLeft(PivotCenter, Point{2, 1}, 8, 6); got != (Point{0, 0}) {
		t.Errorf("got %v", got)
	}
	if got := CentreYStandingOn(0, 9); got != 0 {
		t.Errorf("got %d", got)
	}
	if got := SortRowAt(PivotCenter, Point{5, 5}, 0); got != 5 {
		t.Errorf("a zero-height sprite sorts on its top: got %d", got)
	}
}

func TestOverlapsWithinClearanceGrowsTheObstacleOnEverySide(t *testing.T) {
	obstacle := Rect{Point{10, 10}, Size{4, 4}}
	probe := func(x, y int) Rect { return Rect{Point{x, y}, Size{1, 1}} }
	if !OverlapsWithinClearance(probe(8, 8), obstacle, 2) {
		t.Error("inside the grown corner")
	}
	if OverlapsWithinClearance(probe(7, 8), obstacle, 2) {
		t.Error("outside the grown west edge")
	}
	if !OverlapsWithinClearance(probe(15, 15), obstacle, 2) {
		t.Error("inside the grown south east corner")
	}
	if OverlapsWithinClearance(probe(16, 15), obstacle, 2) {
		t.Error("outside the grown east edge")
	}
	near := Rect{Point{1, 1}, Size{2, 2}}
	if !OverlapsWithinClearance(probe(0, 0), near, 3) {
		t.Error("a clamped west edge still grows the size by the full clearance")
	}
}
