package figure

import (
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// legacySeat is what a waypoint seat showed at one facing before the catalog's
// pose drove it: whether its occupant sat at seat height, was seen from behind
// and was mirrored, and the piece and mirroring spriteFor showed of an occupant
// whose own front view is art.Seated, as dweller passes.
type legacySeat struct {
	name     string // the catalog entry the waypoint's piece is
	facing   art.Facing
	seated   bool
	back     bool
	sideFlip bool
	piece    art.Piece
	flip     bool
}

// legacySeats is every waypoint piece at every facing, generated once from the
// kind switches figure/seat.go held before the pose did. A test-only oracle:
// never regenerate it from the code it checks. The compact counter was the
// pantry kind there, so it takes the pantry counter's rows.
var legacySeats = []legacySeat{
	{"couch_seat", art.North, true, true, false, art.BackCouch, false},
	{"couch_seat", art.South, true, false, false, art.Seated, false},
	{"couch_seat", art.East, true, false, false, art.Seated, false},
	{"couch_seat", art.West, true, false, false, art.Seated, false},
	{"pantry_counter", art.North, false, false, false, art.HoldingCoffee, false},
	{"pantry_counter", art.South, false, false, false, art.HoldingCoffee, false},
	{"pantry_counter", art.East, false, false, false, art.HoldingCoffee, false},
	{"pantry_counter", art.West, false, false, false, art.HoldingCoffee, false},
	{"pantry_counter_small", art.North, false, false, false, art.HoldingCoffee, false},
	{"pantry_counter_small", art.South, false, false, false, art.HoldingCoffee, false},
	{"pantry_counter_small", art.East, false, false, false, art.HoldingCoffee, false},
	{"pantry_counter_small", art.West, false, false, false, art.HoldingCoffee, false},
	{"phone_booth", art.North, false, false, false, art.Standing, false},
	{"phone_booth", art.South, false, false, false, art.Standing, false},
	{"phone_booth", art.East, false, false, false, art.Standing, false},
	{"phone_booth", art.West, false, false, false, art.Standing, false},
	{"standing_desk", art.North, false, false, false, art.Standing, false},
	{"standing_desk", art.South, false, false, false, art.Standing, false},
	{"standing_desk", art.East, false, false, false, art.Standing, false},
	{"standing_desk", art.West, false, false, false, art.Standing, false},
	{"vending_machine", art.North, false, false, false, art.Standing, false},
	{"vending_machine", art.South, false, false, false, art.Standing, false},
	{"vending_machine", art.East, false, false, false, art.Standing, false},
	{"vending_machine", art.West, false, false, false, art.Standing, false},
	{"printer", art.North, false, false, false, art.Standing, false},
	{"printer", art.South, false, false, false, art.Standing, false},
	{"printer", art.East, false, false, false, art.Standing, false},
	{"printer", art.West, false, false, false, art.Standing, false},
	{"meeting_sofa_seat", art.North, true, true, false, art.BackCouch, false},
	{"meeting_sofa_seat", art.South, true, false, false, art.Seated, false},
	{"meeting_sofa_seat", art.East, true, false, false, art.Seated, false},
	{"meeting_sofa_seat", art.West, true, false, false, art.Seated, false},
	{"meeting_chair", art.North, true, false, false, art.SideSeated, false},
	{"meeting_chair", art.South, true, false, false, art.SideSeated, false},
	{"meeting_chair", art.East, true, false, false, art.SideSeated, false},
	{"meeting_chair", art.West, true, false, true, art.SideSeated, true},
	{"island_stand", art.North, false, false, false, art.Standing, false},
	{"island_stand", art.South, false, false, false, art.Standing, false},
	{"island_stand", art.East, false, false, true, art.Standing, true},
	{"island_stand", art.West, false, false, false, art.Standing, false},
	{"snack_shelf", art.North, false, false, false, art.Standing, false},
	{"snack_shelf", art.South, false, false, false, art.Standing, false},
	{"snack_shelf", art.East, false, false, false, art.Standing, false},
	{"snack_shelf", art.West, false, false, false, art.Standing, false},
	// Stops the catalog gained after the pose drove the seat, each frozen as the
	// stop above whose pose it shares shows its occupant: the shelf's stander,
	// the counter's coffee.
	{"study_lectern", art.North, false, false, false, art.Standing, false},
	{"study_lectern", art.South, false, false, false, art.Standing, false},
	{"study_lectern", art.East, false, false, false, art.Standing, false},
	{"study_lectern", art.West, false, false, false, art.Standing, false},
	{"study_tea_cart", art.North, false, false, false, art.HoldingCoffee, false},
	{"study_tea_cart", art.South, false, false, false, art.HoldingCoffee, false},
	{"study_tea_cart", art.East, false, false, false, art.HoldingCoffee, false},
	{"study_tea_cart", art.West, false, false, false, art.HoldingCoffee, false},
}

// checkLegacySeat checks that s shows its occupant as want does, in the piece
// the office theme draws the pose in.
func checkLegacySeat(t *testing.T, s seat, want legacySeat) {
	t.Helper()
	pose, flip := s.spriteFor(poseSeated)
	got := legacySeat{
		name: want.name, facing: want.facing,
		seated: s.seatedFurniture(), back: s.back(), sideFlip: s.sideFlip(), piece: officePiece(pose), flip: flip,
	}
	if got != want {
		t.Errorf("%s facing %d: %+v, want %+v", want.name, want.facing, got, want)
	}
}

// Every waypoint piece's seat shows its occupant at every facing as its kind's
// seat always did, and every piece an agent rests at is frozen.
func TestTheCatalogsPoseIsTheSeats(t *testing.T) {
	catalog := worldtest.Office().Pack.Catalog()
	facings := map[string]int{}
	for _, want := range legacySeats {
		w := layout.Waypoint{Facing: want.facing, Piece: catalog[want.name]}
		if w.Piece == nil {
			t.Fatalf("no catalog entry %q", want.name)
		}
		checkLegacySeat(t, waypointSeat(officeRoom(), &w), want)
		facings[want.name]++
	}
	for name, entry := range catalog {
		if entry.Pose != "" && facings[name] != 4 {
			t.Errorf("%s: pose %q frozen at %d facings, want 4", name, entry.Pose, facings[name])
		}
	}
}

// A piece whose pose the office has no view for stops the office, naming the
// piece and the pose, rather than drawing a figure that silently stands.
func TestAPoseTheOfficeCannotSeatPanicsNamingIt(t *testing.T) {
	s := seat{piece: &art.Furniture{Name: "throne", Pose: "lying"}, facing: art.South}
	defer func() {
		r := recover()
		msg, _ := r.(string)
		if !strings.Contains(msg, "throne") || !strings.Contains(msg, "lying") {
			t.Errorf("spriteFor panicked with %v, want a message naming throne and lying", r)
		}
	}()
	s.spriteFor(poseSeated)
}

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }
