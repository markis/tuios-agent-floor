package scene

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/paint"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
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

// engineShowing is a test engine that draws s as floor 0 of pane v, through the
// engine's layout cache, the seam TestABuiltFloorPaintsAndWalks uses.
func engineShowing(t *testing.T, v layout.Viewport, s *layout.Scene) *Engine {
	t.Helper()
	e := testEngine(t)
	e.layouts = []cachedLayout{{key: layoutKey{pack: e.pack, viewport: v, floor: 0}, scene: s}}
	return e
}

// contextAt is e's frame of floor 0 of office on s, pane v, at at, stepping it
// there.
func contextAt(t *testing.T, e *Engine, v layout.Viewport, s *layout.Scene, office *agent.Scene, at time.Time) *paint.Context {
	t.Helper()
	in := live(0, at, office)
	in.Viewport = v
	ctx, _, ok := e.contextOf(in)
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

// liftedPixelCase is one of today's offices the pixel test paints: its pane,
// floor and desk cap (nil, none).
type liftedPixelCase struct {
	v        layout.Viewport
	floor    int
	maxDesks *int
}

func (c liftedPixelCase) String() string {
	s := fmt.Sprintf("%dx%d", c.v.Size.W, c.v.Size.H)
	if c.v.Insets != (layout.Insets{}) {
		s += fmt.Sprintf(" insets %v", c.v.Insets)
	}
	s = fmt.Sprintf("%s floor %d", s, c.floor)
	if c.maxDesks != nil {
		s += fmt.Sprintf(" at most %d desks", *c.maxDesks)
	}
	return s
}

// liftedPixelCases is floors 0 to 9 at the three reference panes, 300x200 and
// 226x150 inset on every side, and floor 2 at 168x116 seating at most 5 desks.
func liftedPixelCases() []liftedPixelCase {
	var cs []liftedPixelCase
	for _, v := range []layout.Viewport{
		layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148), layout.Full(300, 200),
		{Size: layout.Size{W: 226, H: 150}, Insets: layout.Insets{Top: 3, Right: 5, Bottom: 4, Left: 6}},
	} {
		for floor := range 10 {
			cs = append(cs, liftedPixelCase{v, floor, nil})
		}
	}
	five := 5
	return append(cs, liftedPixelCase{layout.Full(168, 116), 2, &five})
}

// A floor lifted out of today's office and built back paints today's pixels. On
// each of liftedPixelCases, with agents at work at every desk up to 12 and one
// idle, two engines, one showing today's office and one Build(Lift(today)), are
// stepped a second at a time from nightfall: their frames are the same at
// nightfall, every 10 seconds after while nobody rests at a stop, and at the
// first instant someone does, within 30 minutes.
func TestALiftedFloorPaintsTodaysPixels(t *testing.T) {
	cases, rested := 0, 0
	for _, c := range liftedPixelCases() {
		today, ok := layout.Compute(worldtest.Office().Pack, c.v, c.maxDesks, layout.FloorSeed(c.floor))
		if !ok {
			t.Fatalf("%v: premise: today's office lays out", c)
		}
		if c.maxDesks != nil && len(today.HomeDesks) != *c.maxDesks {
			t.Fatalf("%v: premise: today's office seats %d desks, its cap", c, len(today.HomeDesks))
		}
		built, err := layout.Build(layout.Lift(today))
		if err != nil {
			t.Errorf("%v: the lifted floor does not build: %v", c, err)
			continue
		}
		cases++
		office := liftedOffice(len(today.HomeDesks))
		et, eb := engineShowing(t, c.v, today), engineShowing(t, c.v, built)
		for at := nightfall; !at.After(nightfall.Add(30 * time.Minute)); at = at.Add(time.Second) {
			ctx := contextAt(t, et, c.v, today, office, at)
			other := contextAt(t, eb, c.v, built, office, at)
			resting := slices.Contains(ctx.Busy, true)
			if !resting && at.Sub(nightfall)%(10*time.Second) != 0 {
				continue
			}
			if d := pixelsDiffer(painted(ctx), painted(other)); d != "" {
				t.Errorf("%v at %v (%d figures, someone resting %t): the frames differ in %s",
					c, at.Sub(nightfall), len(ctx.Figures), resting, d)
				break
			}
			if resting {
				rested++
				break
			}
		}
	}
	t.Logf("%d floors painted, %d of them with someone resting at a stop", cases, rested)
	if rested < cases/2 {
		t.Errorf("premise: someone rests at a stop on only %d of %d floors", rested, cases)
	}
}
