package layout

import (
	"testing"

	"tuios-office/internal/scene/art"
)

func TestEveryKindHasItsCatalogEntry(t *testing.T) {
	cat := art.BundledFurniture()
	seen := map[string]FurnitureKind{}
	for kind := range FurnitureKindCount {
		name := CatalogName(kind)
		if _, ok := cat[name]; !ok {
			t.Errorf("kind %d: the catalog has no entry %q", kind, name)
		}
		if other, dup := seen[name]; dup {
			t.Errorf("kinds %d and %d share the entry %q", other, kind, name)
		}
		seen[name] = kind
	}
}

func TestTheCatalogSaysWhatTheTableSays(t *testing.T) {
	cat := art.BundledFurniture()
	for kind := range FurnitureKindCount {
		name := CatalogName(kind)
		f, ok := cat[name]
		if !ok {
			continue // the test above reports it
		}
		if got, want := defOf(f), Def(kind); got != want {
			t.Errorf("%s: catalog says %+v, the table says %+v", name, got, want)
		}
		if got, want := f.Has(art.TraitPlantRepel), RepelsPlants(kind); got != want {
			t.Errorf("%s: plant_repel is %v, RepelsPlants says %v", name, got, want)
		}
	}
}
