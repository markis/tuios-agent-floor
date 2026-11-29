package figure

import (
	"math"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// Ports of S/pixel_painter/tests.rs.

// The chair, its occupant and the walk that ends there all derive from one point.
func TestASeededSeatMovesTheChairTheSitterAndTheWalkTogether(t *testing.T) {
	offsets := map[int]bool{}
	for x := 20; x < 120; x += 7 {
		for y := 20; y < 90; y += 5 {
			desk := layout.Point{X: x, Y: y}
			for _, f := range []art.Facing{art.South, art.North} {
				center := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk, f, bareOffice)
				if got := seatTopLeft(officeRoom(), center).X; got != center.X-4 {
					t.Errorf("%v facing %d: the sitter starts at %d, its seat is at %d", desk, f, got, center.X)
				}
				offsets[center.X-(x+7)] = true
			}
		}
	}
	for off := range offsets {
		if off < -2 || off > 2 {
			t.Errorf("a nudge of %d", off)
		}
	}
	if len(offsets) < 3 {
		t.Errorf("the seed must vary the offset, saw %v", offsets)
	}
}

func TestDeskWalkAnchorSettlesExactlyOnTheSeat(t *testing.T) {
	for _, desk := range []layout.Point{{X: 40, Y: 30}, {X: 100, Y: 60}, {X: 7, Y: 5}, {}} {
		for _, f := range facings {
			seat := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk, f, bareOffice)
			want := layout.Point{X: max(seat.X-4, 0), Y: max(seat.Y-12, 0)}
			if got := seatTopLeft(officeRoom(), seat); got != want {
				t.Errorf("%v facing %d: %v, want %v", desk, f, got, want)
			}
		}
	}
	for seat, want := range map[layout.Point]layout.Point{
		{}: {}, {X: 3, Y: 11}: {}, {X: 4, Y: 12}: {}, {X: 5, Y: 13}: {X: 1, Y: 1}, {X: 4, Y: 13}: {Y: 1}, {X: 5, Y: 12}: {X: 1},
	} {
		if got := seatTopLeft(officeRoom(), seat); got != want {
			t.Errorf("a seat at %v is drawn from %v, want %v", seat, got, want)
		}
	}
}

func TestDeskSitterFeetRowIsItsSortRowOnTheDocumentedSideOfTheDesk(t *testing.T) {
	for _, desk := range []layout.Point{{X: 40, Y: 30}, {X: 100, Y: 60}} {
		for _, f := range []art.Facing{art.North, art.South} {
			in := inputOf(t, oneDesk(desk, f, bareOffice), rigNow, clock.Still, atDesk(0, 0, agent.IdleActivity()))
			p := onlyOne(t, in)
			if p.TopLeft.Y+12 != p.SortRow {
				t.Errorf("facing %d: its feet's row %d is not its sort row %d", f, p.TopLeft.Y+12, p.SortRow)
			}
			deskRow := desk.Y + layout.DeskFurnitureDef(worldtest.Office().Pack).Visual.H
			if (p.SortRow < deskRow) != (f == art.South) {
				t.Errorf("facing %d: it sorts at %d, its desk at %d", f, p.SortRow, deskRow)
			}
		}
	}
}

// The geometry table's desk height must match the art's: the desk blits one row
// above its own, for its bezel.
func TestDeskSortRowIsTheVisualSouth(t *testing.T) {
	if got, want := layout.DeskFurnitureDef(worldtest.Office().Pack).Visual.H, bundled(t).Piece(art.Desk).FrameAt(0).H()-1; got != want {
		t.Errorf("a desk is %d rows, its art covers %d", got, want)
	}
}

