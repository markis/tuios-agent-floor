package figure

import (
	"fmt"
	"math"
	"math/big"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/rng"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world/worldtest"
)

var rigNow = time.Unix(1_700_000_000, 0)

// sharedPack is the bundled pack, for tests that leave it as it is.
var sharedPack = sync.OnceValues(art.LoadBundled)

// bareOffice is an office with nothing at its edges.
var bareOffice = layout.Bounds{W: 4000, H: 4000}

var facings = []art.Facing{art.North, art.South, art.East, art.West}

func officeOf(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(art.Bundled(), layout.Full(160, 96), nil, 0)
	if !ok {
		t.Fatal("160x96 lays out no office")
	}
	return s
}

// oneDesk is an office of one desk and nothing else, the office pack's.
func oneDesk(at layout.Point, f art.Facing, inner layout.Bounds) *layout.Scene {
	return (&layout.Scene{HomeDesks: []layout.HomeDesk{{At: at, Facing: f}}, Inner: inner}).WithPack(art.Bundled())
}

func atDesk(id agent.ID, desk int, state agent.Activity) *agent.Slot {
	s := makeSlot(id, state)
	s.Desk = &agent.FloorDesk{Index: desk}
	s.CreatedAt, s.StateStartedAt, s.LastEventAt, s.ArrivedAt = rigNow, rigNow, rigNow, new(rigNow)
	return s
}

// everyDesk is an agent in state at each desk of s, with the desk's index as its
// place among them.
func everyDesk(s *layout.Scene, state agent.Activity) []*agent.Slot {
	slots := make([]*agent.Slot, len(s.HomeDesks))
	for i := range slots {
		slots[i] = atDesk(idOf(fmt.Sprintf("/desk/%d.jsonl", i)), i, state)
	}
	return slots
}

func inputOf(t *testing.T, s *layout.Scene, now time.Time, m clock.Motion, slots ...*agent.Slot) *Input {
	t.Helper()
	pack, err := sharedPack()
	if err != nil {
		t.Fatal(err)
	}
	floor := agent.UniformScene(16)
	for _, sl := range slots {
		floor.Agents[sl.ID] = sl
	}
	w := worldtest.Office()
	return &Input{
		Scene: s, Pack: pack, Theme: theme.All()[0], Figures: &w.Figures, Signals: &w.Signals,
		Agents: floor, Now: now, Beat: m.Beat(now), Motion: m,
	}
}

// at is in at another instant.
func (in *Input) at(now time.Time) *Input {
	c := *in
	c.Now, c.Beat = now, in.Motion.Beat(now)
	return &c
}

// on is in on a beat of its own.
func (in *Input) on(b clock.Beat) *Input {
	c := *in
	c.Beat = b
	return &c
}

func onlyOne(t *testing.T, in *Input) Placement {
	t.Helper()
	ps := Place(in)
	if len(ps) != 1 {
		t.Fatalf("%d are drawn, want one", len(ps))
	}
	return ps[0]
}

func kindsOf(p *Placement) []EffectKind {
	kinds := make([]EffectKind, len(p.Effects))
	for i := range p.Effects {
		kinds[i] = p.Effects[i].Kind
	}
	return kinds
}

