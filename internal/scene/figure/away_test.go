package figure

import (
	"reflect"
	"slices"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
	"tuios-agent-floor/internal/scene/walk"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// l192 and l158 are the offices the reference's pixel painter tests lay out.
func l192(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(192, 160), new(layout.ClassicOfficeDesks), 0)
	if !ok {
		t.Fatal("192x160 lays out no office")
	}
	return s
}

func l158(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(192, 158), new(layout.ClassicOfficeDesks), 0)
	if !ok {
		t.Fatal("192x158 lays out no office")
	}
	return s
}

// resting is the pose of one at waypoint i.
func resting(i int) *walk.Pose { return &walk.Pose{Rest: walk.AtWaypoint, Waypoint: i} }

// leadAt is the placement of an idle agent at desk 0 with pose p.
func leadAt(t *testing.T, s *layout.Scene, p *walk.Pose) (Placement, *Input) {
	t.Helper()
	slot := atDesk(3, 0, agent.IdleActivity())
	in := inputOf(t, s, rigNow, clock.Full, slot).withPoses(map[agent.ID]walk.Pose{slot.ID: *p})
	return onlyOne(t, in), in
}

// checkDwellerFit checks the badge, the top-left, the sort row and the bare
// effects and glow of waypoint i's dweller p drawn on st.
func checkDwellerFit(t *testing.T, i int, p *Placement, in *Input, st seat) {
	t.Helper()
	f := in.Pack.Piece(p.Piece).FrameAt(p.Frame)
	fitted := keepInside(st.renderTopLeft(), f.W(), f.H(), in.Scene.Inner)
	if want := (layout.Point{X: fitted.X + f.W()/2, Y: fitted.Y}); p.LabelAnchor != want {
		t.Errorf("waypoint %d: badge %v, want %v", i, p.LabelAnchor, want)
	}
	if want := (layout.Point{X: fitted.X, Y: max(fitted.Y-breath(p.ID, in.Beat), 0)}); p.TopLeft != want {
		t.Errorf("waypoint %d: top-left %v, want %v", i, p.TopLeft, want)
	}
	if p.SortRow != st.sortRow() || p.Glow != nil || p.Frame != 0 || len(p.Effects) != 0 || p.Desk != 0 {
		t.Errorf("waypoint %d: sort %d (want %d) glow %v frame %d effects %v desk %d",
			i, p.SortRow, st.sortRow(), p.Glow, p.Frame, p.Effects, p.Desk)
	}
}

// pixel_painter/tests.rs:4849, :4943 a_waypoint_occupant_renders_on_its_seat.
func TestADwellerIsDrawnOnItsSeat(t *testing.T) {
	s := l192(t)
	if len(s.Waypoints) == 0 {
		t.Fatal("no waypoints")
	}
	desk0 := s.HomeDesks[0]
	for i, w := range s.Waypoints {
		stand := s.Stand(&w, desk0.At)
		st := waypointSeat(officeRoom(), &w)
		st.pos = stand
		p, in := leadAt(t, s, resting(i))
		wantPose, wantFlip := st.spriteFor(poseSeated)
		if wantPiece := officePiece(wantPose); p.Piece != wantPiece || p.Flip != wantFlip {
			t.Errorf("waypoint %d (%s): %v flipped %v, want %v flipped %v", i, w.Piece.Name, p.Piece, p.Flip, wantPiece, wantFlip)
		}
		wantTop := layout.Point{X: max(stand.X-4, 0), Y: max(stand.Y-12, 0)}
		if name := w.Piece.Name; name == "couch_seat" || name == "meeting_sofa_seat" || name == "meeting_chair" {
			wantTop.Y = max(stand.Y-7, 0)
		}
		if got := st.renderTopLeft(); got != wantTop {
			t.Errorf("waypoint %d: render top-left %v, want %v", i, got, wantTop)
		}
		checkDwellerFit(t, i, &p, in, st)
	}
}

// sim/mod.rs:840-865: a subagent at a waypoint wears its cap alone.
func TestASubagentDwellerWearsItsCapAlone(t *testing.T) {
	s := l192(t)
	sub := atDesk(4, 0, agent.IdleActivity())
	parent := idOf("/parent.jsonl")
	sub.ParentID = &parent
	in := inputOf(t, s, rigNow, clock.Full, sub).withPoses(map[agent.ID]walk.Pose{sub.ID: *resting(0)})
	capped := onlyOne(t, in)
	if got := kindsOf(&capped); !reflect.DeepEqual(got, []EffectKind{SubagentCap}) {
		t.Errorf("a subagent at a waypoint wears %v", got)
	}
}

// restingTogether places agents, one per desk from 0, resting at waypoint i, in
// id order.
func restingTogether(t *testing.T, s *layout.Scene, i, n int) []Placement {
	t.Helper()
	slots := make([]*agent.Slot, n)
	poses := map[agent.ID]walk.Pose{}
	for d := range slots {
		slots[d] = atDesk(agent.ID(10+d), d, agent.IdleActivity())
		poses[slots[d].ID] = *resting(i)
	}
	ps := Place(inputOf(t, s, rigNow, clock.Full, slots...).withPoses(poses))
	if len(ps) != n {
		t.Fatalf("%d drawn, want %d", len(ps), n)
	}
	return ps
}

