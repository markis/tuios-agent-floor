package scene

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

const paintFrame = time.Second / 30

// nightfall is an instant the lamps are lit at.
var nightfall = time.Date(2026, 1, 2, 23, 0, 0, 0, time.UTC)

// live is a live frame of floor i at now, of an office of agents.
func live(i int, now time.Time, agents *agent.Scene) *Input {
	in := inputAt(168, 116)
	in.Settled, in.Floor, in.Agents, in.Timing = false, i, agents, clock.Full.Timing(now)
	return in
}

// still is in's frame as a still shows it.
func still(in *Input) *Input {
	c := *in
	c.Settled = true
	return &c
}

// seated is an agent in state at desk index of floor 0.
func seated(name string, index int, state agent.Activity) *agent.Slot {
	return &agent.Slot{
		ID: agent.FromParts("claude-code", name), Source: "claude-code", State: state, StateStartedAt: nightfall,
		CreatedAt: nightfall, LastEventAt: nightfall, Desk: &agent.FloorDesk{Index: index},
	}
}

func editing() agent.Activity { return agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit}) }

// exiting is s gone from the office by nightfall: its exit window began
// agent.ExitGrace before, so it has walked out to the elevator.
func exiting(s *agent.Slot) *agent.Slot {
	s.ExitingAt = new(nightfall.Add(-agent.ExitGrace))
	return s
}

func peopled(slots ...*agent.Slot) *agent.Scene {
	s := agent.UniformScene(16)
	for _, sl := range slots {
		s.Agents[sl.ID] = sl
	}
	return s
}

// shown is the room's light of one frame.
type shown struct {
	// lamp is how lit the floor lamp is, of what it is when the room is.
	lamp float32
	neon light.NeonLevels
}

// shownBy steps e to in and tells its light.
func shownBy(t *testing.T, e *Engine, in *Input) shown {
	t.Helper()
	ctx, _, ok := e.contextOf(in)
	if !ok || len(ctx.Lights.FloorLamps) != 1 {
		t.Fatal("no office with a lamp")
	}
	return shown{ctx.Lights.FloorLamps[0].Strength / (0.55 * ctx.Moment.Tones.Darkness), ctx.Lights.NeonLevels}
}

// todays has e lay in's floor out as today's office (layout.Compute) wherever
// its layout cache lacks that floor, as the engine did before the office files
// were the office with no layout chosen, through the cache seam engineShowing
// uses. The light tests read the one floor lamp today's office has on every
// floor at 168x116, where the open-plan office file (floors 2 and 9) has two.
func todays(t *testing.T, e *Engine, in *Input) *Input {
	t.Helper()
	key := layoutKey{e.pack, in.Layout, in.Viewport, in.Floor}
	if slices.ContainsFunc(e.layouts, func(c cachedLayout) bool { return c.key == key }) {
		return in
	}
	s, ok := layout.Compute(worldtest.Office().Pack, in.Viewport, nil, layout.FloorSeed(in.Floor))
	if !ok {
		t.Fatalf("floor %d: today's office does not lay out at %v", in.Floor, in.Viewport.Size)
	}
	if len(e.layouts) == layoutCacheSize {
		e.layouts = append(e.layouts[:0], e.layouts[1:]...)
	}
	e.layouts = append(e.layouts, cachedLayout{key, s})
	return in
}

// sign is the office theme's sign, whose moods its room shows.
func sign() *world.Neon { return worldtest.Office().Parts.Sign.Neon }

// lit is the light of a lit floor whose sign is at l.
func lit(l world.NeonLevels) shown { return shown{1, light.NeonLevels(l)} }

// dark is the light of a floor that has been vacant for long.
func dark() shown { return shown{0.10, light.NeonLevels(sign().Vacant)} }

func (s shown) is(want shown) bool {
	if s.neon == light.NeonLevels(sign().Flash) {
		s.neon = light.NeonLevels(sign().Vacant)
	}
	return math.Abs(float64(s.lamp-want.lamp)) < 1e-6 && s.neon == want.neon
}

// A fresh office is lit, whoever is in it; an empty one is dimmed 5 s on, and ends
// as the still of it, pixel for pixel.
func TestAnEmptyOfficeIsLitAtFirstAndEndsAsItsStill(t *testing.T) {
	e := testEngine(t)
	// At rest, so that nothing but the room's light is in what changes.
	at := func(i int) *Input {
		in := live(0, nightfall, nil)
		in.Timing = clock.Still.Timing(nightfall.Add(time.Duration(i) * 200 * time.Millisecond))
		return in
	}
	var first, last Frame
	for i := range 61 {
		f, ok := e.Render(at(i))
		if !ok {
			t.Fatal("too small")
		}
		if last = f; i == 0 {
			first = f
		}
		// 25 steps of 200 ms are the 5 s it stays lit, and its light eases from there.
		if same := slices.Equal(f.Pixels.Pix(), first.Pixels.Pix()); i <= 25 && !same || i > 26 && same {
			t.Fatalf("%d ms in, the office is as it was at first: %v", i*200, same)
		}
	}
	want, _ := testEngine(t).Render(still(at(60)))
	if !slices.Equal(last.Pixels.Pix(), want.Pixels.Pix()) {
		t.Error("it does not end as its still")
	}
	if slices.Equal(first.Pixels.Pix(), want.Pixels.Pix()) {
		t.Error("the still of an empty office is lit")
	}
}

