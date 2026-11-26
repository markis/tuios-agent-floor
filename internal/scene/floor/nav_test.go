package floor

import (
	"math"
	"testing"
)

// The guards of the floor keys, which ask for the floor above and the one below
// (panels/mod.rs floor_nav_guards; its keys and its slide are later).
func TestFloorNavGuards(t *testing.T) {
	const floors = 3
	for _, tc := range []struct {
		from, target int
		moves        bool
	}{
		{1, 2, true},
		{1, 0, true},
		{2, 3, false},  // up from the top
		{0, -1, false}, // down from the bottom
	} {
		nav := at(t, tc.from, floors)
		if got := nav.Navigate(tc.target, floors); got != tc.moves {
			t.Errorf("%d to %d of %d: %v, want %v", tc.from, tc.target, floors, got, tc.moves)
		}
		want := tc.from
		if tc.moves {
			want = tc.target
		}
		if got := nav.Current(); got != want {
			t.Errorf("%d to %d of %d: floor %d shows, want %d", tc.from, tc.target, floors, got, want)
		}
	}
}

// The rows of floor_nav_slides_lands_and_clamps that need no slide: no floor
// moves to itself, and the floor showing stays in the building.
func TestFloorNavSlidesLandsAndClamps(t *testing.T) {
	var nav Nav
	if got := nav.Current(); got != 0 {
		t.Fatalf("a new Nav shows floor %d, want the ground floor", got)
	}
	if nav.Navigate(0, 3) {
		t.Error("no floor moves to itself")
	}
	if !nav.Navigate(2, 3) || nav.Current() != 2 {
		t.Errorf("floor %d shows, want 2", nav.Current())
	}
	if nav.Navigate(2, 3) {
		t.Error("no floor moves to itself, upstairs either")
	}
	nav.Settle(3)
	if got := nav.Current(); got != 2 {
		t.Errorf("settled on floor %d, want 2: it is still there", got)
	}
	nav.Settle(2)
	if got := nav.Current(); got != 1 {
		t.Errorf("settled on floor %d, want 1, the top one left", got)
	}
	nav.Settle(10)
	if got := nav.Current(); got != 1 {
		t.Errorf("settled on floor %d, want 1: a new floor is nobody's move", got)
	}
	nav.Settle(1)
	if got := nav.Current(); got != 0 {
		t.Errorf("settled on floor %d, want 0", got)
	}
}

// Nothing outside the building is ever shown, whatever is asked.
func TestNavStaysInTheBuilding(t *testing.T) {
	for _, floors := range []int{math.MinInt, -1, 0, 1, 2, 10} {
		for _, target := range []int{math.MinInt, -1, 0, 1, 2, 9, 10, math.MaxInt} {
			nav := at(t, 1, 2)
			top := max(floors, 1) - 1
			moved := nav.Navigate(target, floors)
			if inside := target >= 0 && target <= top; moved != (inside && target != 1) {
				t.Errorf("floor 1 to %d of %d: %v", target, floors, moved)
			}
			nav.Settle(floors)
			if got := nav.Current(); got < 0 || got > top {
				t.Errorf("floor 1 to %d of %d: floor %d shows", target, floors, got)
			}
		}
	}
}

// A key pressed after a floor emptied and before the next frame settles: the
// floor below what showed is there to move to, the one above is not.
func TestAKeyBeforeTheFrameThatSettles(t *testing.T) {
	nav := at(t, 2, 3)
	if nav.Navigate(3, 2) {
		t.Error("a floor above the building")
	}
	if !nav.Navigate(1, 2) || nav.Current() != 1 {
		t.Errorf("floor %d shows, want 1", nav.Current())
	}
}

// at is a Nav that shows floor of floors.
func at(t *testing.T, floor, floors int) *Nav {
	t.Helper()
	var nav Nav
	if floor != 0 && !nav.Navigate(floor, floors) {
		t.Fatalf("cannot show floor %d of %d", floor, floors)
	}
	return &nav
}

// An office whose upper floor empties shows one floor: the count follows the
// scene, and the floor showing follows the count.
func TestAnOfficeSessionFollowsItsFloorsDown(t *testing.T) {
	two := makeScene(3, 2)
	nav := at(t, 1, Count(two))
	if got := Count(two); got != 2 {
		t.Errorf("got %d floors, want 2", got)
	}
	one := makeScene(2, 2)
	nav.Settle(Count(one))
	if got := Count(one); got != 1 {
		t.Errorf("got %d floors, want 1", got)
	}
	if got := nav.Current(); got != 0 {
		t.Errorf("floor %d shows, want 0", got)
	}
}
