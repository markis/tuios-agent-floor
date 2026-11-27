package layout

import (
	"fmt"
	"slices"
	"testing"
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
	eachContractFloor(t, func(s *Scene) {
		for i, w := range s.Waypoints {
			if w.Piece == nil {
				t.Fatalf("waypoint %d (%v at %v) has no piece", i, w.Kind, w.Pos)
			}
			if want := CatalogName(w.Kind.Kind()); w.Piece.Name != want {
				t.Errorf("waypoint %d: piece %q, want %q", i, w.Piece.Name, want)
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

func TestTheWaypointMethodsAreTheKindOnes(t *testing.T) {
	eachContractFloor(t, func(s *Scene) {
		for _, d := range s.HomeDesks {
			for _, w := range s.Waypoints {
				if got, want := s.Stand(&w, d.At), s.StandPoint(w.Kind, w.Pos, d.At, w.Facing); got != want {
					t.Errorf("Stand(%v at %v) = %v, want %v", w.Kind, w.Pos, got, want)
				}
				if got, want := s.Approach(&w, d.At), s.ApproachPoint(w.Kind.Kind(), w.Pos, d.At, w.Facing); got != want {
					t.Errorf("Approach(%v at %v) = %v, want %v", w.Kind, w.Pos, got, want)
				}
			}
			chair := DeskWalkAnchorFacing(d.At, d.Facing, s.Inner)
			if got, want := s.DeskApproach(d), s.ApproachPoint(Desk, chair, chair, d.Facing); got != want {
				t.Errorf("DeskApproach(%v) = %v, want %v", d.At, got, want)
			}
		}
		for _, w := range s.Waypoints {
			gotP, gotOK := s.SeatFoot(&w)
			wantP, wantOK := SeatedFootCell(w.Kind.Kind(), w.Pos, s.Inner)
			if gotP != wantP || gotOK != wantOK {
				t.Errorf("SeatFoot(%v at %v) = %v,%v, want %v,%v", w.Kind, w.Pos, gotP, gotOK, wantP, wantOK)
			}
		}
	})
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
		h := Def(FloorLamp).Visual.H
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
