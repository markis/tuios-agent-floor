package walk

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// straight is a test router returning [from, to]; it counts NewLayout calls
// and records the last aim (walk/tests.rs `Straight`).
type straight struct {
	layouts int
	aim     layout.Point
}

func (s *straight) Route(_ *layout.Mask, from, to, aim layout.Point) []layout.Point {
	s.aim = aim
	return []layout.Point{from, to}
}

func (s *straight) NewLayout(layout.Bounds) { s.layouts++ }

func openMask(n int) *layout.Mask {
	return layout.NewMaskBuilder(n, n, layout.Bounds{W: n, H: n}).Freeze()
}

// l120 is pose/tests.rs:40-42 layout().
func l120(t *testing.T) *layout.Scene {
	t.Helper()
	four := 4
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(120, 96), &four, 0)
	if !ok {
		t.Fatal("no layout")
	}
	return s
}

// walk/tests.rs:460 snapshot_leg_profile_measures_the_routed_leg_plus_settles.
func TestALegsProfileMeasuresTheRoutedLegPlusItsSettle(t *testing.T) {
	m := openMask(64)
	id := agent.FromParts("test", "leg-profile")
	from, to, seat := layout.Point{X: 4, Y: 8}, layout.Point{X: 40, Y: 8}, layout.Point{X: 42, Y: 10}
	p := planner{router: &straight{}, motion: clock.Full}
	got := p.snapshotLegProfile(m, id, legPlan{from: from, to: to, settle: settle{end: &seat}, intent: physics.WanderOut})
	want := physics.WalkProfile(388, physics.WanderOut, id)
	if got.PathLenOctile != 388 || got.DurationMS != want.DurationMS {
		t.Fatalf("got len %d dur %d, want 388 / %d", got.PathLenOctile, got.DurationMS, want.DurationMS)
	}
	no := p.snapshotLegProfile(m, id, legPlan{from: from, to: to, intent: physics.WanderOut})
	if no.PathLenOctile != 360 {
		t.Fatalf("without the seat len = %d, want 360", no.PathLenOctile)
	}
}

// anim.rs:84 motions_take_time.
func TestUnderStillALegTakesNoTime(t *testing.T) {
	m := openMask(64)
	id := agent.FromParts("test", "leg-profile")
	seat := layout.Point{X: 42, Y: 10}
	leg := legPlan{from: layout.Point{X: 4, Y: 8}, to: layout.Point{X: 40, Y: 8}, settle: settle{end: &seat}, intent: physics.WanderOut}
	full := planner{router: &straight{}, motion: clock.Full}.snapshotLegProfile(m, id, leg)
	if got := (planner{router: &straight{}, motion: clock.Still}).snapshotLegProfile(m, id, leg); got != (physics.Profile{}) {
		t.Fatalf("Still = %+v, want zero", got)
	}
	if got := (planner{router: &straight{}, motion: clock.Calm}).snapshotLegProfile(m, id, leg); got != full {
		t.Fatalf("Calm = %+v, want Full's %+v", got, full)
	}
}

// pose/mod.rs:686 jitter_aim.
func TestJitterAim(t *testing.T) {
	for _, c := range []struct {
		id        agent.ID
		in, wants layout.Point
	}{
		{13, layout.Point{X: 10, Y: 10}, layout.Point{X: 10, Y: 6}},
		{8, layout.Point{X: 10, Y: 10}, layout.Point{X: 14, Y: 6}},
		{13, layout.Point{X: 3, Y: 2}, layout.Point{X: 3, Y: 0}},
	} {
		if got := jitterAim(c.id, c.in); got != c.wants {
			t.Errorf("jitterAim(%d, %v) = %v, want %v", c.id, c.in, got, c.wants)
		}
	}
}

// pose/mod.rs:700 route_jittered.
func TestRouteJitteredAimsAtTheJitteredGoal(t *testing.T) {
	r := &straight{}
	id := agent.ID(8)
	to := layout.Point{X: 30, Y: 20}
	routeJittered(r, openMask(64), id, layout.Point{X: 1, Y: 1}, to)
	if r.aim != jitterAim(id, to) {
		t.Fatalf("aim = %v, want %v", r.aim, jitterAim(id, to))
	}
}