// The desk chair's part: it ties its sitter, and hides them from behind.
func TestASeatTiesItsSitterAndHidesThemOnlyFromBehind(t *testing.T) {
	chairs := 0
	for _, size := range [][2]int{{160, 96}, {192, 158}, {240, 160}, {320, 200}} {
		for floor := range 4 {
			s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(size[0], size[1]), nil, layout.FloorSeed(floor))
			if !ok {
				continue
			}
			sorted := map[int]*layout.Fixture{}
			fixtures := s.Fixtures()
			for i := range fixtures {
				if f := &fixtures[i]; f.Kind == layout.FixtureDeskChair {
					sorted[f.Desk] = f
				}
			}
			for _, p := range Place(inputOf(t, s, rigNow, clock.Full, everyDesk(s, agent.RunningActivity(nil))...)) {
				chair, desk := sorted[p.Desk], s.HomeDesks[p.Desk]
				if (chair != nil) != (desk.Facing == art.North) {
					t.Errorf("desk %d, facing %d, has the chair %v", p.Desk, desk.Facing, chair)
				}
				if chair == nil {
					continue
				}
				chairs++
				if chair.SortRow != p.SortRow || chair.Tie != layout.FixtureOver {
					t.Errorf("desk %d: the chair sorts at %d, tie %d, its sitter at %d", p.Desk, chair.SortRow, chair.Tie, p.SortRow)
				}
				if chair.At.X != p.TopLeft.X {
					t.Errorf("desk %d: the chair is at %d, its sitter at %d", p.Desk, chair.At.X, p.TopLeft.X)
				}
			}
		}
	}
	if chairs == 0 {
		t.Fatal("no chair")
	}
}

func TestABackTurnedSeatPutsTheOccupantPastTheDeskBody(t *testing.T) {
	for _, desk := range []layout.Point{{X: 40, Y: 30}, {X: 100, Y: 60}} {
		far := seatTopLeft(officeRoom(), layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk, art.South, bareOffice))
		near := seatTopLeft(officeRoom(), layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk, art.North, bareOffice))
		if far.Y >= desk.Y {
			t.Errorf("who faces the viewer sits above the desk's row: %v, desk %v", far, desk)
		}
		if near.Y < desk.Y || near.Y >= desk.Y+layout.DeskFurnitureDef(worldtest.Office().Pack).Visual.H {
			t.Errorf("who turns their back reaches the desk's row and overlaps it: %v, desk %v", near, desk)
		}
	}
}

// badgesTopTheirFrames is the badge-anchor rule: over the frame's top center,
// level with the breath-free top or higher only as far as its desk's art.
func badgesTopTheirFrames(t *testing.T, in *Input, ps []Placement) {
	t.Helper()
	for i := range ps {
		p := &ps[i]
		f := in.Pack.Piece(p.Piece).FrameAt(p.Frame)
		desk := in.Scene.HomeDesks[p.Desk]
		top := p.TopLeft.Y + breathOf(p.ID, in.Beat.MS())
		row := desk.At.Y - in.Pack.DeskRise(desk.Facing)
		if p.LabelAnchor.X != p.TopLeft.X+f.W()/2 {
			t.Errorf("desk %d: the badge is off its frame's center: %+v", p.Desk, p)
		}
		if p.LabelAnchor.Y > top || p.LabelAnchor.Y > row || (p.LabelAnchor.Y != row && p.LabelAnchor.Y < top) {
			t.Errorf("desk %d: the badge is at row %d, its frame's top at %d, its desk's art at %d", p.Desk, p.LabelAnchor.Y, top, row)
		}
	}
}

func waitingAtEveryDesk(s *layout.Scene) []*agent.Slot {
	return everyDesk(s, agent.RequiresActionActivity(new("perm")))
}

func TestEverySeatedBadgeTopsItsFrameAndClearsARaisedMonitor(t *testing.T) {
	s := officeOf(t)
	in := inputOf(t, s, rigNow.Add(9*time.Second), clock.Full, waitingAtEveryDesk(s)...)
	ps := Place(in)
	if len(ps) != len(s.HomeDesks) {
		t.Fatalf("%d of %d are drawn", len(ps), len(s.HomeDesks))
	}
	badgesTopTheirFrames(t, in, ps)
	if !slices.ContainsFunc(ps, func(p Placement) bool { return p.LabelAnchor.Y < p.TopLeft.Y }) {
		t.Error("some back-turned sitter's monitor rises over their head")
	}
}

