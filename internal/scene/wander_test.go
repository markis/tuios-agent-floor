package scene

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/chitchat"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/floor"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/route"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/walk"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The office wanders: idle agents get up, rest away and come back, chat where they
// meet, and leave a cup on the desk; a still, a floor shown again and a resize seat
// them.

// wanderStep is the beat the wander tests draw on.
const wanderStep = 250 * time.Millisecond

// idlers seats n Idle agents at floor 0's desks 0..n-1, idle and in the office
// from t. They hold no ArrivedAt, so none walks in: a figure off its chair is one
// that wanders.
func idlers(t time.Time, n int) *agent.Scene {
	slots := make([]*agent.Slot, 0, n)
	for i := range n {
		slots = append(slots, &agent.Slot{
			ID: agent.FromParts("claude-code", fmt.Sprintf("/wander/%d.jsonl", i)), Source: "claude-code",
			State: agent.IdleActivity(), StateStartedAt: t, CreatedAt: t, LastEventAt: t,
			Desk: &agent.FloorDesk{Index: i},
		})
	}
	return peopled(slots...)
}

// wanderAt is a live frame of floor 0 of agents at now, on 192x160.
func wanderAt(now time.Time, agents *agent.Scene) *Input {
	return sized(live(0, now, agents), 192, 160)
}

// desksFor fails t unless in's floor has n desks or more.
func desksFor(t *testing.T, e *Engine, in *Input, n int) *layout.Scene {
	t.Helper()
	s, ok := e.layoutFor("", in.Viewport, in.Floor)
	if !ok || len(s.HomeDesks) < n {
		t.Fatalf("premise: the floor has %d desks for %d agents", len(s.HomeDesks), n)
	}
	return s
}

// anchors is where each figure of f hangs its badge.
func anchors(f *Frame) map[agent.ID]layout.Point {
	out := make(map[agent.ID]layout.Point, len(f.Placements))
	for _, p := range f.Placements {
		out[p.ID] = p.LabelAnchor
	}
	return out
}

// moved reports whether some figure of f hangs its badge elsewhere than in at.
func moved(f *Frame, at map[agent.ID]layout.Point) bool {
	for _, p := range f.Placements {
		if was, ok := at[p.ID]; ok && was != p.LabelAnchor {
			return true
		}
	}
	return false
}

// wanderUntilAway draws agents on floor 0 of each engine of es, a frame every
// wanderStep from t, until some figure has left its seat (at most 120 s), and
// returns that frame's instant.
func wanderUntilAway(t *testing.T, agents *agent.Scene, from time.Time, es ...*Engine) time.Time {
	t.Helper()
	seats := anchors(drawn(t, es[0], wanderAt(from, agents)))
	for _, e := range es[1:] {
		drawn(t, e, wanderAt(from, agents))
	}
	for at := from.Add(wanderStep); !at.After(from.Add(120 * time.Second)); at = at.Add(wanderStep) {
		f := drawn(t, es[0], wanderAt(at, agents))
		for _, e := range es[1:] {
			drawn(t, e, wanderAt(at, agents))
		}
		if moved(f, seats) {
			return at
		}
	}
	t.Fatal("premise: nobody left their seat in 120 s")
	return time.Time{}
}

// design Decision 5: a still steps a fresh floor, whose first step seats every
// idle agent, as figure.Place seats them without poses.
func TestAStillSeatsEveryIdleAgent(t *testing.T) {
	e := testEngine(t)
	office := idlers(nightfall.Add(-time.Hour), 16)
	in := still(wanderAt(nightfall, office))
	s := desksFor(t, e, in, 16)
	ctx, _, ok := e.contextOf(in)
	if !ok {
		t.Fatal("too small")
	}
	want := figure.Place(&figure.Input{
		Scene: s, Pack: e.pack, Theme: in.Theme, Figures: &in.World.Figures, Signals: &in.World.Signals,
		Agents: floor.Project(office, 0), Now: in.Timing.Now, Beat: in.Timing.Beat, Motion: in.Timing.Beat.Motion(),
	})
	if len(ctx.Figures) != 16 || !reflect.DeepEqual(ctx.Figures, want) {
		t.Errorf("the still draws %+v, want everyone seated: %+v", ctx.Figures, want)
	}
}