// pose/tests.rs:976 desk_approach_cell_is_never_inside_the_blocked_desk.
func TestDeskApproachCellIsNeverInsideTheBlockedDesk(t *testing.T) {
	s := l120(t)
	def := layout.Def(worldtest.Office().Pack, layout.Desk)
	fp := def.Footprint
	gx, gy := def.GroundX.Offset(def.Visual.W, fp.W), def.GroundY.Offset(def.Visual.H, fp.H)
	anySome := false
	var facings []int
	for _, home := range s.HomeDesks {
		if !slices.Contains(facings, int(home.Facing)) {
			facings = append(facings, int(home.Facing))
		}
		chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, home.At, home.Facing, s.Inner)
		x0, y0 := home.At.X+gx, home.At.Y+gy
		pad := layout.ObstaclePadPx
		inPad := chair.X >= max(x0-pad, 0) && chair.X < x0+fp.W+pad && chair.Y >= max(y0-pad, 0) && chair.Y < y0+fp.H+pad
		if s.Walkable.Walkable(chair.X, chair.Y) == inPad {
			t.Errorf("desk %v facing %v: chair %v inPad=%v but walkable=%v", home.At, home.Facing, chair, inPad, !inPad)
		}
		if cell, ok := deskApproachCell(home, s); ok {
			anySome = true
			if !s.Walkable.Walkable(cell.X, cell.Y) {
				t.Errorf("approach cell %v for desk %v is not walkable", cell, home.At)
			}
			if cell == chair {
				t.Errorf("approach cell %v is the chair", cell)
			}
		}
	}
	if !anySome {
		t.Error("no desk has an approach cell")
	}
	if len(facings) < 2 {
		t.Errorf("only facings %v", facings)
	}
}

// pose/mod.rs:168 desk_leg_endpoint.
func TestDeskLegEndpoint(t *testing.T) {
	s := l120(t)
	for _, home := range s.HomeDesks {
		chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, home.At, home.Facing, s.Inner)
		to, seat := deskLegEndpoint(home, s)
		if cell, ok := deskApproachCell(home, s); ok {
			if to != cell || seat == nil || *seat != chair {
				t.Errorf("desk %v: got (%v, %v), want (%v, &%v)", home.At, to, seat, cell, chair)
			}
		} else if to != chair || seat != nil {
			t.Errorf("desk %v: got (%v, %v), want (%v, nil)", home.At, to, seat, chair)
		}
	}
}

// pose/mod.rs:209 exit_elapsed_ms.
func TestExitElapsedCompressesOnlyALongWalk(t *testing.T) {
	short := physics.Profile{DurationMS: 3000, PauseMS: 300}
	if got := exitElapsedMS(&short, 1000); got != 1000 {
		t.Errorf("short walk: %d, want 1000", got)
	}
	long := physics.Profile{DurationMS: 8400, PauseMS: 300}
	for _, c := range [][2]uint64{{1000, 2000}, {4200, 8400}} {
		if got := exitElapsedMS(&long, c[0]); got != c[1] {
			t.Errorf("long walk at %d: %d, want %d", c[0], got, c[1])
		}
	}
	if b := agent.ExitGrace.Milliseconds() - exitBudgetMarginMS; b != 4200 {
		t.Errorf("budget = %d", b)
	}
}

// pose/pure.rs:52 arriving.
func TestArrivingKeysOnTheEntryWindow(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	if _, ok := arriving(&agent.Slot{}, now); ok {
		t.Error("no ArrivedAt must be false")
	}
	at := func(d time.Duration) *agent.Slot { a := now.Add(-d); return &agent.Slot{ArrivedAt: &a} }
	if got, ok := arriving(at(3999*time.Millisecond), now); !ok || !got.Equal(now.Add(-3999*time.Millisecond)) {
		t.Errorf("3999 ms: %v %v", got, ok)
	}
	if _, ok := arriving(at(4000*time.Millisecond), now); ok {
		t.Error("4000 ms must be false")
	}
	if _, ok := arriving(at(-time.Second), now); !ok {
		t.Error("a clock set back must be true")
	}
}
