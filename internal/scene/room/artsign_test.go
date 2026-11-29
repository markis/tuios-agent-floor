package room

import (
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// A sign of art has no tube to light: its floor's sign is dark whatever the
// mood, while the floor's own light dims and comes back as the office's does.
func TestAFloorWithASignOfArtLightsNoTube(t *testing.T) {
	w := *worldtest.Office()
	w.Parts.Sign = world.Sign{Kind: "sprite", Sprite: &world.SpriteSign{Sprite: "board", Ink: "ui.neon_brand", AlertInk: "ui.neon_alert"}}
	office := worldtest.Office()
	for _, c := range crews {
		if got := settledUnder(&w, c, t0); got.neon != (light.NeonLevels{}) || got.indoor != settledUnder(office, c, t0).indoor {
			t.Errorf("%+v settles at %+v, want no tube and the office's light %v", c, got, settledUnder(office, c, t0).indoor)
		}
	}
	// Live, over a floor emptying and filling again.
	var mine, theirs State
	at := t0
	for i, c := range []crew{working, nobody, nobody, waiting} {
		for range int(4 * time.Second / paintFrame) {
			at = at.Add(paintFrame)
			got, want := stepUnder(&w, &mine, c, at), stepUnder(office, &theirs, c, at)
			if got.neon != (light.NeonLevels{}) || got.indoor != want.indoor {
				t.Fatalf("stretch %d at %v: %+v, want no tube and the office's light %v", i, at, got, want.indoor)
			}
		}
	}
}
