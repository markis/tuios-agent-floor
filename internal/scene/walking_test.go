package scene

import (
	"reflect"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
)

// The office walks: in from the elevator, out to it, and down to a new floor,
// each floor on its own walks, a still on a walk of its own.

// arriving is seated(name, index, editing()) that took its desk at at: it walks
// in from the elevator from then.
func arriving(name string, index int, at time.Time) *agent.Slot {
	s := seated(name, index, editing())
	s.ArrivedAt = new(at)
	return s
}

// leaving is seated(name, index, editing()) whose exit window opens at at.
func leaving(name string, index int, at time.Time) *agent.Slot {
	s := seated(name, index, editing())
	s.ExitingAt = new(at)
	return s
}

// fitted is where the frame of a walker standing on p starts: centered on it, its
// feet on its row, an 8x12 frame kept inside the layout's inner area.
func fitted(s *layout.Scene, p layout.Point) layout.Point {
	w, h := officeRoom().CharacterSpriteW, officeRoom().CharacterSpriteH
	return layout.Point{
		X: max(min(p.X-w/2, s.Inner.Right()-w), s.Inner.X),
		Y: max(min(p.Y-officeRoom().WalkingYOff, s.Inner.Bottom()-h), s.Inner.Y),
	}
}

// placementOf is id's placement in f; false where f did not draw it.
func placementOf(f *Frame, id agent.ID) (figure.Placement, bool) {
	for _, p := range f.Placements {
		if p.ID == id {
			return p, true
		}
	}
	return figure.Placement{}, false
}

// walks reports whether p is a figure on its feet.
func walks(p *figure.Placement) bool { return p.Piece == art.Walking || p.Piece == art.WalkingBack }

// drawn is e's frame of in.
func drawn(t *testing.T, e *Engine, in *Input) *Frame {
	t.Helper()
	f, ok := e.Render(in)
	if !ok {
		t.Fatal("too small")
	}
	return &f
}

// timed is in on motion's clock.
func timed(in *Input, m clock.Motion) *Input {
	in.Timing = m.Timing(in.Timing.Now)
	return in
}

// sized is in at a viewport of w x h.
func sized(in *Input, w, h int) *Input {
	in.Viewport = layout.Full(w, h)
	return in
}

// An arrival steps out of the elevator at its arrival and ends on its chair, as
// one who has always sat there.
func TestAnArrivalWalksInFromTheElevatorToItsChair(t *testing.T) {
	e := testEngine(t)
	a := arriving("arrives", 0, nightfall)
	f := drawn(t, e, live(0, nightfall, peopled(a)))
	p, ok := placementOf(f, a.ID)
	if door := fitted(f.Layout, f.Layout.DoorThreshold); !ok || !walks(&p) || p.TopLeft != door {
		t.Fatalf("at its arrival: %+v (drawn %v), want walking at %v", p, ok, door)
	}
	later := nightfall.Add(10 * time.Second)
	got, _ := placementOf(drawn(t, e, live(0, later, peopled(a))), a.ID)
	want, ok := placementOf(drawn(t, testEngine(t), live(0, later, peopled(seated("arrives", 0, editing())))), a.ID)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("10 s on: %+v, want as one who sat there all along: %+v", got, want)
	}
}

// A leaver rises and walks to the elevator, its badge over it, and is gone by the
// end of its exit window.
func TestALeaverWalksToTheElevatorAndIsGone(t *testing.T) {
	e := testEngine(t)
	l := leaving("leaves", 0, nightfall)
	f := drawn(t, e, live(0, nightfall, peopled(l)))
	if len(f.Placements) != 1 || !walks(&f.Placements[0]) || len(f.Text.Badges) != 1 || f.Text.Badges[0].Agent != l.ID {
		t.Fatalf("as it leaves: %+v, badges %+v; want it walking under its badge", f.Placements, f.Text.Badges)
	}
	g := drawn(t, e, live(0, nightfall.Add(agent.ExitGrace), peopled(l)))
	if len(g.Placements) != 0 || len(g.Text.Badges) != 0 {
		t.Errorf("at the end of its window: %+v, badges %+v", g.Placements, g.Text.Badges)
	}
}

