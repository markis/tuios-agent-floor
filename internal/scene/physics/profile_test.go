package physics

import (
	"fmt"
	"math"
	"strconv"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/rng"
)

var allIntents = []Intent{Entry, Exit, WanderOut, WanderBack, SnapBack}

// id is the fixture agent of the reference tests (physics.rs:632 fn id).
func id(n int) agent.ID { return agent.FromParts("test", fmt.Sprintf("agent-%d", n)) }

// pinnedProfiles is every profile walk_profile freezes over a sweep of lengths,
// intents and agents (physics.rs:579-600 pinned_profiles).
func pinnedProfiles() []Profile {
	out := make([]Profile, 0, 9*5*32)
	for _, l := range []uint32{0, 1, 7, 10, 99, 100, 1000, 4321, 20000} {
		for _, in := range allIntents {
			for i := range 32 {
				a := agent.FromParts("claude-code", fmt.Sprintf("/p/pin%d.jsonl", i))
				out = append(out, WalkProfile(l, in, a))
			}
		}
	}
	return out
}

func fnv(words []uint64) uint64 {
	h := uint64(0xcbf29ce484222325)
	for _, w := range words {
		h = (h ^ w) * 0x100000001b3
	}
	return h
}

// physics.rs:602 the_people_s_walk_profiles_are_pinned (digest const :615).
func TestThePeoplesWalkProfilesArePinned(t *testing.T) {
	words := make([]uint64, 0, 9*5*32*5)
	for _, p := range pinnedProfiles() {
		words = append(words, p.DurationMS, p.PauseMS, uint64(p.PathLenOctile),
			uint64(math.Float32bits(p.VCruise)), uint64(math.Float32bits(p.Accel)))
	}
	if got, want := fnv(words), uint64(0xd2014d4b4be15652); got != want {
		t.Errorf("digest %#018x, want %#018x", got, want)
	}
}

// physics.rs:621 the_people_s_walk_progress_is_pinned (digest const :630).
func TestThePeoplesWalkProgressIsPinned(t *testing.T) {
	words := make([]uint64, 0, 9*5*32*10)
	for _, p := range pinnedProfiles() {
		for k := range uint64(10) {
			words = append(words, uint64(WalkProgress(&p, p.DurationMS*k/8)))
		}
	}
	if got, want := fnv(words), uint64(0x3492d826247118b0); got != want {
		t.Errorf("digest %#018x, want %#018x", got, want)
	}
}

// physics.rs:637 speed_mult_in_range.
func TestSpeedMultInRange(t *testing.T) {
	for n := range 51 {
		if m := SpeedMult(id(n)); m < SpeedMultMin || m > SpeedMultMax {
			t.Errorf("agent %d: speed mult %v out of range", n, m)
		}
	}
}

// physics.rs:658 speed_mult_varies_across_agents.
func TestSpeedMultVariesAcrossAgents(t *testing.T) {
	seen := map[uint32]bool{}
	for n := range 20 {
		seen[math.Float32bits(SpeedMult(id(n)))] = true
	}
	if len(seen) < 5 {
		t.Errorf("only %d distinct speeds", len(seen))
	}
}

// physics.rs:668 pause_ms_in_range.
func TestPauseMSInRange(t *testing.T) {
	for n := range 51 {
		if p := PauseMSFor(id(n)); p < PauseMSMin || p > PauseMSMax {
			t.Errorf("agent %d: pause %d out of range", n, p)
		}
	}
}

// physics.rs:679 pause_ms_independent_of_speed_mult.
func TestPauseIsIndependentOfSpeed(t *testing.T) {
	mid := float32(1.025)
	cross := 0
	for n := range 50 {
		s, p := SpeedMult(id(n)), PauseMSFor(id(n))
		if (s < mid && p > 300) || (s >= mid && p <= 300) {
			cross++
		}
	}
	if cross < 4 {
		t.Errorf("cross-quadrant count %d", cross)
	}
}

func lCrit(v float32) float32 { return float32(v*v) / WalkAccel }

func triangularLen() uint32 {
	vMin := float32(VCruiseCommute * SpeedMultMin)
	return uint32(lCrit(vMin) / 4)
}

