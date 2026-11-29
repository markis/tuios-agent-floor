package skyline_test

import (
	"testing"
	"time"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/skyline"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// skyline.rs:626 a_window_shows_the_strip_from_the_runs_west_end, at 1x on the
// 140x84 wall: both panes of every window read one strip from the run's west end
// and the glass's top.
func TestBothPanesOfAWindowShowOneStrip(t *testing.T) {
	pack, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(140, 84), nil, layout.FloorSeed(0))
	if !ok {
		t.Fatal("140x84 must lay out")
	}
	wall := outside.WallOf(s)
	th := worldtest.Variant("normal")
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.FixedZone("test", 5*3600+45*60))
	timing := clock.Full.Timing(now)
	parts := &worldtest.Office().Parts
	m := sky.Resolve(sky.At(timing, sky.Clear), th, &parts.View, &parts.Light, 0, timing)
	run, rows := wall.Run(), wall.Rows()
	strip := skyline.Draw(pack, run.Len(), wall.GlassH(), 0, &m.Tones, th)
	bare := outside.Views(&outside.Input{Moment: &m, Wall: wall, Theme: th, View: &parts.View, Light: &parts.Light, Window: &parts.Window})
	views := outside.Views(&outside.Input{
		Moment: &m, Wall: wall, Theme: th, View: &parts.View, Light: &parts.Light, Window: &parts.Window, City: strip,
	})
	if len(views) != len(wall.Bays) || len(views) == 0 {
		t.Fatalf("%d views for %d bays", len(views), len(wall.Bays))
	}
	for i := range views {
		bay := views[i].Bay()
		city := 0
		views[i].Each(func(x, y, gy int, c pix.RGB) pix.RGB {
			want, _ := bare[i].At(x-bay.X, y-rows.Start)
			if sc, stands := strip.At(x-run.Start, gy); stands {
				want = sc
				city++
			}
			if c != want {
				t.Errorf("bay %d (%d, %d): %v, want %v", bay.Idx, x, y, c, want)
			}
			return c
		})
		if city == 0 {
			t.Errorf("bay %d shows no city", bay.Idx)
		}
	}
}
