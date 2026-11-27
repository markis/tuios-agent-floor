package outside

import (
	"testing"

	"tuios-office/internal/scene/clock"
)

// celestial.rs:492 a_star_twinkles_only_on_beats_across_its_cycle_range.
func TestAStarTwinklesOnlyOnBeatsAcrossItsCycleRange(t *testing.T) {
	cycles := map[uint64]bool{}
	for x := range 48 {
		for y := range 8 {
			cycleMS := starTwinkleCycleMS(starSeed(x, y))
			cycles[cycleMS/clock.FullTickMS] = true
			was := starTwinkle(x, y, clock.BeatAtMS(0))
			for ms := uint64(1); ms < 3*cycleMS; ms++ {
				on := starTwinkle(x, y, clock.BeatAtMS(ms))
				if on != was && ms%clock.FullTickMS != 0 {
					t.Fatalf("(%d,%d) turned at %d ms, off the beat", x, y, ms)
				}
				was = on
			}
		}
	}
	if len(cycles) != starCycleSpanBeats {
		t.Errorf("%d distinct cycles, want %d", len(cycles), starCycleSpanBeats)
	}
	for b := uint64(starCycleBaseBeats); b < starCycleBaseBeats+starCycleSpanBeats; b++ {
		if !cycles[b] {
			t.Errorf("no star cycles in %d beats", b)
		}
	}
	for b := range cycles {
		if b < starCycleBaseBeats || b >= starCycleBaseBeats+starCycleSpanBeats {
			t.Errorf("a star cycles in %d beats, outside 16..39", b)
		}
	}
}
