package outside

import (
	"testing"

	"tuios-agent-floor/internal/scene/clock"
)

// celestial.rs:492 a_star_twinkles_only_on_beats_across_its_cycle_range, under
// the office theme's view.
func TestAStarTwinklesOnlyOnBeatsAcrossItsCycleRange(t *testing.T) {
	v := officeView().TheSky()
	base, span := uint64(v.StarCycleBaseBeats), uint64(v.StarCycleSpanBeats)
	cycles := map[uint64]bool{}
	for x := range 48 {
		for y := range 8 {
			cycleMS := starTwinkleCycleMS(v, starSeed(x, y))
			cycles[cycleMS/clock.FullTickMS] = true
			was := starTwinkle(v, x, y, clock.BeatAtMS(0))
			for ms := uint64(1); ms < 3*cycleMS; ms++ {
				on := starTwinkle(v, x, y, clock.BeatAtMS(ms))
				if on != was && ms%clock.FullTickMS != 0 {
					t.Fatalf("(%d,%d) turned at %d ms, off the beat", x, y, ms)
				}
				was = on
			}
		}
	}
	if uint64(len(cycles)) != span {
		t.Errorf("%d distinct cycles, want %d", len(cycles), span)
	}
	for b := base; b < base+span; b++ {
		if !cycles[b] {
			t.Errorf("no star cycles in %d beats", b)
		}
	}
	for b := range cycles {
		if b < base || b >= base+span {
			t.Errorf("a star cycles in %d beats, outside %d..%d", b, base, base+span-1)
		}
	}
}