// Under Calm a figure's walk keeps Full's pace.
func TestUnderCalmAWalkKeepsFullsPace(t *testing.T) {
	at := nightfall.Add(700 * time.Millisecond)
	var got [2]figure.Placement
	for i, m := range []clock.Motion{clock.Full, clock.Calm} {
		a := arriving("arrives", 0, nightfall)
		p, ok := placementOf(drawn(t, testEngine(t), timed(live(0, at, peopled(a)), m)), a.ID)
		if !ok || !walks(&p) {
			t.Fatalf("%v: %+v (drawn %v), want walking", m, p, ok)
		}
		got[i] = p
	}
	full, calm := got[0], got[1]
	if full.TopLeft != calm.TopLeft || full.Piece != calm.Piece || full.Frame != calm.Frame || full.Flip != calm.Flip {
		t.Errorf("Calm walks as %+v, Full as %+v", calm, full)
	}
}

// Under Still a walk set off takes no time: an arrival sits at once, and a leaver
// is gone.
func TestUnderStillAnArrivalSitsAndALeaverIsGoneAtOnce(t *testing.T) {
	at := nightfall.Add(50 * time.Millisecond)
	a, l := arriving("arrives", 0, nightfall), leaving("leaves", 1, nightfall)
	f := drawn(t, testEngine(t), timed(live(0, at, peopled(a, l)), clock.Still))
	got, ok := placementOf(f, a.ID)
	want, _ := placementOf(drawn(t, testEngine(t), timed(live(0, at, peopled(seated("arrives", 0, editing()))), clock.Still)), a.ID)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("the arrival: %+v, want seated: %+v", got, want)
	}
	if p, ok := placementOf(f, l.ID); ok {
		t.Errorf("the leaver is drawn: %+v", p)
	}
}

// A still walks on its own: the live frames around it go on as if it had not been
// drawn, and the live walks do not show in it.
func TestAStillNeverChangesTheLiveFrames(t *testing.T) {
	a := arriving("arrives", 0, nightfall)
	office := peopled(a)
	// The still is of the arrival leaving: had it stepped the live walks, the next
	// live frame would walk it in again from where it was.
	gone := *a
	gone.ExitingAt = new(nightfall.Add(305 * time.Millisecond))
	instant := func(ms int) time.Time { return nightfall.Add(time.Duration(ms) * time.Millisecond) }
	disturbed, left := testEngine(t), testEngine(t)
	got, want := make([]*Frame, 0, 2), make([]*Frame, 0, 2)
	for _, ms := range []int{300, 330} {
		got = append(got, drawn(t, disturbed, live(0, instant(ms), office)))
		want = append(want, drawn(t, left, live(0, instant(ms), office)))
		if ms == 300 {
			s := still(live(0, instant(310), peopled(&gone)))
			shot := drawn(t, disturbed, s)
			fresh := drawn(t, testEngine(t), s)
			if p, ok := placementOf(shot, a.ID); !ok || !walks(&p) || !reflect.DeepEqual(shot.Placements, fresh.Placements) {
				t.Errorf("the still: %+v, want its own walk out, as a fresh engine draws it: %+v", shot.Placements, fresh.Placements)
			}
		}
	}
	for i := range got {
		if !reflect.DeepEqual(got[i].Placements, want[i].Placements) {
			t.Errorf("live frame %d: %+v, want %+v", i, got[i].Placements, want[i].Placements)
		}
	}
	if p, ok := placementOf(got[1], a.ID); !ok || !walks(&p) {
		t.Errorf("premise: it walks in at 330 ms: %+v (drawn %v)", p, ok)
	}
}

