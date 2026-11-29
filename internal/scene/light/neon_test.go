package light

import (
	"testing"

	"tuios-agent-floor/internal/scene/clock"
)

// wallClockMS is a WALL-CLOCK-scale epoch: the magnitude neonBreath's integer
// modulo exists for.
const wallClockMS uint64 = 1_767_000_000_000

func neonAt(l NeonLevels, darkness float32) float32 {
	return neonHaloStrength(officeNeon(), l, clock.BeatAtMS(wallClockMS), darkness)
}

func TestNeonBreathAdvancesAtWallClockScaleAndStaysInBand(t *testing.T) {
	period, floor := officeNeon().BreathMS, officeNeon().BreathFloor
	a := neonBreath(wallClockMS, period, floor)
	b := neonBreath(wallClockMS+clock.FullTickMS, period, floor)
	if a == b {
		t.Error("the breath must move across a paint frame")
	}
	for ms := uint64(0); ms < uint64(period); ms += 97 {
		if v := neonBreath(wallClockMS+ms, period, floor); v < floor || v > 1 {
			t.Errorf("%v at +%dms", v, ms)
		}
	}
}

func TestNeonHaloDropsToItsDaylightFloorAndACalmSignGlowsLessThanARunningOne(t *testing.T) {
	night, day := neonAt(NeonRunning, 1), neonAt(NeonRunning, 0)
	if d := day - night*officeNeon().DaylightMin; d > 1e-6 || d < -1e-6 {
		t.Errorf("%v vs %v", day, night)
	}
	if calm := neonAt(NeonCalm, 1); calm <= 0 || calm >= night {
		t.Errorf("calm %v vs %v", calm, night)
	}
}

func TestAStarvedTubeThrowsNoHaloAndAFlashDoes(t *testing.T) {
	if neonAt(NeonVacant, 1) != 0 {
		t.Error("a starved tube threw a halo")
	}
	if neonAt(NeonFlash, 1) <= 0 {
		t.Error("a flash threw none")
	}
}
