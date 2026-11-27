package walk

import (
	"testing"

	"tuios-office/internal/scene/art"
)

// catalogPiece is the bundled catalog's entry called name.
func catalogPiece(name string) *art.Furniture {
	f, ok := art.BundledFurniture()[name]
	if !ok {
		panic("walk test: the catalog has no entry for " + name)
	}
	return f
}

// A named walk carries coffee from the pantry counter and from no other piece.
func TestTheCatalogsCoffeeIsThePantrys(t *testing.T) {
	for _, f := range contractFloors(t) {
		for _, w := range f.s.Waypoints {
			if got, want := (target{named: true, piece: w.Piece}).carriesCoffee(), w.Piece.Name == "pantry_counter"; got != want {
				t.Errorf("%s %s: carriesCoffee %v, want %v", f.name, w.Piece.Name, got, want)
			}
		}
	}
}