// The breath bobs the sprite, not its badge.
func TestABreathingSittersBadgeHoldsStill(t *testing.T) {
	s := officeOf(t)
	for i := range s.HomeDesks {
		in := inputOf(t, s, rigNow, clock.Full, waitingAtEveryDesk(s)[i])
		tops, badges, rows := map[int]bool{}, map[layout.Point]bool{}, map[int]bool{}
		for step := range 24 {
			p := onlyOne(t, in.at(rigNow.Add(time.Duration(step)*250*time.Millisecond)))
			tops[p.TopLeft.Y], badges[p.LabelAnchor], rows[p.SortRow] = true, true, true
		}
		if len(tops) != 2 {
			t.Errorf("desk %d: the sprite stands at %v", i, tops)
		}
		if len(badges) != 1 || len(rows) != 1 {
			t.Errorf("desk %d: the badge bobbed, %v, or its sort row, %v", i, badges, rows)
		}
	}
}

// The sitter's part: whatever its pose, it breathes.
func TestOnlyAPlacementThatBreathesTakesTheBreath(t *testing.T) {
	s := officeOf(t)
	south := facingDesk(t, s, art.South)
	for _, state := range []agent.Activity{agent.IdleActivity(), agent.RunningActivity(nil), agent.RequiresActionActivity(nil)} {
		in := inputOf(t, s, rigNow, clock.Full, atDesk(0, south, state))
		for ms, want := range map[uint64]int{0: 0, 2249: 0, 2250: 1, 4499: 1, 4500: 0, 6749: 0, 6750: 1} {
			p := onlyOne(t, in.on(clock.BeatAtMS(ms)))
			// a sitter who faces us has no desk art over its head, so its badge's row
			// is the fitted top
			if got := p.LabelAnchor.Y - p.TopLeft.Y; got != want {
				t.Errorf("%v at %d ms: it rose %d, want %d", state.Kind, ms, got, want)
			}
		}
	}
}

// The rest are this port's own.

// At the edge of the canvas and of the insets the fit moves the sprite, by the
// frame it shows, and its badge with it; what it sorts by stays.
func TestASitterIsKeptInsideTheInsets(t *testing.T) {
	idle, typing := agent.IdleActivity(), agent.RunningActivity(nil)
	type (
		pt  [2]int
		box [4]int
	)
	room := box{0, 0, 200, 100}
	for _, c := range []struct {
		name         string
		desk         pt
		facing       art.Facing
		inner        box
		state        agent.Activity
		top, badge   pt
		row          int
		xFromTheSeat bool
	}{
		{"well inside", pt{50, 50}, art.South, room, idle, pt{0, 42}, pt{0, 42}, 54, true},
		// 4-12 saturates
		{"the canvas's top row", pt{50, 0}, art.South, room, idle, pt{0, 0}, pt{0, 0}, 4, true},
		{"a monitor past the top", pt{50, 2}, art.North, room, idle, pt{0, 2}, pt{0, 0}, 14, true},
		{"the insets' top", pt{50, 12}, art.South, box{0, 10, 200, 100}, idle, pt{0, 10}, pt{0, 10}, 16, true},
		// the fit is the sprite's, the ceiling the desk's
		{"a desk under the insets' top", pt{50, 5}, art.South, box{0, 10, 200, 100}, idle, pt{0, 10}, pt{0, 4}, 9, true},
		{"the west inset", pt{4, 50}, art.South, box{20, 0, 100, 100}, idle, pt{20, 42}, pt{24, 42}, 54, false},
		{"the east inset", pt{70, 50}, art.South, box{0, 0, 64, 100}, idle, pt{56, 42}, pt{60, 42}, 54, false},
		{"the south inset", pt{50, 44}, art.North, box{0, 0, 200, 50}, idle, pt{0, 40}, pt{0, 40}, 56, true},
		// an eleventh row for the hands
		{"the south inset, typing", pt{50, 44}, art.North, box{0, 0, 200, 50}, typing, pt{0, 39}, pt{0, 39}, 56, true},
		{"narrower than the sprite", pt{50, 50}, art.South, box{4, 3, 5, 6}, idle, pt{4, 3}, pt{8, 3}, 54, false},
		{"no office at all", pt{50, 50}, art.South, box{}, idle, pt{0, 0}, pt{4, 0}, 54, false},
	} {
		desk := layout.Point{X: c.desk[0], Y: c.desk[1]}
		inner := layout.Bounds{X: c.inner[0], Y: c.inner[1], W: c.inner[2], H: c.inner[3]}
		top, badge := layout.Point{X: c.top[0], Y: c.top[1]}, layout.Point{X: c.badge[0], Y: c.badge[1]}
		if c.xFromTheSeat {
			top.X = seatColumn(desk, inner) - 4
			badge.X = top.X + 4
		}
		// 0 is not in its breath at rest, and 2250 is
		for _, id := range []agent.ID{0, 2250} {
			p := onlyOne(t, inputOf(t, oneDesk(desk, c.facing, inner), rigNow, clock.Still, atDesk(id, 0, c.state)))
			// the breath never goes above the canvas
			want := layout.Point{X: top.X, Y: max(top.Y-breathOf(id, 0), 0)}
			if p.TopLeft != want || p.LabelAnchor != badge || p.SortRow != c.row {
				t.Errorf("%s, %d: at %v, badge %v, row %d; want %v, %v, %d",
					c.name, id, p.TopLeft, p.LabelAnchor, p.SortRow, want, badge, c.row)
			}
		}
	}
}