// What is in a room is what it is lit for: anybody at all for its lamps, those who
// stay for its sign.
func TestTheRoomFollowsWhoIsInIt(t *testing.T) {
	edits := func() *agent.Slot { return seated("edits", 0, editing()) }
	idles := seated("idles", 1, agent.IdleActivity())
	waits := seated("waits", 1, agent.RequiresActionActivity(nil))
	for _, tc := range []struct {
		name   string
		agents *agent.Scene
		want   shown
	}{
		{"nil", nil, dark()},
		{"nobody", peopled(), dark()},
		{"one waits", peopled(edits(), waits), lit(sign().Alert)},
		{"one works", peopled(edits(), idles), lit(sign().Running)},
		{"one idles", peopled(idles), lit(sign().Calm)},
		{"one leaves", peopled(exiting(edits())), lit(sign().Calm)},
		{"one leaves, one idles", peopled(exiting(edits()), idles), lit(sign().Calm)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := testEngine(t)
			if got := shownBy(t, e, still(live(0, nightfall, tc.agents))); !got.is(tc.want) {
				t.Errorf("a still of it: %+v, want %+v", got, tc.want)
			}
			at := nightfall
			got := shownBy(t, e, live(0, at, tc.agents))
			if !got.is(shown{1, tc.want.neon}) && !got.is(lit(sign().Calm)) {
				t.Errorf("at first: %+v", got)
			}
			for range 100 {
				at = at.Add(125 * time.Millisecond)
				got = shownBy(t, e, live(0, at, tc.agents))
			}
			if !got.is(tc.want) {
				t.Errorf("12.5 s in: %+v, want %+v", got, tc.want)
			}
		})
	}
}

// Port of S/floor/tests.rs: an agent unseated and one upstairs neither keep an
// empty floor lit nor light its sign.
func TestAOneFloorSessionStepsOnlyTheAgentsAtItsDesks(t *testing.T) {
	unseated, upstairs := seated("unseated", 0, editing()), seated("upstairs", 0, editing())
	unseated.Desk, upstairs.Desk = nil, &agent.FloorDesk{Floor: 1}
	whole := peopled(unseated, upstairs)
	e, empty := testEngine(t), testEngine(t)
	var got shown
	for i := range int(15 * time.Second / paintFrame) {
		at := nightfall.Add(paintFrame * time.Duration(i))
		got = shownBy(t, e, live(0, at, whole))
		if want := shownBy(t, empty, live(0, at, peopled())); got != want {
			t.Fatalf("frame %d: %+v, want %+v", i, got, want)
		}
	}
	if !got.is(dark()) {
		t.Errorf("the floor does not dim: %+v", got)
	}
	if got := shownBy(t, e, live(1, nightfall, whole)); !got.is(lit(sign().Running)) {
		t.Errorf("upstairs: %+v", got)
	}
}

// Port of S/lighting/tests.rs: one halo over each screen that is lit and faces us.
// The one of the reference's who walks to a desk here has walked out: a desk no one
// sits at lights no screen either way.
func TestAMonitorHaloHangsOverEachLitScreenOnly(t *testing.T) {
	e := testEngine(t)
	f, _ := e.Render(live(0, nightfall, nil))
	var north, south []int
	for i, d := range f.Layout.HomeDesks {
		if d.Facing == art.North {
			north = append(north, i)
		} else {
			south = append(south, i)
		}
	}
	if len(north) < 4 || len(south) < 1 {
		t.Fatalf("%d desks show us their screens, %d their monitors' backs", len(north), len(south))
	}
	spender := seated("lit", north[0], editing())
	spender.TokensUsed = 1 << 40 // a tower of paper on its desk is no light
	spender.LastUsage = &agent.UsageObservation{Delta: 1 << 20, SeenAt: nightfall}
	agents := peopled(
		spender,
		exiting(seated("leaving", north[1], editing())),
		seated("idle", north[2], agent.IdleActivity()),
		seated("waiting", north[3], agent.RequiresActionActivity(nil)),
		seated("back", south[0], editing()),
		seated("nowhere", len(f.Layout.HomeDesks), editing()),
		seated("below", -1, editing()),
	)
	for _, th := range worldtest.Variants() {
		for _, in := range []*Input{live(0, nightfall, agents), still(live(0, nightfall, agents))} {
			in.Theme = th
			ctx, _, _ := e.contextOf(in)
			at, fall := f.Layout.HomeDesks[north[0]].At, in.World.Parts.Light.Falloff
			want := []light.Emitter{{
				Kind: light.MonitorHalo, Strength: 0.8, Hue: th.ToolGlow.Edit,
				Light: light.Patch{
					Center: layout.Point{X: at.X + 6, Y: at.Y - 1}, W: fall.MonitorHaloW, H: fall.MonitorHaloH, Share: fall.MonitorHaloShare,
				},
			}}
			if !slices.Equal(ctx.Lights.MonitorHalos, want) {
				t.Errorf("%s: halos %+v, want %+v", th.Name, ctx.Lights.MonitorHalos, want)
			}
		}
	}
	// Another at work is another halo, in its own hue.
	agents.Agents[agent.FromParts("claude-code", "idle")].State = agent.RunningActivity(nil)
	ctx, _, _ := e.contextOf(live(0, nightfall, agents))
	th := inputAt(168, 116).Theme
	if h := ctx.Lights.MonitorHalos; len(h) != 2 || h[0].Hue != th.ToolGlow.Edit || h[1].Hue != th.ToolGlow.Default {
		t.Errorf("two at work: %+v", h)
	}
}

