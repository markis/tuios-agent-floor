package scene

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/paint"
	"tuios-office/internal/scene/pix"
)

// liftedDesks is the most desks the lifted floors' test seats an agent at.
const liftedDesks = 12

// liftedOffice is agents at work at floor's first desks, up to liftedDesks, and
// one idle, who rests at a stop when it wanders: at the desk after them where
// the floor has one, else at the last of them.
func liftedOffice(desks int) *agent.Scene {
	slot := func(desk int, state agent.Activity) *agent.Slot {
		return &agent.Slot{
			ID: agent.FromParts("claude-code", fmt.Sprintf("/lifted/%d.jsonl", desk)), Source: "claude-code",
			State: state, StateStartedAt: nightfall, CreatedAt: nightfall, LastEventAt: nightfall,
			Desk: &agent.FloorDesk{Index: desk},
		}
	}
	working := min(desks, liftedDesks)
	idle := working
	if idle == desks {
		working, idle = working-1, working-1
	}
	var slots []*agent.Slot
	for d := range working {
		slots = append(slots, slot(d, editing()))
	}
	return peopled(append(slots, slot(idle, agent.IdleActivity()))...)
}

// engineShowing is a test engine that draws s as floor 0 of its pane, through
// the engine's layout cache, the seam TestABuiltFloorPaintsAndWalks uses.
func engineShowing(t *testing.T, s *layout.Scene) *Engine {
	t.Helper()
	e := testEngine(t)
	e.layouts = []cachedLayout{{key: layoutKey{viewport: layout.Full(s.BufW, s.BufH), floor: 0}, scene: s}}
	return e
}

// contextAt is e's frame of floor 0 of office on s at at, stepping it there.
func contextAt(t *testing.T, e *Engine, s *layout.Scene, office *agent.Scene, at time.Time) *paint.Context {
	t.Helper()
	ctx, _, ok := e.contextOf(sized(live(0, at, office), s.BufW, s.BufH))
	if !ok || ctx.Scene != s {
		t.Fatalf("at %v the engine does not draw the scene it was given", at)
	}
	return ctx
}

// painted is ctx's frame, painted.
func painted(ctx *paint.Context) *pix.Buffer {
	buf := pix.NewBuffer(ctx.Scene.BufW, ctx.Scene.BufH, pix.RGB{})
	paint.Frame(ctx, buf)
	return buf
}

// pixelsDiffer is where two frames first differ and how many pixels do; "" for
// none.
func pixelsDiffer(a, b *pix.Buffer) string {
	if a.W() != b.W() || a.H() != b.H() {
		return fmt.Sprintf("%dx%d against %dx%d", a.W(), a.H(), b.W(), b.H())
	}
	first, n := -1, 0
	for i, c := range a.Pix() {
		if c != b.Pix()[i] {
			if first < 0 {
				first = i
			}
			n++
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d pixels, the first (%d,%d): %v today, %v built", n, first%a.W(), first/a.W(), a.Pix()[first], b.Pix()[first])
}

// A floor lifted out of today's office and built back paints today's pixels. On
// floors 0 to 9 at the three reference panes and 300x200, with agents at work at
// every desk up to 12 and one idle, two engines, one showing today's office and
// one Build(Lift(today)), are stepped a second at a time from nightfall: their
// frames are the same at nightfall, every 10 seconds after while nobody rests at
// a stop, and at the first instant someone does, within 30 minutes.
func TestALiftedFloorPaintsTodaysPixels(t *testing.T) {
	cases, rested := 0, 0
	for _, v := range []layout.Viewport{layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148), layout.Full(300, 200)} {
		for floor := range 10 {
			name := fmt.Sprintf("%dx%d floor %d", v.Size.W, v.Size.H, floor)
			today, ok := layout.Compute(v, nil, layout.FloorSeed(floor))
			if !ok {
				t.Fatalf("%s: premise: today's office lays out", name)
			}
			built, err := layout.Build(layout.Lift(today))
			if err != nil {
				t.Errorf("%s: the lifted floor does not build: %v", name, err)
				continue
			}
			cases++
			office := liftedOffice(len(today.HomeDesks))
			et, eb := engineShowing(t, today), engineShowing(t, built)
			for at := nightfall; !at.After(nightfall.Add(30 * time.Minute)); at = at.Add(time.Second) {
				ctx := contextAt(t, et, today, office, at)
				other := contextAt(t, eb, built, office, at)
				resting := slices.Contains(ctx.Busy, true)
				if !resting && at.Sub(nightfall)%(10*time.Second) != 0 {
					continue
				}
				if d := pixelsDiffer(painted(ctx), painted(other)); d != "" {
					t.Errorf("%s at %v (%d figures, someone resting %t): the frames differ in %s",
						name, at.Sub(nightfall), len(ctx.Figures), resting, d)
					break
				}
				if resting {
					rested++
					break
				}
			}
		}
	}
	t.Logf("%d floors painted, %d of them with someone resting at a stop", cases, rested)
	if rested < cases/2 {
		t.Errorf("premise: someone rests at a stop on only %d of %d floors", rested, cases)
	}
}