// An office laid out inside insets keeps every figure inside them.
func TestNoFigureIsDrawnUnderTheChrome(t *testing.T) {
	v := layout.Viewport{Size: layout.Size{W: 200, H: 130}, Insets: layout.Insets{Top: 8, Right: 6, Bottom: 10, Left: 4}}
	s, ok := layout.Compute(worldtest.Office().Pack, v, nil, 0)
	if !ok {
		t.Fatal("no office")
	}
	for _, state := range []agent.Activity{agent.IdleActivity(), agent.RunningActivity(nil), agent.RequiresActionActivity(nil)} {
		in := inputOf(t, s, rigNow, clock.Still, everyDesk(s, state)...)
		ps := Place(in)
		if len(ps) != len(s.HomeDesks) || len(ps) == 0 {
			t.Fatalf("%d of %d are drawn", len(ps), len(s.HomeDesks))
		}
		badgesTopTheirFrames(t, in, ps)
		for i := range ps {
			f := in.Pack.Piece(ps[i].Piece).FrameAt(ps[i].Frame)
			at := ps[i].TopLeft
			if at.X < s.Inner.X || at.Y < s.Inner.Y || at.X+f.W() > s.Inner.Right() || at.Y+f.H() > s.Inner.Bottom() {
				t.Errorf("desk %d: drawn at %v in %+v", ps[i].Desk, at, s.Inner)
			}
		}
	}
}

// 4500 ms, half of it up, phased by the id.
func TestTheBreathIsPhasedByTheID(t *testing.T) {
	s := officeOf(t)
	for _, id := range []agent.ID{0, 1, 2249, 2250, 4499, 4500, 1 << 63, math.MaxUint64, idOf("/a.jsonl")} {
		in := inputOf(t, s, rigNow, clock.Full, atDesk(id, facingDesk(t, s, art.South), agent.RunningActivity(nil)))
		for ms := uint64(0); ms < 9000; ms += 125 {
			for _, at := range []uint64{ms, ms + 1_700_000_000_000} {
				p := onlyOne(t, in.on(clock.BeatAtMS(at)))
				if got, want := p.LabelAnchor.Y-p.TopLeft.Y, breathOf(id, at); got != want {
					t.Errorf("%s at %d ms: it rose %d, want %d", id, at, got, want)
				}
			}
		}
		// at rest it holds the beat's first instant
		still := inputOf(t, s, rigNow, clock.Still, atDesk(id, facingDesk(t, s, art.South), agent.RunningActivity(nil)))
		if p := onlyOne(t, still); p.LabelAnchor.Y-p.TopLeft.Y != breathOf(id, 0) {
			t.Errorf("%s, still: it rose %d", id, p.LabelAnchor.Y-p.TopLeft.Y)
		}
	}
}