// The sign's halo is as strong as its light and the beat have it.
func TestTheSignsHaloBreathesOnTheBeat(t *testing.T) {
	work := peopled(seated("a", 0, editing()))
	strengths := make([]float32, 8)
	for i := range strengths {
		ctx, _, _ := testEngine(t).contextOf(live(0, nightfall.Add(time.Duration(i)*750*time.Millisecond), work))
		strengths[i] = ctx.Lights.Neon.Strength
	}
	if slices.Min(strengths) <= 0 || slices.Max(strengths)-slices.Min(strengths) < 0.05 {
		t.Errorf("over a breath the halo is of %v", strengths)
	}
	ctx, _, _ := testEngine(t).contextOf(live(0, nightfall, peopled(seated("a", 0, agent.RequiresActionActivity(nil)))))
	if ctx.Lights.Neon.Strength <= strengths[0] {
		t.Errorf("an alert sign's halo is of %v, a running one's %v", ctx.Lights.Neon.Strength, strengths[0])
	}
}

// A still leaves the rooms it does not show alone, and the one it does: the live
// frames go on as if it had not been drawn. Nor does a room's past show in a still.
func TestAStillLeavesTheLiveRoomsAlone(t *testing.T) {
	disturbed, left, stills := testEngine(t), testEngine(t), testEngine(t)
	work, rest := peopled(seated("a", 0, editing())), peopled(seated("a", 0, agent.IdleActivity()))
	const step = 100 * time.Millisecond
	at := nightfall
	for i := range 250 {
		at = at.Add(step)
		agents := []*agent.Scene{work, nil, nil, rest, work}[i/50]
		for fl := range 2 {
			in := live(fl, at, agents)
			got, want := shownBy(t, disturbed, in), shownBy(t, left, in)
			if got != want {
				t.Fatalf("frame %d of floor %d: %+v, want %+v", i, fl, got, want)
			}
			for k, other := range []*agent.Scene{nil, work, rest} {
				s := still(live(fl, at.Add(time.Duration(k-1)*time.Hour), other))
				if got, want := shownBy(t, disturbed, s), shownBy(t, stills, s); got != want {
					t.Fatalf("a still of frame %d: %+v, want %+v", i, got, want)
				}
			}
		}
	}
}

// Each floor has its own light: one that empties dims alone, one not yet seen is
// lit, and one that was not drawn for long shows its light at once.
func TestEachFloorKeepsItsOwnLight(t *testing.T) {
	e := testEngine(t)
	shownOn := func(in *Input) shown { t.Helper(); return shownBy(t, e, todays(t, e, in)) }
	upstairs := seated("a", 0, editing())
	upstairs.Desk.Floor = 1
	work := peopled(upstairs)
	at := nightfall
	for range int(12 * time.Second / paintFrame) {
		at = at.Add(paintFrame)
		if got := shownOn(live(1, at, work)); !got.is(lit(sign().Running)) {
			t.Fatalf("floor 1: %+v", got)
		}
		shownOn(live(0, at, work))
	}
	if got := shownOn(live(0, at, nil)); !got.is(dark()) {
		t.Errorf("floor 0: %+v", got)
	}
	for i := 2; i < agent.MaxFloors; i++ {
		if got := shownOn(live(i, at, nil)); !got.is(lit(sign().Calm)) {
			t.Errorf("floor %d, not seen before: %+v", i, got)
		}
	}
	// A minute on floor 1: it dims as it was seen to empty, and lights at once.
	at = at.Add(time.Minute)
	if got := shownOn(live(0, at, nil)); !got.is(dark()) {
		t.Errorf("floor 0, a minute on: %+v", got)
	}
	at = at.Add(time.Minute)
	if got := shownOn(live(0, at, peopled(upstairs, seated("b", 0, editing())))); !got.is(lit(sign().Running)) {
		t.Errorf("floor 0, refilled meanwhile: %+v", got)
	}
}