func absDiff(a, b uint64) uint64 {
	if a > b {
		return a - b
	}
	return b - a
}

// physics.rs:705 triangular_duration_formula.
func TestTriangularDuration(t *testing.T) {
	l := triangularLen()
	for n := range 10 {
		p := WalkProfile(l, Entry, id(n))
		want := uint64(math.Round(float64(2 * float32(math.Sqrt(float64(float32(l)/WalkAccel))))))
		if d := absDiff(p.DurationMS, want); d > 5 {
			t.Errorf("agent %d: T=%d want about %d", n, p.DurationMS, want)
		}
	}
}

// physics.rs:729 trapezoidal_duration_formula.
func TestTrapezoidalDuration(t *testing.T) {
	const l = 1200
	for n := range 10 {
		p := WalkProfile(l, Entry, id(n))
		v := p.VCruise
		tA := v / WalkAccel
		tC := (float32(l) - lCrit(v)) / v
		want := uint64(float32(2*tA) + tC)
		if d := absDiff(p.DurationMS, want); d > 5 {
			t.Errorf("agent %d: T=%d want about %d", n, p.DurationMS, want)
		}
	}
}

func prog(p Profile, at uint64) int { return int(WalkProgress(&p, at)) }

// physics.rs:756 progress_at_zero_is_zero.
func TestProgressAtZeroIsZero(t *testing.T) {
	if p := prog(WalkProfile(1000, Entry, id(0)), 0); p > 2 {
		t.Errorf("p(0) = %d", p)
	}
}

// physics.rs:763 progress_at_half_duration_triangular_is_near_half.
func TestProgressAtHalfOfATriangularWalkIsNearHalf(t *testing.T) {
	p := WalkProfile(triangularLen(), Entry, id(0))
	if got := prog(p, p.DurationMS/2); got < 488 || got > 512 {
		t.Errorf("p(T/2) = %d", got)
	}
}

// physics.rs:778 progress_in_triangular_decel_arm.
func TestProgressInTheTriangularDecelArm(t *testing.T) {
	p := WalkProfile(triangularLen(), Entry, id(0))
	p75 := prog(p, p.DurationMS*3/4)
	p60 := prog(p, p.DurationMS*3/5)
	if p75 < 500 || p75 >= 1000 {
		t.Errorf("p(0.75T) = %d", p75)
	}
	if p75 <= p60 {
		t.Errorf("p(0.75T) = %d not above p(0.6T) = %d", p75, p60)
	}
}

// physics.rs:801 progress_at_half_duration_trapezoidal.
func TestProgressAtHalfOfATrapezoidalWalk(t *testing.T) {
	p := WalkProfile(1200, Entry, id(0))
	if got := prog(p, p.DurationMS/2); got < 400 || got > 600 {
		t.Errorf("p(T/2) = %d", got)
	}
}

// physics.rs:813 cruise_plateau_has_constant_delta.
func TestTheCruisePlateauHasAConstantDelta(t *testing.T) {
	p := WalkProfile(1200, Entry, id(3))
	tA := uint64(p.VCruise / WalkAccel)
	start, end := tA+50, p.DurationMS-tA-50
	if start >= end {
		t.Fatalf("no cruise band: t_a=%d T=%d", tA, p.DurationMS)
	}
	step := (end - start) / 5
	if step == 0 {
		t.Fatal("band too narrow")
	}
	var deltas []int
	prev := prog(p, start)
	for i := uint64(1); i <= 5; i++ {
		cur := prog(p, start+i*step)
		deltas = append(deltas, cur-prev)
		prev = cur
	}
	for i, d := range deltas {
		if diff := d - deltas[0]; diff > 2 || diff < -2 {
			t.Errorf("delta[%d] = %d differs from delta[0] = %d", i, d, deltas[0])
		}
	}
}

