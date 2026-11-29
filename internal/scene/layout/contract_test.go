package layout

import (
	"fmt"
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/world/worldtest"
)

// contractSizes are the floor sizes, in pixels, the contract tests lay out.
var contractSizes = []Size{{100, 80}, {168, 116}, {226, 150}}

// eachContractFloor runs fn over floors 0..4 at every contract size.
func eachContractFloor(t *testing.T, fn func(s *Scene)) {
	t.Helper()
	for _, size := range contractSizes {
		for floor := range 5 {
			t.Run(fmt.Sprintf("%dx%d/floor%d", size.W, size.H, floor), func(t *testing.T) {
				fn(mustCompute(t, Full(size.W, size.H), nil, FloorSeed(floor)))
			})
		}
	}
}

func TestEveryWaypointCarriesItsPiece(t *testing.T) {
	pack := worldtest.Office().Pack
	eachContractFloor(t, func(s *Scene) {
		for i, w := range s.Waypoints {
			if w.Piece == nil {
				t.Fatalf("waypoint %d at %v has no piece", i, w.Pos)
			}
			if !slices.Contains(waypointEntries, w.Piece.Name) {
				t.Errorf("waypoint %d: piece %q is no stop of today's office", i, w.Piece.Name)
			}
			// The counter's piece is the room's counter, the one as wide as it.
			if isA(w, Pantry) {
				counter := s.Pantry.CounterSize
				if got := (Size{w.Piece.Visual.X, w.Piece.Visual.Y}); got != counter || w.Piece.Piece != PantryCounterPiece(pack, counter.W) {
					t.Errorf("waypoint %d: counter piece %q is %v %v, the room's counter %v %v",
						i, w.Piece.Name, got, w.Piece.Piece, counter, PantryCounterPiece(pack, counter.W))
				}
			}
			meeting := w.Piece.Name == "meeting_sofa_seat" || w.Piece.Name == "meeting_chair"
			if w.HasGroup != meeting {
				t.Errorf("waypoint %d (%s): HasGroup %v", i, w.Piece.Name, w.HasGroup)
			}
			if meeting {
				room := slices.IndexFunc(s.MeetingRooms, func(r MeetingRoom) bool { return r.Bounds.Contains(w.Pos) })
				if w.Group != room {
					t.Errorf("waypoint %d (%s): group %d, its room is %d", i, w.Piece.Name, w.Group, room)
				}
			}
			if w.Piece.DwellMS == [2]int{} {
				t.Errorf("waypoint %d: piece %q has no dwell", i, w.Piece.Name)
			}
		}
	})
}

// A waypoint built outside Compute, from its place, its facing and its piece
// alone, answers as the one Compute made: there is nothing else to read.
func TestAHandBuiltWaypointAnswersAsItsPiece(t *testing.T) {
	s := mustCompute(t, Full(226, 150), nil, FloorSeed(0))
	maskWith := func(w Waypoint) *Mask {
		obs := bareObstacles(s.BufW, s.BufH)
		obs.waypoints = []Waypoint{w}
		return buildWalkableMask(&obs)
	}
	for _, name := range []string{"printer", "couch_seat", "meeting_chair", "island_stand", "pantry_counter"} {
		t.Run(name, func(t *testing.T) {
			i := slices.IndexFunc(s.Waypoints, func(w Waypoint) bool { return w.Piece.Name == name })
			if i < 0 {
				t.Fatalf("premise: no %s on floor 0", name)
			}
			w := s.Waypoints[i]
			built := Waypoint{Pos: w.Pos, Facing: w.Facing, Piece: worldtest.Office().Pack.Catalog()[name]}
			for _, d := range s.HomeDesks {
				if got, want := s.Stand(&built, d.At), s.Stand(&w, d.At); got != want {
					t.Errorf("from %v: Stand %v, Compute's %v", d.At, got, want)
				}
				if got, want := s.Approach(&built, d.At), s.Approach(&w, d.At); got != want {
					t.Errorf("from %v: Approach %v, Compute's %v", d.At, got, want)
				}
			}
			gotP, gotOK := s.SeatFoot(&built)
			wantP, wantOK := s.SeatFoot(&w)
			if gotP != wantP || gotOK != wantOK {
				t.Errorf("SeatFoot %v,%v, Compute's %v,%v", gotP, gotOK, wantP, wantOK)
			}
			if !slices.Equal(maskWith(built).open.Cells(), maskWith(w).open.Cells()) {
				t.Error("the mask stamps it otherwise than Compute's")
			}
		})
	}
}

