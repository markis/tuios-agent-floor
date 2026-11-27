package figure

import (
	"testing"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
)

// The catalog's pose is the piece spriteFor shows at each waypoint kind, at
// every facing, and only a pose in profile is mirrored, at some facing.
func TestTheCatalogsPoseIsTheSeats(t *testing.T) {
	catalog := art.BundledFurniture()
	// shows is the piece a pose shows at a facing: a sitter facing north is seen
	// from behind.
	shows := func(pose art.Pose, facing art.Facing) (art.Piece, bool) {
		switch pose {
		case "sit":
			if facing == art.North {
				return art.BackCouch, true
			}
			return art.Seated, true
		case "side":
			return art.SideSeated, true
		case "stand", "stand_side":
			return art.Standing, true
		case "hold_coffee":
			return art.HoldingCoffee, true
		}
		return 0, false
	}
	profile := map[art.Pose]bool{"side": true, "stand_side": true}
	for _, k := range layout.WaypointKinds {
		name := layout.CatalogName(k.Kind())
		entry, ok := catalog[name]
		if !ok {
			t.Fatalf("waypoint kind %d: no catalog entry %q", k, name)
		}
		flips := 0
		for _, facing := range []art.Facing{art.North, art.South, art.East, art.West} {
			s := seat{kind: k, facing: facing}
			want, known := shows(entry.Pose, facing)
			if piece, _ := s.spriteFor(art.Seated); !known || piece != want {
				t.Errorf("%s facing %d: catalog pose %q, spriteFor shows piece %v", name, facing, entry.Pose, piece)
			}
			if s.sideFlip() {
				flips++
				if !profile[entry.Pose] {
					t.Errorf("%s facing %d: mirrored, but its pose %q is not in profile", name, facing, entry.Pose)
				}
			}
		}
		if profile[entry.Pose] && flips == 0 {
			t.Errorf("%s: its pose %q is in profile, but no facing mirrors it", name, entry.Pose)
		}
	}
}
