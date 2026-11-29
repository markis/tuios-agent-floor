package walk

import (
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// catalogPiece is the bundled catalog's entry called name.
func catalogPiece(name string) *art.Furniture {
	f, ok := worldtest.Office().Pack.Catalog()[name]
	if !ok {
		panic("walk test: the catalog has no entry for " + name)
	}
	return f
}

// A named walk carries coffee from a pantry counter, large or small, and from
// no other piece.
func TestTheCatalogsCoffeeIsThePantrys(t *testing.T) {
	for _, f := range contractFloors(t) {
		for _, w := range f.s.Waypoints {
			counter := w.Piece.Name == "pantry_counter" || w.Piece.Name == "pantry_counter_small"
			if got, want := (target{named: true, piece: w.Piece}).carriesCoffee(), counter; got != want {
				t.Errorf("%s %s: carriesCoffee %v, want %v", f.name, w.Piece.Name, got, want)
			}
		}
	}
}