// One moved downstairs is gone from its old floor at once, and walks in on its new
// one from the elevator.
func TestAMoveDownstairsLeavesUpstairsAndWalksInBelow(t *testing.T) {
	x, y, z := seated("x", 0, editing()), seated("y", 0, editing()), seated("z", 1, editing())
	x.Desk.Floor, x.ArrivedAt = 1, new(nightfall.Add(-time.Hour))
	office := peopled(x, y, z)
	e := testEngine(t)
	if p, ok := placementOf(drawn(t, e, live(1, nightfall, office)), x.ID); !ok || walks(&p) {
		t.Fatalf("upstairs before the move: %+v (drawn %v), want seated", p, ok)
	}
	drawn(t, e, live(0, nightfall, office))
	moved := nightfall.Add(time.Second)
	delete(office.Agents, z.ID)
	office.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return new(moved) })
	if x.Desk == nil || *x.Desk != (agent.FloorDesk{Floor: 0, Index: 1}) || x.ArrivedAt == nil || !x.ArrivedAt.Equal(moved) {
		t.Fatalf("x is at %+v, arrived %v; want z's desk, arrived %v", x.Desk, x.ArrivedAt, moved)
	}
	if p, ok := placementOf(drawn(t, e, live(1, moved, office)), x.ID); ok {
		t.Errorf("upstairs after the move: %+v", p)
	}
	below := drawn(t, e, live(0, moved, office))
	p, ok := placementOf(below, x.ID)
	if door := fitted(below.Layout, below.Layout.DoorThreshold); !ok || !walks(&p) || p.TopLeft != door {
		t.Errorf("below after the move: %+v (drawn %v), want walking at %v", p, ok, door)
	}
}

// A floor not shown keeps wall time: one who arrived while another floor was drawn
// is on its way when its floor is shown.
func TestAWalkerOnAFloorNotShownIsMidWayWhenShown(t *testing.T) {
	a, up := arriving("arrives", 0, nightfall), seated("up", 0, editing())
	up.Desk.Floor = 1
	office := peopled(a, up)
	e := testEngine(t)
	for at := nightfall; at.Before(nightfall.Add(time.Second)); at = at.Add(paintFrame) {
		drawn(t, e, live(1, at, office))
	}
	f := drawn(t, e, live(0, nightfall.Add(time.Second), office))
	if p, ok := placementOf(f, a.ID); !ok || !walks(&p) || p.TopLeft == fitted(f.Layout, f.Layout.DoorThreshold) {
		t.Errorf("a second in: %+v (drawn %v), want walking, past the door", p, ok)
	}
}

// A resize starts a walk again on the new layout, from its arrival, so it walks
// there as it would have all along and sits where a fresh engine seats it.
func TestAResizeMidWalkStartsTheWalkOnTheNewLayout(t *testing.T) {
	a := arriving("arrives", 0, nightfall)
	office := peopled(a)
	e := testEngine(t)
	at := func(ms int, w, h int) *Input {
		return sized(live(0, nightfall.Add(time.Duration(ms)*time.Millisecond), office), w, h)
	}
	if p, ok := placementOf(drawn(t, e, at(500, 168, 116)), a.ID); !ok || !walks(&p) {
		t.Fatalf("at 168x116: %+v (drawn %v), want walking", p, ok)
	}
	got, ok := placementOf(drawn(t, e, at(600, 226, 150)), a.ID)
	want, _ := placementOf(drawn(t, testEngine(t), at(600, 226, 150)), a.ID)
	if !ok || !walks(&got) || !reflect.DeepEqual(got, want) {
		t.Errorf("resized: %+v (drawn %v), want walking as a fresh engine has it there: %+v", got, ok, want)
	}
	sat := peopled(seated("arrives", 0, editing()))
	got, _ = placementOf(drawn(t, e, at(10_000, 226, 150)), a.ID)
	want, ok = placementOf(drawn(t, testEngine(t), sized(live(0, nightfall.Add(10*time.Second), sat), 226, 150)), a.ID)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("10 s on: %+v, want seated: %+v", got, want)
	}
}