// pixel_painter/tests.rs shareable spots step aside (anchors.rs:109-131).
func TestAShareableSpotStepsAside(t *testing.T) {
	s := l192(t)
	shared, seated := -1, -1
	for i, w := range s.Waypoints {
		if !w.Piece.Exclusive && shared < 0 {
			shared = i
		}
		if w.Piece.Name == "couch_seat" && seated < 0 {
			seated = i
		}
	}
	if shared < 0 || seated < 0 {
		t.Fatalf("shareable waypoint %d, couch %d", shared, seated)
	}
	w := &s.Waypoints[shared]
	st := waypointSeat(officeRoom(), w)
	st.pos = s.Stand(w, s.HomeDesks[0].At)
	ps := restingTogether(t, s, shared, 3)
	for r, p := range ps {
		top := st.renderTopLeft()
		top.X = max(top.X+rankOffsetX(officeRoom(), w.Piece, r), 0)
		fr := packOf(t).Piece(p.Piece).FrameAt(0)
		if want := keepInside(top, fr.W(), fr.H(), s.Inner).X; p.TopLeft.X != want {
			t.Errorf("rank %d: x %d, want %d", r, p.TopLeft.X, want)
		}
	}
	if ps[0].TopLeft.X == ps[1].TopLeft.X {
		t.Error("the second at a shareable spot stands where the first does")
	}
	both := restingTogether(t, s, seated, 2)
	if both[0].TopLeft.X != both[1].TopLeft.X {
		t.Errorf("two on one couch seat are at x %d and %d", both[0].TopLeft.X, both[1].TopLeft.X)
	}
}

// pixel_painter sim/mod.rs:1047-1071 aimless_at_renders_standing.
func TestAnAmblerStandsWhereItAmbled(t *testing.T) {
	s := officeOf(t)
	c := s.Corridor
	spot := layout.Point{X: c.X + c.W/2, Y: c.Y + c.H/2}
	p, in := leadAt(t, s, &walk.Pose{Rest: walk.AtSpot, Spot: spot})
	if p.Piece != art.Standing || p.Frame != 0 || p.Flip {
		t.Errorf("%v frame %d flipped %v", p.Piece, p.Frame, p.Flip)
	}
	if want := max(spot.Y-12, 0) + 12; p.SortRow != want {
		t.Errorf("sort row %d, want %d", p.SortRow, want)
	}
	fitted := keepInside(layout.Point{X: spot.X - 4, Y: spot.Y - 12}, 8, 12, s.Inner)
	if want := (layout.Point{X: fitted.X + 4, Y: fitted.Y}); p.LabelAnchor != want {
		t.Errorf("badge %v, want %v", p.LabelAnchor, want)
	}
	if want := (layout.Point{X: fitted.X, Y: max(fitted.Y-breath(p.ID, in.Beat), 0)}); p.TopLeft != want {
		t.Errorf("top-left %v, want %v", p.TopLeft, want)
	}
	if len(p.Effects) != 0 || p.Glow != nil {
		t.Errorf("effects %v glow %v", p.Effects, p.Glow)
	}
}

// pixel_painter sim/mod.rs:1102-1110 carrying_coffee_picks_the_coffee_walk.
func TestAWalkerCarriesItsCoffee(t *testing.T) {
	s := officeOf(t)
	slot := atDesk(3, 0, agent.IdleActivity())
	a := layout.Point{X: s.Corridor.X + 20, Y: s.Corridor.Y + 2}
	place := func(seg physics.Segment, coffee bool) Placement {
		pose := walking(seg)
		pose.Coffee = coffee
		in := inputOf(t, s, rigNow, clock.Full, slot).withPoses(map[agent.ID]walk.Pose{slot.ID: pose})
		return onlyOne(t, in)
	}
	east := legFrom(a, layout.Point{X: a.X + 20, Y: a.Y})
	p := place(east, true)
	if p.Piece != art.WalkingCoffee {
		t.Fatalf("east with coffee: %v", p.Piece)
	}
	if want := WalkFrame(east.Traveled(), packOf(t).Piece(art.WalkingCoffee)); p.Frame != want {
		t.Errorf("frame %d, want %d", p.Frame, want)
	}
	if p := place(legFrom(layout.Point{X: a.X, Y: a.Y + 20}, a), true); p.Piece != art.WalkingBack {
		t.Errorf("north with coffee: %v", p.Piece)
	}
	if p := place(east, false); p.Piece != art.Walking {
		t.Errorf("east without: %v", p.Piece)
	}
}