// remainderOf is (a + b) % m past what a word holds.
func remainderOf(a, b, m uint64) uint64 {
	sum := new(big.Int).Add(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
	return sum.Mod(sum, new(big.Int).SetUint64(m)).Uint64()
}

// breathOf is how far up the breath lifts id on a beat at ms.
func breathOf(id agent.ID, ms uint64) int {
	if remainderOf(ms, uint64(id)%4500, 4500) < 2250 {
		return 0
	}
	return 1
}

// seatColumn is the column a desk's seat is centered on.
func seatColumn(desk layout.Point, inner layout.Bounds) int {
	return desk.X + 14/2 + int(rng.SplitMix64(uint64(desk.X-inner.X)<<32|uint64(desk.Y))%5) - 2
}

func facingDesk(t *testing.T, s *layout.Scene, f art.Facing) int {
	t.Helper()
	i := slices.IndexFunc(s.HomeDesks, func(d layout.HomeDesk) bool { return d.Facing == f })
	if i < 0 {
		t.Fatalf("no desk faces %d", f)
	}
	return i
}

func TestAnAgentIsDrawnAtItsDeskInItsStatesPose(t *testing.T) {
	s := officeOf(t)
	glow := &theme.All()[0].ToolGlow
	running := func(k agent.ToolKind) agent.Activity { return agent.RunningActivity(&agent.ToolUse{Kind: k}) }
	// ids whose z is not at rest
	even, odd := agent.ID(1000), agent.ID(1001)
	z, mark := []EffectKind{SleepZ}, []EffectKind{RequiresActionMark}
	for _, c := range []struct {
		name        string
		id          agent.ID
		state       agent.Activity
		front, back art.Piece
		glow        *pix.RGB
		wants       []EffectKind
		h           int
	}{
		{"idle, even", even, agent.IdleActivity(), art.SeatedSleeping, art.SeatedBack, nil, z, 10},
		{"idle, odd", odd, agent.IdleActivity(), art.SeatedSleepingAlt, art.SeatedBack, nil, z, 10},
		{"editing", even, running(agent.ToolEdit), art.Typing, art.TypingBack, &glow.Edit, nil, 11},
		{"reading", even, running(agent.ToolRead), art.Typing, art.TypingBack, &glow.Read, nil, 11},
		{"delegating", even, running(agent.ToolTask), art.Typing, art.TypingBack, &glow.Agent, nil, 11},
		{"thinking", odd, agent.RunningActivity(nil), art.Typing, art.TypingBack, &glow.Default, nil, 11},
		{"waiting", odd, agent.RequiresActionActivity(nil), art.Seated, art.SeatedBack, nil, mark, 10},
		{"waiting, told why", even, agent.RequiresActionActivity(new("perm")), art.Seated, art.SeatedBack, nil, mark, 10},
	} {
		seen := map[art.Facing]bool{}
		for i, desk := range s.HomeDesks {
			seen[desk.Facing] = true
			in := inputOf(t, s, rigNow, clock.Full, atDesk(c.id, i, c.state))
			p := onlyOne(t, in)
			piece, row, top, badge := c.front, desk.At.Y+4, desk.At.Y-8, desk.At.Y-8
			if desk.Facing == art.North {
				piece, row, top, badge = c.back, desk.At.Y+12, desk.At.Y, desk.At.Y-3
			}
			x := seatColumn(desk.At, s.Inner) - 4
			want := Placement{
				ID: c.id, SortRow: row, Piece: piece, Frame: p.Frame,
				TopLeft:     layout.Point{X: x, Y: top - breathOf(c.id, in.Beat.MS())},
				LabelAnchor: layout.Point{X: x + 4, Y: badge},
				Glow:        c.glow, Effects: p.Effects, Desk: i,
			}
			if !reflect.DeepEqual(p, want) {
				t.Errorf("%s at desk %d, facing %d:\n%+v, want\n%+v", c.name, i, desk.Facing, p, want)
			}
			if got := kindsOf(&p); !slices.Equal(got, c.wants) {
				t.Errorf("%s at desk %d carries %v, want %v", c.name, i, got, c.wants)
			}
			if c.glow == nil && p.Frame != 0 {
				t.Errorf("%s at desk %d shows frame %d", c.name, i, p.Frame)
			}
			if f := in.Pack.Piece(p.Piece).FrameAt(p.Frame); f.W() != 8 || f.H() != c.h {
				t.Errorf("%s is %dx%d, want 8x%d", p.Piece.Name(), f.W(), f.H(), c.h)
			}
		}
		if !seen[art.North] || !seen[art.South] {
			t.Fatalf("the sweep must cover both facings, saw %v", seen)
		}
	}
}

// Ports of S/pose/tests.rs.

// An unseated agent, or one at a desk past this layout's, is drawn nowhere. One
// at a desk below the first is of this port alone: the reference's is unsigned.
func TestDeriveWithRoutingReturnsNoneWithoutADeskInTheLayout(t *testing.T) {
	s := officeOf(t)
	n := len(s.HomeDesks)
	for _, d := range []*agent.FloorDesk{
		nil, {Index: 999}, {Index: n}, {Index: math.MaxInt}, {Index: -1}, {Index: -n}, {Index: math.MinInt},
	} {
		for _, state := range []agent.Activity{agent.RunningActivity(nil), agent.IdleActivity(), agent.RequiresActionActivity(nil)} {
			nowhere := atDesk(1, 0, state)
			nowhere.Desk = d
			nowhere.TokensUsed, nowhere.LastUsage = 1<<40, &agent.UsageObservation{Delta: 1 << 40, SeenAt: rigNow}
			in := inputOf(t, s, rigNow, clock.Full, nowhere)
			if ps := Place(in); len(ps) != 0 {
				t.Errorf("at desk %+v of %d: drawn as %+v", d, n, ps)
			}
			bare := Desks(inputOf(t, s, rigNow, clock.Full))
			if got := Desks(in); !reflect.DeepEqual(got, bare) {
				t.Errorf("at desk %+v of %d the desks show %+v", d, n, got)
			}
		}
	}
	last := atDesk(1, n-1, agent.IdleActivity())
	if p := onlyOne(t, inputOf(t, s, rigNow, clock.Full, last)); p.Desk != n-1 {
		t.Errorf("at the last desk it is drawn at %d", p.Desk)
	}
	if ps := Place(inputOf(t, &layout.Scene{Inner: bareOffice}, rigNow, clock.Full, atDesk(1, 0, agent.IdleActivity()))); len(ps) != 0 {
		t.Errorf("drawn at a desk of no office: %+v", ps)
	}
}

func TestRequiresActionStateStaysSeatedAndLetsTheBubbleSaySo(t *testing.T) {
	s := officeOf(t)
	p := onlyOne(t, inputOf(t, s, rigNow, clock.Full, atDesk(1, 0, agent.RequiresActionActivity(new("perm")))))
	if p.Piece != art.Seated || p.Frame != 0 || p.Glow != nil || p.Desk != 0 {
		t.Errorf("%+v", p)
	}
}

// Pins the nil-poses rule: with no Poses nothing walks, whatever the motion. The
// arrival, the leaving and the coming back of under_still_no_walk_is_drawn
// (pose/tests.rs:2163-2261) are ported in walk (Tasks 4 and 5).
func TestWithoutPosesNothingWalks(t *testing.T) {
	s := officeOf(t)
	settled := rigNow.Add(-time.Hour)
	for _, m := range clock.Motions {
		for _, state := range []agent.Activity{agent.IdleActivity(), agent.RunningActivity(nil), agent.RequiresActionActivity(nil)} {
			long := atDesk(7, 3, state)
			long.ArrivedAt, long.StateStartedAt = &settled, settled
			base := inputOf(t, s, rigNow, m, long)
			// in: seated from its first frame, whenever it arrived, as from then on
			for _, arrived := range []*time.Time{nil, &rigNow, new(rigNow.Add(time.Millisecond)), new(rigNow.Add(time.Hour)), {}} {
				for _, after := range []time.Duration{0, time.Millisecond, 4 * time.Second, time.Minute} {
					now := rigNow.Add(after)
					comes := long.Clone()
					comes.ArrivedAt, comes.CreatedAt = arrived, now
					got, want := Place(inputOf(t, s, now, m, comes)), Place(base.at(now))
					if len(got) != 1 || !reflect.DeepEqual(got, want) {
						t.Errorf("%v, arrived %v, %v on: %+v, want %+v", m, arrived, after, got, want)
					}
				}
			}
			// out: gone the frame it starts to leave, and its desk is nobody's
			for _, leaves := range []time.Time{settled, rigNow, rigNow.Add(time.Millisecond), rigNow.Add(time.Hour), {}} {
				out := long.Clone()
				out.ExitingAt = &leaves
				out.TokensUsed, out.LastUsage = 1<<40, &agent.UsageObservation{Delta: 1 << 40, SeenAt: rigNow}
				in := inputOf(t, s, rigNow, m, out)
				if ps := Place(in); len(ps) != 0 {
					t.Errorf("%v: %+v is still drawn", m, ps)
				}
				if got, want := Desks(in), Desks(inputOf(t, s, rigNow, m)); !reflect.DeepEqual(got, want) {
					t.Errorf("%v: the desks show %+v", m, got)
				}
				// back in: as if it had never left
				out.ExitingAt = nil
				if got := Place(in); !reflect.DeepEqual(got, Place(base)) {
					t.Errorf("%v: back in it is %+v", m, got)
				}
			}
		}
	}
}

// Ports of S/pixel_painter/tests.rs.

// Waiting has no pose of its own, and no art of its own from behind: the mark
// tells it, and it is never asleep.
func TestARequiresActionAgentStaysSeatedAndGetsItsBubbleWhicheverWayTheDeskFaces(t *testing.T) {
	s := officeOf(t)
	seen := map[art.Facing]bool{}
	for i, desk := range s.HomeDesks {
		waiter := atDesk(1, i, agent.RequiresActionActivity(new("perm")))
		p := onlyOne(t, inputOf(t, s, rigNow.Add(9*time.Second), clock.Full, waiter))
		if got := kindsOf(&p); !slices.Equal(got, []EffectKind{RequiresActionMark}) {
			t.Errorf("desk %d: it carries %v", i, got)
		}
		if p.Piece == art.SeatedSleeping || p.Piece == art.SeatedSleepingAlt || p.Desk != i {
			t.Errorf("desk %d: it is %s at %d", i, p.Piece.Name(), p.Desk)
		}
		seen[desk.Facing] = true
	}
	if !seen[art.North] || !seen[art.South] {
		t.Errorf("the sweep must cover both facings, saw %v", seen)
	}
}

// The half that is the placement's: it draws its agent in the frame it shows,
// unflipped, glowing with its work alone.
func TestAPoseIsItsPlacementsFrameAndGlow(t *testing.T) {
	s := officeOf(t)
	glow := &theme.All()[0].ToolGlow
	id := idOf("/pose.jsonl")
	for _, c := range []struct {
		state agent.Activity
		want  *pix.RGB
	}{
		{agent.RunningActivity(&agent.ToolUse{Detail: new("Edit src/main.rs"), Kind: agent.ToolEdit}), &glow.Edit},
		{agent.RunningActivity(nil), &glow.Default},
		{agent.IdleActivity(), nil},
		{agent.RequiresActionActivity(nil), nil},
	} {
		slot := atDesk(id, 0, c.state)
		in := inputOf(t, s, rigNow, clock.Full, slot)
		p := onlyOne(t, in)
		if !agent.EqPtr(p.Glow, c.want) {
			t.Errorf("it glows %v, want %v", p.Glow, c.want)
		}
		o := OverridesOf(slot, officeLooks())
		if c.want != nil {
			o.Skin = WorkTint(o.Skin, *c.want, officeLooks().ScreenShare)
		}
		drawn := officeCache(in.Pack).Frame(slot, Pose{Piece: p.Piece, Frame: p.Frame, Glow: p.Glow})
		if !sameFrame(drawn, in.Pack.Piece(p.Piece).Recolored(p.Frame, paletteOf(o))) {
			t.Errorf("%s frame %d is drawn otherwise", p.Piece.Name(), p.Frame)
		}
	}
	for _, th := range theme.All() {
		typist, waiter := atDesk(id, 0, agent.RunningActivity(nil)), atDesk(id+1, 1, agent.RequiresActionActivity(nil))
		in := inputOf(t, s, rigNow, clock.Full, typist, waiter)
		in.Theme = th
		for _, p := range Place(in) {
			if p.ID == id && *p.Glow != th.ToolGlow.Default {
				t.Errorf("%s: it glows %v", th.Name, *p.Glow)
			}
			if p.ID != id && p.Effects[0].Ink != th.Effects.RequiresActionBubble {
				t.Errorf("%s: its mark is %v", th.Name, p.Effects[0].Ink)
			}
		}
	}
}

// Ports of S/floor/tests.rs, of the placements alone.

func TestATopModelAtMaxEffortDrawsAsAnyOtherAgent(t *testing.T) {
	s := officeOf(t)
	asModel := func(model string) []Placement {
		slot := atDesk(idOf("/p/0.jsonl"), 0, agent.IdleActivity())
		slot.Model, slot.Effort = &model, &agent.EffortObservation{Value: "ultra", SeenAt: rigNow}
		return Place(inputOf(t, s, rigNow, clock.Full, slot))
	}
	if top, other := asModel("claude-fable-5"), asModel("claude-opus-4-8"); !reflect.DeepEqual(top, other) {
		t.Errorf("a top model is drawn apart: %+v, %+v", top, other)
	}
}

func TestASubagentWearsACapAndALeadDoesNot(t *testing.T) {
	s := officeOf(t)
	lead, child := atDesk(idOf("/p/0.jsonl"), 0, agent.IdleActivity()), atDesk(idOf("/p/1.jsonl"), 1, agent.IdleActivity())
	placed := func() map[agent.ID]Placement {
		out := map[agent.ID]Placement{}
		for _, p := range Place(inputOf(t, s, rigNow, clock.Full, lead, child)) {
			out[p.ID] = p
		}
		return out
	}
	caps := func(p Placement) int {
		n := 0
		for i := range p.Effects {
			if p.Effects[i].Kind == SubagentCap {
				n++
			}
		}
		return n
	}
	before := placed()
	child.ParentID = &lead.ID
	after := placed()
	if caps(before[lead.ID]) != 0 || caps(before[child.ID]) != 0 || caps(after[lead.ID]) != 0 {
		t.Error("a lead wears a cap")
	}
	if caps(after[child.ID]) != 1 {
		t.Errorf("the subagent wears %d caps", caps(after[child.ID]))
	}
	if after[child.ID].LabelAnchor != before[child.ID].LabelAnchor {
		t.Error("the cap moved the badge")
	}
}

// The rest are this port's own.

func TestPlacementsAreInIDOrder(t *testing.T) {
	s := officeOf(t)
	ids := []agent.ID{math.MaxUint64, 5, 1 << 63, 0, 77, 1<<63 - 1}
	slots := make([]*agent.Slot, len(ids), len(ids)+1)
	for i, id := range ids {
		slots[i] = atDesk(id, i, agent.IdleActivity())
	}
	// two who hold one desk are both drawn there, as the reference draws them
	slots = append(slots, atDesk(6, 1, agent.RunningActivity(nil)))
	ps := Place(inputOf(t, s, rigNow, clock.Full, slots...))
	got, desks := make([]agent.ID, len(ps)), map[agent.ID]int{}
	for i := range ps {
		got[i] = ps[i].ID
		desks[ps[i].ID] = ps[i].Desk
	}
	if want := []agent.ID{0, 5, 6, 77, 1<<63 - 1, 1 << 63, math.MaxUint64}; !slices.Equal(got, want) {
		t.Errorf("in the order %v, want %v", got, want)
	}
	for _, sl := range slots {
		if desks[sl.ID] != sl.Desk.Index {
			t.Errorf("%s is drawn at desk %d, want %d", sl.ID, desks[sl.ID], sl.Desk.Index)
		}
	}
}

// busyFloor is a floor of every state, its agents subagents with papers and a
// sheet in the air.
func busyFloor(t *testing.T) *Input {
	t.Helper()
	s := officeOf(t)
	slots := everyDesk(s, agent.IdleActivity())
	for i, sl := range slots {
		switch i % 3 {
		case 0:
			sl.State = agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolBash})
		case 1:
			sl.State = agent.RequiresActionActivity(new("perm"))
		}
		sl.ParentID = new(idOf("/lead.jsonl"))
		sl.TokensUsed, sl.LastUsage = 1<<(i+12), &agent.UsageObservation{Delta: 30_000, SeenAt: rigNow}
	}
	return inputOf(t, s, rigNow.Add(300*time.Millisecond), clock.Full, slots...)
}