// design Decision 5: a still shows no cup and records none, and leaves the
// office's cups as they were for the live frames.
func TestAStillShowsNoCupAndLeavesTheLiveOnesAlone(t *testing.T) {
	e := testEngine(t)
	office := idlers(nightfall.Add(-time.Hour), 1)
	id := agent.FromParts("claude-code", "/wander/0.jsonl")
	at := nightfall.Add(time.Second)
	desksFor(t, e, wanderAt(at, office), 1)
	e.coffee.Record([]agent.ID{id}, nightfall)
	ctx, _, ok := e.contextOf(still(wanderAt(at, office)))
	if !ok {
		t.Fatal("too small")
	}
	if cup := ctx.Desks[0].Cup; cup != nil {
		t.Errorf("the still shows a cup: %+v", cup)
	}
	if stamp, ok := e.coffee.Fetched(id); !ok || !stamp.Equal(nightfall) {
		t.Errorf("after the still the cup is stamped %v (%v), want %v", stamp, ok, nightfall)
	}
	ctx, _, _ = e.contextOf(wanderAt(at, office))
	if d := ctx.Desks[0]; d.Cup == nil || !d.Steaming {
		t.Errorf("the live frame's desk: cup %+v, steaming %v; want a steaming cup", d.Cup, d.Steaming)
	}
}

// Review Focus 1: a leaver walks out with its cup, which keeps its stamp; once it
// has left the office, the next live frame forgets the cup.
func TestALiveFrameCarriesAndForgetsCups(t *testing.T) {
	e := testEngine(t)
	t0 := nightfall
	arrived := t0.Add(-time.Hour)
	l := &agent.Slot{
		ID: agent.FromParts("claude-code", "/wander/leaver.jsonl"), Source: "claude-code",
		State: agent.IdleActivity(), StateStartedAt: arrived, CreatedAt: arrived, LastEventAt: arrived,
		ArrivedAt: new(arrived), ExitingAt: new(t0), Desk: &agent.FloorDesk{Index: 0},
	}
	office := peopled(l)
	fetched := t0.Add(-10 * time.Second)
	e.coffee.Record([]agent.ID{l.ID}, fetched)
	p, ok := placementOf(drawn(t, e, wanderAt(t0.Add(100*time.Millisecond), office)), l.ID)
	if !ok || p.Piece != art.WalkingCoffee && p.Piece != art.WalkingBack {
		t.Errorf("the leaver is drawn as %v (drawn %v), want carrying its cup", p.Piece, ok)
	}
	if stamp, ok := e.coffee.Fetched(l.ID); !ok || !stamp.Equal(fetched) {
		t.Errorf("the cup is stamped %v (%v), want %v", stamp, ok, fetched)
	}
	delete(office.Agents, l.ID)
	drawn(t, e, wanderAt(t0.Add(200*time.Millisecond), office))
	if stamp, ok := e.coffee.Fetched(l.ID); ok {
		t.Errorf("the cup of one gone is kept, stamped %v", stamp)
	}
}

// design Decision 4, Review Focus 2: a floor shown again seats its wanderers, as a
// fresh engine draws them at that instant.
func TestAFloorShownAgainSeatsItsWanderers(t *testing.T) {
	office := idlers(nightfall, 8)
	e, kept := testEngine(t), testEngine(t)
	desksFor(t, e, wanderAt(nightfall, office), 8)
	away := wanderUntilAway(t, office, nightfall, e, kept)
	other := wanderAt(away.Add(wanderStep), office)
	other.Floor = 1
	drawn(t, e, other)
	at := away.Add(2 * wanderStep)
	got := drawn(t, e, wanderAt(at, office))
	want := drawn(t, testEngine(t), wanderAt(at, office))
	if !reflect.DeepEqual(got.Placements, want.Placements) {
		t.Errorf("shown again: %+v, want as a fresh engine draws it: %+v", got.Placements, want.Placements)
	}
	if stay := drawn(t, kept, wanderAt(at, office)); reflect.DeepEqual(stay.Placements, want.Placements) {
		t.Error("premise: a floor kept shown has its wanderer out")
	}
}

// Review Focus 2: a resize seats the wanderers, as a fresh engine draws them on the
// new layout at that instant.
func TestAResizeSeatsTheWanderers(t *testing.T) {
	office := idlers(nightfall, 8)
	e := testEngine(t)
	desksFor(t, e, wanderAt(nightfall, office), 8)
	desksFor(t, e, sized(wanderAt(nightfall, office), 226, 150), 8)
	away := wanderUntilAway(t, office, nightfall, e)
	at := away.Add(wanderStep)
	got := drawn(t, e, sized(wanderAt(at, office), 226, 150))
	want := drawn(t, testEngine(t), sized(wanderAt(at, office), 226, 150))
	if !reflect.DeepEqual(got.Placements, want.Placements) {
		t.Errorf("resized: %+v, want as a fresh engine draws it: %+v", got.Placements, want.Placements)
	}
}

