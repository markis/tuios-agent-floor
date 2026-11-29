package layout_test

import (
	"fmt"
	"runtime/debug"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// randomFloors is how many floors the fuzz test draws, a seed each from 0.
const randomFloors = 400

// Floors of random catalog pieces, desks, rooms, walls and finishes, a few
// hundred on a few panes, never break Check, Build or what reads a built
// office: every floor checks and builds without a panic, Build refuses what
// Check does, and every office it builds keeps each walkable cell and desk in
// reach of its door, holds the contract its readers rely on, and answers each of
// them.
func TestAFloorOfRandomPiecesNeverBreaksItsReaders(t *testing.T) {
	built := 0
	for seed := range uint64(randomFloors) {
		if s := checkAndBuild(t, seed); s != nil {
			built++
			wantItsReadersServed(t, seed, s)
		}
	}
	// A fuzz test that builds no office tests nothing past Check.
	if built < randomFloors/4 {
		t.Errorf("%d of %d random floors built: too few to hold Build's readers to anything", built, randomFloors)
	}
}

// checkAndBuild is the office of the random floor of seed, nil where Build
// refuses it, failing t where Check or Build panics, where Build gives both or
// neither of a scene and an error, or where it refuses a floor Check refuses
// for any other reason.
func checkAndBuild(t *testing.T, seed uint64) *layout.Scene {
	t.Helper()
	var s *layout.Scene
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("seed %d: Check or Build panicked: %v\n%s", seed, r, debug.Stack())
				s = nil
			}
		}()
		s = checkedBuild(t, seed)
	}()
	return s
}

// checkedBuild is checkAndBuild's work, which panics where Check or Build does.
func checkedBuild(t *testing.T, seed uint64) *layout.Scene {
	t.Helper()
	f := layouttest.RandomFloor(seed)
	checked := f.Check()
	s, err := layout.Build(f)
	switch {
	case (s == nil) == (err == nil):
		t.Errorf("seed %d: Build gave %v and %v, want one of a scene or an error", seed, s, err)
		return nil
	case checked != nil && (err == nil || err.Error() != checked.Error()):
		t.Errorf("seed %d: Check says %q, Build %v", seed, checked, err)
		return nil
	}
	return s
}

// wantItsReadersServed fails t where s, the office of the random floor of seed,
// leaves a cell or desk out of reach of its door, fails its contract, or panics
// or answers out of range when its readers ask after it.
func wantItsReadersServed(t *testing.T, seed uint64, s *layout.Scene) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("seed %d: a reader of the built office panicked: %v\n%s", seed, r, debug.Stack())
		}
	}()
	if cut := layout.CutOff(s); len(cut) > 0 {
		t.Errorf("seed %d: %d walkable cells cut off from the door, the first %v", seed, len(cut), cut[0])
	}
	// Walkable, not reached: the routing cell holding it can be too cramped to
	// stand in (a blocked box beside the door), and the router starts from the
	// nearest one that is, as ReachFromMask seeds from it.
	if th := s.DoorThreshold; !s.Walkable.Walkable(th.X, th.Y) {
		t.Errorf("seed %d: the door's threshold %v is not walkable", seed, th)
	}
	for i, d := range s.HomeDesks {
		if !layout.SouthSeatRoutable(s, d) {
			t.Errorf("seed %d: desk %d at %v: its South seat is not routable", seed, i, d.At)
		}
		if seat := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, d.At, d.Facing, s.Inner); s.DeskApproach(d) == seat {
			t.Errorf("seed %d: desk %d at %v facing %d: no approach to its seat %v", seed, i, d.At, d.Facing, seat)
		}
	}
	if err := layout.CheckContract(s); err != nil {
		t.Errorf("seed %d: %v", seed, err)
	}
	origins := make([]layout.Point, 0, 1+len(s.HomeDesks))
	origins = append(origins, s.DoorThreshold)
	for _, d := range s.HomeDesks {
		origins = append(origins, d.At)
	}
	floor := layout.Bounds{X: s.Inner.X, Y: s.TopMargin, W: s.Inner.W, H: s.Inner.Bottom() - s.TopMargin}
	for i := range s.Waypoints {
		w := &s.Waypoints[i]
		if !floor.Contains(w.Pos) {
			t.Errorf("seed %d: waypoint %d %s at %v, off the floor %v", seed, i, w.Piece.Name, w.Pos, floor)
		}
		for _, o := range origins {
			s.Stand(w, o)
			s.Approach(w, o)
		}
		s.SeatFoot(w)
	}
	wantFixturesInRange(t, seed, s)
}

// wantFixturesInRange fails t where a fixture of s names a catalog entry the
// catalog lacks, which paint panics on, a desk or a stop out of range, or an
// index where its kind has none.
func wantFixturesInRange(t *testing.T, seed uint64, s *layout.Scene) {
	t.Helper()
	fixtures := s.Fixtures()
	for i := range fixtures {
		if fault := fixtureFault(s, &fixtures[i]); fault != "" {
			t.Errorf("seed %d: fixture %d of kind %d, %q: %s", seed, i, fixtures[i].Kind, fixtures[i].Furniture, fault)
		}
	}
}

// fixtureFault is what is wrong with fx, a fixture of s, or "": the engine's
// own name no entry, any other names one of the catalog's, a desk's names a
// desk of s, a stop's its own waypoint, and the rest name neither.
func fixtureFault(s *layout.Scene, fx *layout.Fixture) string {
	if engines[fx.Kind] {
		if fx.Furniture != "" {
			return "the engine's own, naming an entry"
		}
		return ""
	}
	e, ok := worldtest.Office().Pack.Catalog()[fx.Furniture]
	switch {
	case !ok:
		return "no entry of the catalog's"
	case desks[fx.Kind]:
		if fx.Desk < 0 || fx.Desk >= len(s.HomeDesks) {
			return fmt.Sprintf("names desk %d of %d", fx.Desk, len(s.HomeDesks))
		}
	case len(e.Seats) == 0 && e.DwellMS != ([2]int{}):
		if fx.Waypoint < 0 || fx.Waypoint >= len(s.Waypoints) || s.Waypoints[fx.Waypoint].Piece != e {
			return fmt.Sprintf("names stop %d of %d, not its own", fx.Waypoint, len(s.Waypoints))
		}
	case fx.Waypoint != 0 || fx.Desk != 0:
		return fmt.Sprintf("no stop and no desk's, names stop %d and desk %d", fx.Waypoint, fx.Desk)
	}
	return ""
}

// The fixture kinds the engine owns, which name no entry, and those drawn with
// a desk, which name it.
var (
	engines = map[layout.FixtureKind]bool{layout.FixtureDoor: true, layout.FixtureNeonSign: true, layout.FixtureClock: true}
	desks   = map[layout.FixtureKind]bool{layout.FixtureDesk: true, layout.FixtureFilingCabinet: true, layout.FixtureDeskChair: true}
)
