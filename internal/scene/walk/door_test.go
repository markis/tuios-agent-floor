package walk

import (
	"testing"

	"tuios-agent-floor/internal/scene/clock"
)

// sim/anchors.rs:260-279 door_at.
func TestDoorAt(t *testing.T) {
	for _, c := range []struct {
		elapsed uint64
		want    int
	}{{0, 1}, {99, 1}, {100, 2}, {199, 2}, {200, 2}, {4300, 2}, {4301, 1}, {4400, 1}, {4401, 0}} {
		if got := doorAt(c.elapsed, 4500); got != c.want {
			t.Errorf("doorAt(%d, 4500) = %d, want %d", c.elapsed, got, c.want)
		}
	}
}

// pose/tests.rs:102-106 the_entry_walk_keys_on_arrival_not_age (door half).
func TestTheDoorOpensForAnArrivalAndStaysShutForOneAlreadyIn(t *testing.T) {
	l := l120(t)
	if got := NewFloor(stub()).Step(l, sceneOf(runningSlot(t0)), at(1000), clock.Full).Door; got != 2 {
		t.Fatalf("door %d for an arrival, want 2", got)
	}
	none := runningSlot(t0)
	none.ArrivedAt = nil
	if got := NewFloor(stub()).Step(l, sceneOf(none), at(1000), clock.Full).Door; got != 0 {
		t.Fatalf("door %d for one already in, want 0", got)
	}
}

// sim/mod.rs:420-425: a leg that walked no door (INSTANT, as under Still)
// opens none.
func TestUnderStillTheDoorStaysShut(t *testing.T) {
	l := l120(t)
	in := NewFloor(stub())
	if got := in.Step(l, sceneOf(runningSlot(t0)), at(150), clock.Still).Door; got != 0 {
		t.Errorf("arrival under Still: door %d", got)
	}
	out := NewFloor(stub())
	if got := out.Step(l, sceneOf(exitingSlot(t0, at(-60_000))), at(150), clock.Still).Door; got != 0 {
		t.Errorf("leaver under Still: door %d", got)
	}
}

// sim/anchors.rs:225-258: a leaver's window is the exit grace.
func TestTheDoorClosesAsTheLeaverGoes(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	as := sceneOf(exitingSlot(t0, at(-60_000)))
	for _, c := range []struct {
		ms   int64
		want int
	}{{150, 2}, {1000, 2}, {4350, 1}, {4450, 0}} {
		if got := f.Step(l, as, at(c.ms), clock.Full).Door; got != c.want {
			t.Errorf("at +%dms: door %d, want %d", c.ms, got, c.want)
		}
	}
}

// floor/mod.rs:279-304, 747, 364-372: the clamp is the longest walk in flight.
func TestTheArrivalsWindowIsTheLongestWalkInFlight(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	as := sceneOf(runningSlot(t0))
	f.Step(l, as, t0, clock.Full)
	e := f.walks[snapID].entry
	w := e.profile.DurationMS + e.profile.PauseMS
	if f.doorMaxMS != w || w == 0 {
		t.Fatalf("doorMaxMS %d, want the entry's %d", f.doorMaxMS, w)
	}
	if got := f.Step(l, as, at(int64(w)-150), clock.Full).Door; got != 1 {
		t.Errorf("door %d 150ms before the window ends, want 1", got)
	}
	f.Step(l, as, at(int64(w)+1), clock.Full)
	if f.doorMaxMS != 0 {
		t.Errorf("doorMaxMS %d past the walk, want 0", f.doorMaxMS)
	}
}