// Every desk taken at once: each arrival is drawn walking, with its badge.
func TestEveryArrivalAtOnceIsDrawnWithItsBadge(t *testing.T) {
	e := testEngine(t)
	s, ok := e.layoutFor("", layout.Full(168, 116), 0)
	if !ok {
		t.Fatal("too small")
	}
	slots := make([]*agent.Slot, 0, len(s.HomeDesks))
	for i := range s.HomeDesks {
		slots = append(slots, arriving(string(rune('a'+i)), i, nightfall))
	}
	f := drawn(t, e, live(0, nightfall.Add(100*time.Millisecond), peopled(slots...)))
	if n := len(s.HomeDesks); len(f.Placements) != n || len(f.Text.Badges) != n {
		t.Fatalf("%d figures and %d badges for %d desks", len(f.Placements), len(f.Text.Badges), n)
	}
	for i, p := range f.Placements {
		if !walks(&p) || f.Text.Badges[i].Agent != p.ID {
			t.Errorf("figure %d: %+v under the badge of %v, want walking under its own", i, p, f.Text.Badges[i].Agent)
		}
	}
}

// A floor past the building's tenth keeps no walks: each frame of it walks from a
// fresh floor, as its still does.
func TestAFloorPastTheTenthWalksAsItsStill(t *testing.T) {
	for _, fl := range []int{-1, agent.MaxFloors} {
		a := arriving("arrives", 0, nightfall)
		a.Desk.Floor = fl
		e := testEngine(t)
		if p, ok := placementOf(drawn(t, e, live(fl, nightfall.Add(300*time.Millisecond), peopled(a))), a.ID); !ok || !walks(&p) {
			t.Fatalf("floor %d: %+v (drawn %v), want walking in", fl, p, ok)
		}
		// Kept walks would have it walk out from where it was; a fresh floor rises
		// from its chair.
		a.ExitingAt = new(nightfall.Add(320 * time.Millisecond))
		at := nightfall.Add(330 * time.Millisecond)
		got := drawn(t, e, live(fl, at, peopled(a)))
		want := drawn(t, testEngine(t), still(live(fl, at, peopled(a))))
		if !reflect.DeepEqual(got.Placements, want.Placements) {
			t.Errorf("floor %d: %+v, want as its still: %+v", fl, got.Placements, want.Placements)
		}
	}
}

// upstairs is an agent at desk 0 of floor 1, so that there is a floor 1 to show.
func upstairs() *agent.Slot {
	s := seated("upstairs", 0, editing())
	s.Desk.Floor = 1
	return s
}

// A floor shown again forgets what it saw before it was left: one who was walking
// out as it was left, and has come back since under the same id, is drawn as a
// fresh engine draws it, not walked in again by its old walk out.
func TestAFloorShownAgainForgetsTheWalkOutOfOneWhoCameBack(t *testing.T) {
	a := seated("a", 0, editing())
	office := peopled(a, upstairs())
	e := testEngine(t)
	drawn(t, e, live(0, nightfall, office))
	a.ExitingAt = new(nightfall.Add(100 * time.Millisecond))
	if p, ok := placementOf(drawn(t, e, live(0, nightfall.Add(200*time.Millisecond), office)), a.ID); !ok || !walks(&p) {
		t.Fatalf("premise: it walks out: %+v (drawn %v)", p, ok)
	}
	drawn(t, e, live(1, nightfall.Add(300*time.Millisecond), office))
	// Its slot goes at the end of its window, and its pane brings it back.
	delete(office.Agents, a.ID)
	drawn(t, e, live(1, nightfall.Add(5*time.Second), office))
	back := arriving("a", 0, nightfall.Add(10*time.Second))
	office.Agents[back.ID] = back
	later := nightfall.Add(time.Hour)
	drawn(t, e, live(1, later.Add(-paintFrame), office))
	got := drawn(t, e, live(0, later, office))
	want := drawn(t, testEngine(t), live(0, later, office))
	if p, ok := placementOf(want, a.ID); !ok || walks(&p) {
		t.Fatalf("premise: an hour after it came back it sits: %+v (drawn %v)", p, ok)
	}
	if !reflect.DeepEqual(got.Placements, want.Placements) {
		t.Errorf("shown again: %+v, want as a fresh engine draws it: %+v", got.Placements, want.Placements)
	}
}