// pixel_painter sim/mod.rs:1094 settle_walk_takes_the_seats_view.
func TestAWalkerSettlingOntoASeatTakesTheSeatsView(t *testing.T) {
	s := l158(t)
	slot := atDesk(3, 0, agent.IdleActivity())
	checked := map[string]bool{}
	for _, w := range s.Waypoints {
		foot, ok := s.SeatFoot(&w)
		if !ok {
			continue
		}
		piece, flip := art.Walking, false
		var sortRow int
		switch name := w.Piece.Name; {
		case (name == "couch_seat" || name == "meeting_sofa_seat") && w.Facing == art.North:
			piece, sortRow = art.WalkingBack, layout.SeatedSortRow(officeRoom(), w.Pos)
		case name == "meeting_chair" && w.Facing == art.West:
			flip, sortRow = true, layout.SeatedSortRow(officeRoom(), w.Pos)
		case name == "island_stand" && w.Facing == art.East:
			flip, sortRow = true, w.Pos.Y
		default:
			continue
		}
		checked[w.Piece.Name] = true
		from := layout.Point{X: foot.X, Y: foot.Y - 10}
		for _, seg := range []physics.Segment{legFrom(from, foot), legFrom(foot, from)} {
			p := walkerOn(t, s, slot, seg)
			if p.Piece != piece || p.Flip != flip || p.SortRow != sortRow {
				t.Errorf("%s facing %d %v->%v: %v flipped %v sort %d, want %v flipped %v sort %d",
					w.Piece.Name, w.Facing, seg.From(), seg.To(), p.Piece, p.Flip, p.SortRow, piece, flip, sortRow)
			}
		}
	}
	if len(checked) < 2 {
		t.Errorf("only %v of the seats were exercised", checked)
	}
}

// Visits are who rests at a waypoint.
func TestVisitsAreWhoRestsAtAWaypoint(t *testing.T) {
	s := l192(t)
	a, b, c := atDesk(3, 0, agent.IdleActivity()), atDesk(4, 1, agent.IdleActivity()), atDesk(5, 2, agent.IdleActivity())
	in := inputOf(t, s, rigNow, clock.Full, a, b, c).withPoses(map[agent.ID]walk.Pose{
		a.ID: *resting(2), b.ID: {}, c.ID: *resting(len(s.Waypoints)),
	})
	if got, want := Visits(in), []Visit{{ID: a.ID, Waypoint: 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("visits %v, want %v", got, want)
	}
	for _, p := range Place(in) {
		if p.ID == c.ID {
			t.Error("one at a waypoint the layout lacks is drawn")
		}
	}
	if got := Visits(inputOf(t, s, rigNow, clock.Full, a)); len(got) != 0 {
		t.Errorf("without poses: %v", got)
	}
}

// pixel_painter sim/mod.rs:381-391 a_screen_lights_only_for_its_seated_occupant.
func TestAScreenLightsOnlyForItsSeatedOccupant(t *testing.T) {
	desk := layout.Point{X: 40, Y: 30}
	sc := oneDesk(desk, art.North, bareOffice)
	// A couch seat as Compute builds it: one built by hand has no kind.
	floor := l192(t)
	couch := slices.IndexFunc(floor.Waypoints, func(w layout.Waypoint) bool { return w.Piece.Name == "couch_seat" })
	if couch < 0 {
		t.Fatal("premise: no couch seat on the 192x160 floor")
	}
	sc.Waypoints = []layout.Waypoint{floor.Waypoints[couch]}
	slot := atDesk(3, 0, agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit}))
	in := inputOf(t, sc, rigNow, clock.Full, slot)
	if Desks(in.withPoses(map[agent.ID]walk.Pose{slot.ID: *resting(0)}))[0].Screen != nil {
		t.Error("the screen of an empty chair is lit")
	}
	if Desks(in.withPoses(map[agent.ID]walk.Pose{slot.ID: {Rest: walk.AtSpot}}))[0].Screen != nil {
		t.Error("the screen of one at a spot is lit")
	}
	if Desks(in.withPoses(map[agent.ID]walk.Pose{slot.ID: {}}))[0].Screen == nil {
		t.Error("the screen of its sitter is dark")
	}
}

// pixel_painter/tests.rs:5175 every_figure_stays_inside_the_insets.
func TestAFigureAwayIsKeptInsideTheInsets(t *testing.T) {
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(120, 60), nil, 0)
	if !ok {
		t.Fatal("no office")
	}
	in0 := s.Inner
	inside := func(name string, p Placement, in *Input) {
		f := in.Pack.Piece(p.Piece).FrameAt(p.Frame)
		x, y := p.LabelAnchor.X-f.W()/2, p.LabelAnchor.Y
		if x < in0.X || y < in0.Y || x+f.W() > in0.Right() || y+f.H() > in0.Bottom() {
			t.Errorf("%s: a %dx%d frame at (%d,%d) leaves %v", name, f.W(), f.H(), x, y, in0)
		}
	}
	for i := range s.Waypoints {
		p, in := leadAt(t, s, resting(i))
		inside("waypoint", p, in)
	}
	for _, c := range []layout.Point{
		{X: in0.X, Y: in0.Y}, {X: in0.Right() - 1, Y: in0.Y}, {X: in0.X, Y: in0.Bottom() - 1}, {X: in0.Right() - 1, Y: in0.Bottom() - 1},
	} {
		p, in := leadAt(t, s, &walk.Pose{Rest: walk.AtSpot, Spot: c})
		inside("ambler", p, in)
	}
}