// anim.rs:86-89: under Still no trip sets off.
func TestUnderStillNobodyLeavesTheirDesk(t *testing.T) {
	office := idlers(nightfall, 8)
	e := testEngine(t)
	desksFor(t, e, wanderAt(nightfall, office), 8)
	first := drawn(t, e, timed(wanderAt(nightfall, office), clock.Still))
	if len(first.Placements) != 8 {
		t.Fatalf("%d figures, want 8", len(first.Placements))
	}
	for at := nightfall.Add(wanderStep); !at.After(nightfall.Add(120 * time.Second)); at = at.Add(wanderStep) {
		if f := drawn(t, e, timed(wanderAt(at, office), clock.Still)); !reflect.DeepEqual(f.Placements, first.Placements) {
			t.Fatalf("%v in: %+v, want as at first: %+v", at.Sub(nightfall), f.Placements, first.Placements)
		}
	}
}

// Every wanderer keeps its figure and its badge, out or at its desk.
func TestAWanderingOfficeKeepsEveryBadge(t *testing.T) {
	office := idlers(nightfall, 8)
	e := testEngine(t)
	desksFor(t, e, wanderAt(nightfall, office), 8)
	var seats map[agent.ID]layout.Point
	away := false
	for at := nightfall; !at.After(nightfall.Add(90 * time.Second)); at = at.Add(wanderStep) {
		f := drawn(t, e, wanderAt(at, office))
		if len(f.Placements) != 8 || len(f.Text.Badges) != 8 {
			t.Fatalf("%v in: %d figures and %d badges, want 8 of each", at.Sub(nightfall), len(f.Placements), len(f.Text.Badges))
		}
		if seats == nil {
			seats = anchors(f)
		}
		away = away || moved(f, seats)
	}
	if !away {
		t.Error("premise: nobody left their seat in 90 s")
	}
}

// pixel_painter/tests.rs:3447 a_bubble_hangs_over_its_speakers_badge_in_both_looks
// (classic half): a bubble hangs over its speaker's badge; one whose speaker is
// drawn nowhere has none.
func TestABubbleHangsOverItsSpeakersBadge(t *testing.T) {
	a := seated("a", 0, agent.IdleActivity())
	b := seated("b", 999, agent.IdleActivity()) // at a desk the layout lacks
	in := live(0, nightfall, peopled(a, b))
	e := testEngine(t)
	ctx, _, ok := e.contextOf(in)
	if !ok {
		t.Fatal("too small")
	}
	l := textOf(in, ctx, ctx.Figures, []chitchat.Bubble{{Text: "ship it!", Speaker: b.ID}, {Text: "LGTM!", Speaker: a.ID}})
	badge := badgeFor(&l, a.ID)
	if badge == nil {
		t.Fatal("premise: a has a badge")
	}
	if want := text.NewBubble(badge, "LGTM!", in.Theme); len(l.Bubbles) != 1 || !l.Bubbles[0].Equal(&want) {
		t.Errorf("the bubbles are %+v, want a's alone: %+v", l.Bubbles, want)
	}
}

// classicWander is the office the reference's pixel painter tests lay out.
func classicWander(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(192, 160), new(layout.ClassicOfficeDesks), 0)
	if !ok {
		t.Fatal("192x160 lays out no office")
	}
	return s
}

// piecesAt is the indexes of s's waypoints at the catalog piece called piece.
func piecesAt(s *layout.Scene, piece string) []int {
	var out []int
	for i, w := range s.Waypoints {
		if w.Piece.Name == piece {
			out = append(out, i)
		}
	}
	return out
}

