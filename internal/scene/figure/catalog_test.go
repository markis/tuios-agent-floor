package figure

import (
	"testing"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
)

// The catalog's pose is the piece spriteFor shows at each waypoint kind.
func TestTheCatalogsPoseIsTheSeats(t *testing.T) {
	catalog := art.BundledFurniture()
	poses := map[art.Piece]art.Pose{
		art.Seated: "sit", art.SideSeated: "side", art.HoldingCoffee: "hold_coffee", art.Standing: "stand",
	}
	for _, k := range layout.WaypointKinds {
		name := layout.CatalogName(k.Kind())
		entry, ok := catalog[name]
		if !ok {
			t.Fatalf("waypoint kind %d: no catalog entry %q", k, name)
		}
		s := seat{kind: k, facing: art.South}
		piece, _ := s.spriteFor(art.Seated)
		want, known := poses[piece]
		if !known {
			t.Errorf("%s: spriteFor shows piece %v, which no pose names", name, piece)
			continue
		}
		if entry.Pose != want {
			t.Errorf("%s: catalog pose %q, spriteFor shows %q", name, entry.Pose, want)
		}
	}
}