// pixel_painter/tests.rs:328 a_seats_view_maps_facing_to_sprite_and_flip.
func TestASeatsViewMapsFacingToSpriteAndFlip(t *testing.T) {
	pos := layout.Point{X: 40, Y: 30}
	catalog := worldtest.Office().Pack.Catalog()
	for _, c := range []struct {
		name   string
		facing art.Facing
		piece  art.Piece
		flip   bool
	}{
		{"couch_seat", art.North, art.BackCouch, false},
		{"meeting_sofa_seat", art.North, art.BackCouch, false},
		{"meeting_sofa_seat", art.South, art.Seated, false},
		{"meeting_chair", art.East, art.SideSeated, false},
		{"meeting_chair", art.West, art.SideSeated, true},
		{"island_stand", art.East, art.Standing, true},
		{"island_stand", art.West, art.Standing, false},
		{"pantry_counter", art.South, art.HoldingCoffee, false},
		{"printer", art.South, art.Standing, false},
	} {
		w := layout.Waypoint{Pos: pos, Facing: c.facing, Piece: catalog[c.name]}
		pose, flip := waypointSeat(officeRoom(), &w).spriteFor(poseSeated)
		if piece := officePiece(pose); piece != c.piece || flip != c.flip {
			t.Errorf("%s facing %d: %v flipped %v, want %v flipped %v", c.name, c.facing, piece, flip, c.piece, c.flip)
		}
	}
}

// pixel_painter/tests.rs:1320 seated_foot_cell_settles_on_the_render_top_left.
func TestASeatedFootCellSettlesOnTheRenderTopLeft(t *testing.T) {
	met := map[string]bool{}
	for floor := range 5 {
		s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(226, 150), nil, layout.FloorSeed(floor))
		if !ok {
			t.Fatalf("floor %d lays out no office", floor)
		}
		for _, w := range s.Waypoints {
			name := w.Piece.Name
			foot, ok := s.SeatFoot(&w)
			switch name {
			case "couch_seat", "meeting_sofa_seat", "meeting_chair":
				if !ok {
					t.Fatalf("%s has no foot cell", name)
				}
				if got, want := walkerTopLeft(officeRoom(), foot), waypointSeat(officeRoom(), &w).renderTopLeft(); got != want {
					t.Errorf("%s at %v: walk settles at %v, seat draws at %v", name, w.Pos, got, want)
				}
			case "pantry_counter", "vending_machine":
				if ok {
					t.Errorf("%s has a foot cell", name)
				}
			}
			met[name] = true
		}
		// The desk's seat is both where its walk ends and where its sitter draws
		// from, so it has nothing to compare here; TestDeskWalkAnchorAndSeatRow
		// (internal/scene/layout/decor_test.go) holds the desk's case.
	}
	for _, name := range []string{"couch_seat", "meeting_sofa_seat", "meeting_chair", "pantry_counter", "vending_machine"} {
		if !met[name] {
			t.Errorf("premise: no %s on floors 0..4", name)
		}
	}
}