// sim/mod.rs:1016-1023, 1165-1171: who rests at a social spot is a visitor of its
// venue, a meeting slot's by its room and a couch's by the first couch; every
// spot rested at is busy.
func TestVisitorsAndBusyOfVisits(t *testing.T) {
	s := classicWander(t)
	chairs, couches := piecesAt(s, "meeting_chair"), piecesAt(s, "couch_seat")
	booths, printers := piecesAt(s, "phone_booth"), piecesAt(s, "printer")
	if len(chairs) == 0 || len(couches) < 3 || len(booths) == 0 || len(printers) == 0 {
		t.Fatalf("premise: chairs %v, couches %v, booths %v, printers %v", chairs, couches, booths, printers)
	}
	chair, booth, printer := chairs[0], booths[0], printers[0]
	visits := []figure.Visit{
		{ID: 1, Waypoint: chair},
		{ID: 2, Waypoint: couches[1]},
		{ID: 3, Waypoint: couches[2]},
		{ID: 4, Waypoint: booth},
		{ID: 5, Waypoint: printer},
	}
	if !s.Waypoints[chair].HasGroup {
		t.Fatal("premise: the meeting chair is in a room")
	}
	want := []chitchat.Visitor{
		{Waypoint: chair, ID: 1, Group: s.Waypoints[chair].Group, HasGroup: true},
		{Waypoint: couches[0], ID: 2},
		{Waypoint: couches[0], ID: 3},
		{Waypoint: printer, ID: 5},
	}
	if got := visitorsOf(s, visits); !reflect.DeepEqual(got, want) {
		t.Errorf("visitors %+v, want %+v", got, want)
	}
	busy := busyOf(s, visits)
	visited := []int{chair, couches[1], couches[2], booth, printer}
	for i := range s.Waypoints {
		if got := i < len(busy) && busy[i]; got != slices.Contains(visited, i) {
			t.Errorf("waypoint %d busy %v", i, got)
		}
	}
	if busyOf(s, nil) != nil {
		t.Error("an office nobody visits is busy")
	}
}

// chatters is the sixteen idle agents of walk's exclusive-spot test
// (pixel_painter/tests.rs:4511), at desks 0..15, started and arrived
// t0 - (5 + (i*11)%80) s.
func chatters(t0 time.Time) *agent.Scene {
	slots := make([]*agent.Slot, 0, 16)
	for i := range 16 {
		started := t0.Add(-time.Duration(5+(i*11)%80) * time.Second)
		slots = append(slots, &agent.Slot{
			ID: agent.FromParts("claude-code", fmt.Sprintf("/p/seat%d.jsonl", i)), Source: "claude-code", Cwd: "/p",
			State: agent.IdleActivity(), StateStartedAt: started, LastEventAt: started, CreatedAt: started,
			ArrivedAt: new(started), Desk: &agent.FloorDesk{Index: i},
		})
	}
	return peopled(slots...)
}

// venueOf is v's venue on floor 0 (chitchat.rs:248-292).
func venueOf(v chitchat.Visitor) chitchat.Venue {
	if v.HasGroup {
		return chitchat.Venue{Room: true, ID: v.Group}
	}
	return chitchat.Venue{ID: v.Waypoint}
}

// chitchat.rs:248-292 update_and_collect, end to end: agents wandering on one
// floor meet, and each bubble's speaker shares its venue with another visitor.
func TestAgentsSharingAVenueChat(t *testing.T) {
	s := classicWander(t)
	t0 := nightfall
	office := chatters(t0)
	f := walk.NewFloor(route.NewAStar())
	chats := map[chitchat.Venue]*chitchat.Chat{}
	spoken := 0
	for at := t0; !at.After(t0.Add(15*time.Minute)) && spoken < chitchat.TotalMS/int(wanderStep/time.Millisecond); at = at.Add(wanderStep) {
		step := f.Step(s, office, at, clock.Full)
		visitors := visitorsOf(s, figure.Visits(&figure.Input{
			Scene: s, Figures: &officeWorld().Figures, Signals: &officeWorld().Signals, Agents: office, Poses: step.Poses,
		}))
		bubbles := chitchat.Update(chats, 0, visitors, at)
		if len(bubbles) > 0 {
			spoken++
		}
		for _, b := range bubbles {
			i := slices.IndexFunc(visitors, func(v chitchat.Visitor) bool { return v.ID == b.Speaker })
			if i < 0 {
				t.Fatalf("%v in: %v speaks %q, visiting nowhere", at.Sub(t0), b.Speaker, b.Text)
			}
			venue, with := venueOf(visitors[i]), 0
			for _, v := range visitors {
				if venueOf(v) == venue {
					with++
				}
			}
			if with < 2 {
				t.Errorf("%v in: %v speaks %q alone at %+v", at.Sub(t0), b.Speaker, b.Text, venue)
			}
		}
	}
	if spoken == 0 {
		t.Error("nobody chatted in 15 minutes")
	}
}