// physics.rs:845-876 arrived_false_before_duration, arrived_false_during_pause,
// arrived_true_after_pause.
func TestArrivedOnlyAfterThePause(t *testing.T) {
	p := WalkProfile(600, Exit, id(4))
	for _, c := range []struct {
		at   uint64
		want bool
	}{
		{p.DurationMS - 1, false},
		{p.DurationMS, false},
		{p.DurationMS + p.PauseMS/2, false},
		{p.DurationMS + p.PauseMS, true},
	} {
		if got := WalkArrived(&p, c.at); got != c.want {
			t.Errorf("arrived at %d = %v, want %v", c.at, got, c.want)
		}
	}
}

// physics.rs:878 zero_length_no_panic.
func TestAZeroLengthWalkIsDone(t *testing.T) {
	p := WalkProfile(0, SnapBack, id(6))
	if got := WalkProgress(&p, 0); got != LegDone {
		t.Errorf("progress %d", got)
	}
	if !WalkArrived(&p, p.PauseMS) {
		t.Error("not arrived after its pause")
	}
}

func TestProfileInstant(t *testing.T) {
	if !(Profile{}).IsInstant() {
		t.Error("zero profile is not instant")
	}
	if WalkProfile(100, Entry, id(0)).IsInstant() {
		t.Error("a real walk is instant")
	}
}

// physics.rs:893 commute_intents_faster_than_wander_intents.
func TestCommuteIsFasterThanWander(t *testing.T) {
	a := id(9)
	d := func(in Intent) uint64 { return WalkProfile(800, in, a).DurationMS }
	if d(Entry) >= d(WanderOut) {
		t.Error("Entry not faster than WanderOut")
	}
	if d(Exit) >= d(WanderBack) {
		t.Error("Exit not faster than WanderBack")
	}
	if d(SnapBack) >= d(WanderOut) {
		t.Error("SnapBack not faster than WanderOut")
	}
}

// physics.rs:910 exit_uses_commute_speed.
func TestExitWalksAtTheEntrysSpeed(t *testing.T) {
	a := id(0)
	if math.Float32bits(WalkProfile(800, Entry, a).VCruise) != math.Float32bits(WalkProfile(800, Exit, a).VCruise) {
		t.Error("Exit and Entry cruise differ")
	}
}

// physics.rs:923 wander_out_and_back_use_same_speed.
func TestWanderOutAndBackShareASpeed(t *testing.T) {
	a := id(1)
	if math.Float32bits(WalkProfile(600, WanderOut, a).VCruise) != math.Float32bits(WalkProfile(600, WanderBack, a).VCruise) {
		t.Error("WanderOut and WanderBack cruise differ")
	}
}

// assertInvariants is physics.rs:960 assert_progress_invariants.
func assertInvariants(t *testing.T, p Profile, label string) {
	t.Helper()
	prev := WalkProgress(&p, 0)
	for i := uint64(1); i <= 36; i++ {
		cur := WalkProgress(&p, p.DurationMS*i/32)
		if cur < prev {
			t.Fatalf("%s: progress regressed at step %d: %d < %d", label, i, cur, prev)
		}
		prev = cur
	}
	if got := WalkProgress(&p, p.DurationMS); got != LegDone {
		t.Fatalf("%s: p(duration) = %d", label, got)
	}
}

// physics.rs:987 walk_progress_is_monotone_and_saturating and :997
// regime_boundary_lengths_keep_the_invariants, as a fixed sweep.
func TestWalkProgressIsMonotoneAndSaturating(t *testing.T) {
	for s := range 256 {
		a := agent.FromParts("prop", strconv.Itoa(s))
		for _, in := range allIntents {
			for i := uint64(1); i <= 4; i++ {
				l := uint32(rng.Draw(uint64(s), i) % 60001)
				assertInvariants(t, WalkProfile(l, in, a), fmt.Sprintf("seed %d intent %d len %d", s, in, l))
			}
			probe := WalkProfile(1, in, a)
			crit := float32(probe.VCruise*probe.VCruise) / probe.Accel
			base := int64(math.Round(float64(crit)))
			for d := int64(-3); d <= 3; d++ {
				l := uint32(max(base+d, 0))
				assertInvariants(t, WalkProfile(l, in, a), fmt.Sprintf("seed %d intent %d len %d (boundary)", s, in, l))
			}
		}
	}
}