// pixel_painter/tests.rs:1370 the_settle_view_matches_the_seated_view_for_every_seat.
func TestTheSettleViewMatchesTheSeatedViewForEverySeat(t *testing.T) {
	s := l158(t)
	north := false
	for _, w := range s.Waypoints {
		foot, ok := s.SeatFoot(&w)
		if !ok {
			continue
		}
		name := w.Piece.Name
		if (name == "couch_seat" || name == "meeting_sofa_seat") && w.Facing == art.North {
			north = true
		}
		want := waypointSeat(officeRoom(), &w)
		got, ok := settleSeat(s, foot)
		if !ok || got != want {
			t.Errorf("%s at %v: settle seat %v %v, want %v", name, w.Pos, got, ok, want)
		}
		switch name {
		case "couch_seat", "meeting_sofa_seat", "meeting_chair", "island_stand":
		default:
			t.Errorf("%s has a foot cell", name)
		}
		piece, _ := want.spriteFor(poseSeated)
		if back, _ := want.settleWalk(); back != (piece == poseBackCouch) {
			t.Errorf("%s: settles from behind %v, sits as %v", name, back, piece)
		}
		if foot != w.Pos {
			if _, ok := settleSeat(s, w.Pos); ok {
				t.Errorf("%s: its own pos %v settles a walk", name, w.Pos)
			}
		}
	}
	if !north {
		t.Error("no north-facing couch or sofa on the floor")
	}
}

// pixel_painter/tests.rs:1432 an_island_settle_sorts_behind_the_counter.
func TestAnIslandSettleSortsBehindTheCounter(t *testing.T) {
	seen := 0
	for seed := range uint64(5) {
		s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(240, 160), new(16), seed)
		if !ok {
			t.Fatal("no office")
		}
		var island *layout.Fixture
		for _, f := range s.Fixtures() {
			if f.Kind == layout.FixtureKitchenIsland {
				island = &f
			}
		}
		for _, w := range s.Waypoints {
			if w.Piece.Name != "island_stand" {
				continue
			}
			seen++
			st, ok := settleSeat(s, w.Pos)
			if !ok || st.sortRow() != w.Pos.Y {
				t.Errorf("seed %d: island seat at %v sorts at %d (%v)", seed, w.Pos, st.sortRow(), ok)
			}
			if island == nil || st.sortRow() >= island.SortRow {
				t.Errorf("seed %d: sorts at %d, not behind the island (%v)", seed, st.sortRow(), island)
			}
		}
	}
	if seen == 0 {
		t.Error("no seed holds an island")
	}
}

// pixel_painter/tests.rs:1477 the_settle_seat_recognizes_the_home_desk.
func TestTheSettleSeatRecognizesTheHomeDesk(t *testing.T) {
	s := l158(t)
	desk := s.HomeDesks[0]
	chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk.At, desk.Facing, s.Inner)
	got, ok := settleSeat(s, chair)
	if !ok || got != deskSeat(s, desk) || got.sortRow() != chair.Y {
		t.Errorf("settle seat %v %v, sort %d, want the desk's at %d", got, ok, got.sortRow(), chair.Y)
	}
}

// pixel_painter/tests.rs:2116 the_rank_offset_table.
func TestTheRankOffsetTable(t *testing.T) {
	catalog := worldtest.Office().Pack.Catalog()
	if got := rankOffsetX(officeRoom(), catalog["couch_seat"], 0); got != 0 {
		t.Errorf("couch rank 0: %d", got)
	}
	for rank, want := range map[int]int{0: 0, 1: 9, 2: -9, 5: 0} {
		if got := rankOffsetX(officeRoom(), catalog["pantry_counter"], rank); got != want {
			t.Errorf("pantry rank %d: %d, want %d", rank, got, want)
		}
	}
}

// pixel_painter/tests.rs:2131 no_exclusive_kind_steps_aside.
func TestNoExclusiveKindStepsAside(t *testing.T) {
	steps := false
	catalog := worldtest.Office().Pack.Catalog()
	for name, piece := range catalog {
		if piece.Pose == "" {
			continue // no agent rests at it
		}
		for rank := range 4 {
			got := rankOffsetX(officeRoom(), piece, rank)
			if piece.Exclusive && got != 0 {
				t.Errorf("exclusive %s steps aside by %d at rank %d", name, got, rank)
			}
			if rank == 1 && got != 0 {
				steps = true
			}
		}
	}
	if rankOffsetX(officeRoom(), catalog["phone_booth"], 1) != 0 {
		t.Error("the phone booth steps aside")
	}
	if !steps {
		t.Error("no kind steps aside")
	}
}
