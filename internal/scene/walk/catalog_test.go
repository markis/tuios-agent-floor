package walk

import (
	"testing"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
)

// The catalog's coffee trait is the one waypoint kind a walk carries coffee from.
func TestTheCatalogsCoffeeIsThePantrys(t *testing.T) {
	catalog := art.BundledFurniture()
	for _, k := range layout.WaypointKinds {
		name := layout.CatalogName(k.Kind())
		entry, ok := catalog[name]
		if !ok {
			t.Fatalf("waypoint kind %d: no catalog entry %q", k, name)
		}
		if got := (target{named: true, kind: k}).carriesCoffee(); got != entry.Has(art.TraitCoffee) {
			t.Errorf("%s: carriesCoffee %v, catalog coffee trait %v", name, got, entry.Has(art.TraitCoffee))
		}
	}
}
