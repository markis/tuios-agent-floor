package layout

import (
	"fmt"
	"testing"
)

// The plant and whiteboard tests of the reference's layout/placement_sweep.rs
// that need no fixtures.

// Positions are arbitrary: only presence and absence in the census matter.
func TestPlantObstacleCensusHonorsRepelsPlants(t *testing.T) {
	rects := plantObstacleRects(&Point{10, 10}, &Point{50, 50}, &Point{60, 60}, &Point{80, 40}, nil)
	if len(rects) != 4 {
		t.Errorf("every lounge and pantry singleton repels a plant: %v", rects)
	}
	if rects := plantObstacleRects(nil, nil, nil, nil, nil); len(rects) != 0 {
		t.Errorf("no singleton, no census: %v", rects)
	}
}

// A pot must not stand on the same pixel of every floor.
func TestAPlantsSpotVariesByFloor(t *testing.T) {
	for _, size := range []Size{{96, 70}, {160, 120}, {192, 158}} {
		seen := map[string]bool{}
		for f := range maxFloors {
			if l, ok := Compute(Full(size.W, size.H), nil, FloorSeed(f)); ok {
				seen[fmt.Sprint(l.Plants)] = true
			}
		}
		if len(seen) <= maxFloors/2 {
			t.Errorf("%v: only %d distinct plant arrangements over %d floors, the seeded step is not reaching the pots", size, len(seen), maxFloors)
		}
	}
}

// The width floor's lone pod column, where an unsnapped board once stood flush
// against the divider and sealed the desks' south: no spot there clears the
// column, so the floor stands no board.
func TestTheWidthFloorStandsNoWhiteboard(t *testing.T) {
	l := mustCompute(t, Full(minLayoutW, 120), nil, 3)
	if pos, ok := wallDecorOf(l, WallWhiteboard); ok {
		t.Errorf("a lone pod column has no spot that hides nothing, got %v", pos)
	}
	if len(l.Plants) != 2 {
		t.Errorf("the two far-south plants survive, the guard spends nothing here: %v", l.Plants)
	}
}