// A building has ten floors: one past them has no light of its own to keep, and is
// drawn as a still.
func TestAFloorPastTheTenthIsDrawnAsAStill(t *testing.T) {
	e := testEngine(t)
	shownOn := func(in *Input) shown { t.Helper(); return shownBy(t, e, todays(t, e, in)) }
	for _, i := range []int{-1, agent.MaxFloors, agent.MaxFloors + 5} {
		for range 3 {
			if got := shownOn(live(i, nightfall, nil)); got != shownOn(still(live(i, nightfall, nil))) || !got.is(dark()) {
				t.Errorf("floor %d: %+v", i, got)
			}
		}
	}
	for i := range agent.MaxFloors {
		if got := shownOn(live(i, nightfall, nil)); !got.is(lit(sign().Calm)) {
			t.Errorf("floor %d: %+v", i, got)
		}
	}
}

// A floor's light is its own whatever size it is drawn at; a screen too small for
// an office is no look at it.
func TestAFloorsLightOutlivesAResizeAndNoOfficeIsNoLook(t *testing.T) {
	e := testEngine(t)
	work := peopled(seated("a", 0, editing()))
	sized := func(w, h int, after time.Duration, agents *agent.Scene) *Input {
		in := live(0, nightfall.Add(after), agents)
		in.Viewport = layout.Full(w, h)
		return in
	}
	shownBy(t, e, sized(168, 116, 0, work))
	if _, ok := e.Render(sized(10, 10, time.Second, nil)); ok {
		t.Fatal("a 10x10 viewport rendered")
	}
	// Emptied at 2 s, as far as it was looked at: not at 1 s.
	shownBy(t, e, sized(168, 116, 2*time.Second, nil))
	if got := shownBy(t, e, sized(168, 116, 6900*time.Millisecond, nil)); !got.is(lit(sign().Calm)) {
		t.Errorf("4.9 s emptied: %+v", got)
	}
	if got := shownBy(t, e, sized(226, 148, 20*time.Second, nil)); !got.is(dark()) {
		t.Errorf("18 s emptied, at another size: %+v", got)
	}
	if got := shownBy(t, e, sized(120, 80, 20*time.Second+paintFrame, nil)); !got.is(dark()) {
		t.Errorf("at a third: %+v", got)
	}
}

// Rendering reads the agents and changes none of them.
func TestRenderingLeavesTheAgentsAlone(t *testing.T) {
	agents := peopled(
		seated("a", 0, editing()), seated("b", 2, editing()), exiting(seated("c", 3, agent.IdleActivity())),
		seated("d", 99, agent.RequiresActionActivity(nil)),
	)
	whole := func() string {
		var sb strings.Builder
		dump(&sb, reflect.ValueOf(agents), map[uintptr]bool{})
		return sb.String()
	}
	before := whole()
	if len(before) < 500 {
		t.Fatalf("dump is only %d bytes", len(before))
	}
	e := testEngine(t)
	for i := range 20 {
		in := live(i%3, nightfall.Add(time.Duration(i)*time.Second), agents)
		in.Settled = i%4 == 0
		if _, ok := e.Render(in); !ok {
			t.Fatal("too small")
		}
		if whole() != before {
			t.Fatalf("frame %d changed the agents", i)
		}
	}
}

// The same frames in the same order are the same pixels: what the engine keeps
// goes by its input alone.
func TestTheSameFramesInOrderAreTheSamePixels(t *testing.T) {
	a, b := testEngine(t), testEngine(t)
	work := peopled(seated("a", 2, editing()), seated("b", 3, agent.RequiresActionActivity(nil)))
	for i, agents := range []*agent.Scene{nil, work, work, nil, nil, nil, work} {
		in := live(0, nightfall.Add(time.Duration(i*i)*700*time.Millisecond), agents)
		f, _ := a.Render(in)
		g, _ := b.Render(in)
		if !slices.Equal(f.Pixels.Pix(), g.Pixels.Pix()) {
			t.Errorf("frame %d differs", i)
		}
	}
	// Frames of one beat and one instant are one picture.
	at := nightfall.Add(time.Minute)
	f, _ := a.Render(live(0, at, work))
	g, _ := a.Render(live(0, at, work))
	if !slices.Equal(f.Pixels.Pix(), g.Pixels.Pix()) {
		t.Errorf("two frames at %v differ", at)
	}
}