// A seat's foot is a sitter's height below its place, a stander's is its place,
// and a piece no one occupies has none: the pose and occupies of its entry say
// which.
func TestASeatFootIsItsPosesHeight(t *testing.T) {
	s := mustCompute(t, Full(226, 150), nil, FloorSeed(0))
	cat := worldtest.Office().Pack.Catalog()
	pos := Point{50, 60}
	seated := Point{pos.X, pos.Y + WalkingYOff - SeatRenderYOff}
	for _, c := range []struct {
		name string
		want Point
	}{
		{"couch_seat", seated}, {"meeting_sofa_seat", seated}, {"meeting_chair", seated}, {"island_stand", pos},
	} {
		w := Waypoint{Pos: pos, Piece: cat[c.name]}
		if got, ok := s.SeatFoot(&w); !ok || got != c.want {
			t.Errorf("%s (%s): seat foot %v,%v, want %v", c.name, cat[c.name].Pose, got, ok, c.want)
		}
	}
	for _, name := range []string{
		"printer", "vending_machine", "pantry_counter", "pantry_counter_small", "snack_shelf", "phone_booth", "standing_desk",
	} {
		w := Waypoint{Pos: pos, Piece: cat[name]}
		if got, ok := s.SeatFoot(&w); ok {
			t.Errorf("%s: an agent stands beside it, yet its seat foot is %v", name, got)
		}
	}
}

func TestTheWanderZonesAreTodaysFive(t *testing.T) {
	eachContractFloor(t, func(s *Scene) {
		strip := Bounds{s.CubicleBand.X, s.TopMargin + 1, s.CubicleBand.W, 10}
		pantry, meeting := strip, strip
		if s.Pantry != nil {
			pantry = s.Pantry.Bounds
		}
		if len(s.MeetingRooms) > 0 {
			meeting = s.MeetingRooms[0].Bounds
		}
		want := []WanderZone{
			{strip, 30},
			{pantry, 25},
			{s.Corridor, 20},
			{s.CubicleBand, 15},
			{meeting, 10},
		}
		if !slices.Equal(s.WanderZones, want) {
			t.Errorf("wander zones %v, want %v", s.WanderZones, want)
		}
		if s.Lane != s.Corridor {
			t.Errorf("lane %v, want the corridor %v", s.Lane, s.Corridor)
		}
	})
}

func TestTheLampsAreTheFloorLamps(t *testing.T) {
	eachContractFloor(t, func(s *Scene) {
		if s.Lounge == nil {
			if len(s.Lamps) != 0 {
				t.Errorf("no lounge, yet lamps %v", s.Lamps)
			}
			return
		}
		// The old FloorLampBase: the lamp's x, on its sprite's south row.
		lamp := s.Lounge.FloorLamp
		h := Def(worldtest.Office().Pack, FloorLamp).Visual.H
		want := Point{lamp.X, lamp.Y - h/2 + h - 1}
		if len(s.Lamps) != 1 || s.Lamps[0] != want {
			t.Errorf("lamps %v, want [%v]", s.Lamps, want)
		}
	})
}

func TestAFloorWithoutALoungeHasNoLamp(t *testing.T) {
	s := mustCompute(t, Full(192, 158), nil, 0)
	if s.Lounge == nil {
		t.Fatal("a lounge")
	}
	s.Lounge = nil
	if got := lamps(s); len(got) != 0 {
		t.Errorf("no lounge, yet lamps %v", got)
	}
}
