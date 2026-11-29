package art_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's parts hold the pack's own values: the keys the pack's
// reading goes by, and the door's art. The keys the furniture part recolors
// by are the painter's to hold to today's (paint's office values).
func TestTheOfficeThemeHoldsTodaysValues(t *testing.T) {
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	f := w.Parts.Furniture.Recolour
	if f.DeskBulbKey != art.DeskBulbKey || f.ClockFaceKey != art.ClockFaceKey {
		t.Errorf("the bulb and face keys are %q and %q, want %q and %q", f.DeskBulbKey, f.ClockFaceKey, art.DeskBulbKey, art.ClockFaceKey)
	}
	if d := w.Parts.Door; d.Kind != "elevator" || d.Elevator.Sprite != art.Door.Name() {
		t.Errorf("the door is %q drawn by %q, want an elevator drawn by %q", d.Kind, d.Elevator.Sprite, art.Door.Name())
	}
}
