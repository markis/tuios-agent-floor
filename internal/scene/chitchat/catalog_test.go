package chitchat

import (
	"testing"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
)

// The catalog's chat word is the venue class the switch gives each waypoint kind.
func TestTheCatalogsChatIsTheClass(t *testing.T) {
	catalog := art.BundledFurniture()
	want := map[venueClass]art.Chat{group: "group", solo: "solo", notSocial: "none"}
	for _, k := range layout.WaypointKinds {
		name := layout.CatalogName(k.Kind())
		entry, ok := catalog[name]
		if !ok {
			t.Fatalf("waypoint kind %d: no catalog entry %q", k, name)
		}
		if entry.Chat != want[classOf(k)] {
			t.Errorf("%s: catalog chat %q, classOf says %q", name, entry.Chat, want[classOf(k)])
		}
	}
}
