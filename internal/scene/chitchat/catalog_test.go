package chitchat

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The catalog's chat word is the venue class each piece has always had.
func TestTheCatalogsChatIsTheClass(t *testing.T) {
	catalog := worldtest.Office().Pack.Catalog()
	want := map[string]art.Chat{
		"couch_seat": "group", "island_stand": "group",
		"pantry_counter": "solo", "vending_machine": "solo", "printer": "solo",
		"meeting_sofa_seat": "solo", "meeting_chair": "solo", "snack_shelf": "solo",
		"phone_booth": "none", "standing_desk": "none",
	}
	for name, chat := range want {
		entry, ok := catalog[name]
		if !ok {
			t.Fatalf("no catalog entry %q", name)
		}
		if entry.Chat != chat {
			t.Errorf("%s: catalog chat %q, want %q", name, entry.Chat, chat)
		}
	}
}

func TestAGroupPieceSharesOneVenueAndASoloKeepsItsOwn(t *testing.T) {
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(226, 150), nil, layout.FloorSeed(0))
	if !ok {
		t.Fatal("no floor")
	}
	first := func(piece string) int {
		return slices.IndexFunc(s.Waypoints, func(w layout.Waypoint) bool { return w.Piece.Name == piece })
	}
	couch, island := first("couch_seat"), first("island_stand")
	if couch < 0 || island < 0 || couch == island {
		t.Fatalf("premise: first couch %d, first island %d", couch, island)
	}
	seen := map[string]bool{}
	for i, w := range s.Waypoints {
		name := w.Piece.Name
		seen[name] = true
		want := i
		switch name {
		case "couch_seat":
			want = couch
		case "island_stand":
			want = island
		}
		if got := VenueWaypoint(i, s.Waypoints); got != want {
			t.Errorf("waypoint %d (%s): venue %d, want %d", i, name, got, want)
		}
		if got, social := Supports(&s.Waypoints[i]), name != "phone_booth" && name != "standing_desk"; got != social {
			t.Errorf("waypoint %d (%s): Supports %v, want %v", i, name, got, social)
		}
	}
	for _, name := range []string{"printer", "phone_booth", "standing_desk"} {
		if !seen[name] {
			t.Errorf("premise: no %s waypoint", name)
		}
	}
}