// One who arrived, left and came back while another floor was shown walks in from
// its return when its floor is shown again: its first walk in does not seat it.
func TestAFloorShownAgainWalksInOneWhoCameBack(t *testing.T) {
	a := arriving("a", 0, nightfall)
	office := peopled(a, upstairs())
	e := testEngine(t)
	if p, ok := placementOf(drawn(t, e, live(0, nightfall.Add(100*time.Millisecond), office)), a.ID); !ok || !walks(&p) {
		t.Fatalf("premise: it walks in: %+v (drawn %v)", p, ok)
	}
	drawn(t, e, live(1, nightfall.Add(200*time.Millisecond), office))
	a.ExitingAt = new(nightfall.Add(time.Second))
	drawn(t, e, live(1, nightfall.Add(2*time.Second), office))
	delete(office.Agents, a.ID)
	drawn(t, e, live(1, nightfall.Add(6*time.Second), office))
	returned := nightfall.Add(10 * time.Second)
	back := arriving("a", 0, returned)
	office.Agents[back.ID] = back
	at := returned.Add(1500 * time.Millisecond)
	drawn(t, e, live(1, at.Add(-paintFrame), office))
	got := drawn(t, e, live(0, at, office))
	want := drawn(t, testEngine(t), live(0, at, office))
	if p, ok := placementOf(want, a.ID); !ok || !walks(&p) {
		t.Fatalf("premise: 1.5 s after its return it walks in: %+v (drawn %v)", p, ok)
	}
	if !reflect.DeepEqual(got.Placements, want.Placements) {
		t.Errorf("shown again: %+v, want as a fresh engine draws it: %+v", got.Placements, want.Placements)
	}
}

// A floor kept shown keeps its walks, whatever stills and floors outside the
// building are drawn between its frames, which show no floor: one walking in who
// turns to leave walks out from where it is, not from its chair as a fresh floor
// would have it.
func TestAFloorKeptShownKeepsItsWalks(t *testing.T) {
	a := arriving("a", 0, nightfall)
	office := peopled(a, upstairs())
	e := testEngine(t)
	in, ok := placementOf(drawn(t, e, live(0, nightfall.Add(300*time.Millisecond), office)), a.ID)
	if !ok || !walks(&in) {
		t.Fatalf("premise: it walks in: %+v (drawn %v)", in, ok)
	}
	between := nightfall.Add(310 * time.Millisecond)
	for _, other := range []*Input{still(live(1, between, office)), live(-1, between, office), live(agent.MaxFloors, between, office)} {
		drawn(t, e, other)
	}
	a.ExitingAt = new(nightfall.Add(320 * time.Millisecond))
	at := nightfall.Add(330 * time.Millisecond)
	out, _ := placementOf(drawn(t, e, live(0, at, office)), a.ID)
	rises, _ := placementOf(drawn(t, testEngine(t), live(0, at, office)), a.ID)
	near := func(p, q layout.Point) bool { return max(p.X-q.X, q.X-p.X)+max(p.Y-q.Y, q.Y-p.Y) <= 4 }
	if near(rises.TopLeft, in.TopLeft) {
		t.Fatalf("premise: its chair at %v is far from where it walked in, %v", rises.TopLeft, in.TopLeft)
	}
	if !walks(&out) || !near(out.TopLeft, in.TopLeft) {
		t.Errorf("it walks out from %v (walking %v), want from near %v", out.TopLeft, walks(&out), in.TopLeft)
	}
}

// An arrival's walk opens the elevator, which shuts again once it is in.
func TestTheElevatorOpensForAnArrival(t *testing.T) {
	e := testEngine(t)
	a := arriving("arrives", 0, nightfall)
	for _, c := range []struct {
		after time.Duration
		want  int
	}{{150 * time.Millisecond, 2}, {10 * time.Second, 0}} {
		in := live(0, nightfall.Add(c.after), peopled(a))
		ctx, _, ok := e.contextOf(in)
		if !ok {
			t.Fatal("too small")
		}
		if ctx.Door != c.want {
			t.Errorf("at +%v: Door %d, want %d", c.after, ctx.Door, c.want)
		}
	}
}