// The placing of both_painters_paint_one_frame_per_beat: two instants on one beat
// place one frame, but for a sheet that falls in real time, and at rest every
// instant does.
func TestOneBeatPlacesOneFrame(t *testing.T) {
	s := officeOf(t)
	for _, c := range []struct {
		m     clock.Motion
		later time.Duration
	}{{clock.Full, 124 * time.Millisecond}, {clock.Calm, 499 * time.Millisecond}, {clock.Still, 1500 * time.Millisecond}} {
		for _, state := range []agent.Activity{agent.IdleActivity(), agent.RunningActivity(nil), agent.RequiresActionActivity(nil)} {
			in := inputOf(t, s, rigNow, c.m, everyDesk(s, state)...)
			later := in.at(rigNow.Add(c.later))
			if got, want := Place(later), Place(in); !reflect.DeepEqual(got, want) {
				t.Errorf("%v, %v: %+v, then %+v", c.m, state.Kind, want, got)
			}
			if got, want := Desks(later), Desks(in); !reflect.DeepEqual(got, want) {
				t.Errorf("%v, %v: %+v, then %+v", c.m, state.Kind, want, got)
			}
		}
	}
}

// The same input gives the same answer, whoever else asks and however the scene's
// map was filled.
func TestPlacingIsTheSameAgain(t *testing.T) {
	in := busyFloor(t)
	placed, desks := Place(in), Desks(in)
	same := func(in *Input) {
		if got := Place(in); !reflect.DeepEqual(got, placed) {
			t.Errorf("%+v, then %+v", placed, got)
		}
		if got := Desks(in); !reflect.DeepEqual(got, desks) {
			t.Errorf("%+v, then %+v", desks, got)
		}
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { same(in) })
	}
	wg.Wait()
	slots := in.Agents.Sorted()
	slices.Reverse(slots)
	same(inputOf(t, in.Scene, in.Now, in.Motion, slots...))
}

// Nothing of the input is changed, and what is returned is the caller's.
func TestPlacingChangesNothing(t *testing.T) {
	in := busyFloor(t)
	before, agents, theirs := *in, in.Agents.Clone(), *in.Theme
	placed, desks := Place(in), Desks(in)
	for i := range placed {
		if g := placed[i].Glow; g != nil {
			*g = pix.RGB{R: 1, G: 2, B: 3}
		}
		clear(placed[i].Effects)
	}
	for i := range desks {
		if c := desks[i].Screen; c != nil {
			*c = pix.RGB{R: 1, G: 2, B: 3}
		}
		if sh := desks[i].Sheet; sh != nil {
			*sh = 99
		}
		clear(desks[i].Papers)
	}
	if !reflect.DeepEqual(*in, before) {
		t.Error("the input changed")
	}
	if !in.Agents.Equal(agents) {
		t.Error("an agent changed")
	}
	if !reflect.DeepEqual(in.Scene, officeOf(t)) || *in.Theme != theirs {
		t.Error("the layout or the theme changed")
	}
}
