package figure

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
	"tuios-agent-floor/internal/scene/walk"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func packOf(t *testing.T) *art.Pack {
	t.Helper()
	return worldtest.Office().Pack
}

// withPoses is in with agent poses set.
func (in *Input) withPoses(p map[agent.ID]walk.Pose) *Input {
	c := *in
	c.Poses = p
	return &c
}

// walking is a walk pose on a segment.
func walking(seg physics.Segment) walk.Pose { return walk.Pose{Walking: true, Segment: seg} }

// pose/pure/tests.rs:312 a_walk_steps_by_the_ground_it_covers.
func TestAWalkStepsByTheGroundItCovers(t *testing.T) {
	walkAnim := packOf(t).Piece(art.Walking)
	if len(walkAnim.Frames()) != 8 || walkAnim.Stride() != 24 {
		t.Fatalf("the walk is %d frames of stride %d", len(walkAnim.Frames()), walkAnim.Stride())
	}
	for traveled, frame := range map[uint32]int{0: 0, 29: 0, 30: 1, 240: 0} {
		if got := WalkFrame(traveled, walkAnim); got != frame {
			t.Errorf("%d in: frame %d, want %d", traveled, got, frame)
		}
	}
}

// pose/pure/tests.rs:250 a_walking_person_never_slides.
func TestAWalkingPersonNeverSlides(t *testing.T) {
	walkAnim := packOf(t).Piece(art.Walking)
	perFrame := float64(walkAnim.Stride()) / float64(len(walkAnim.Frames()))
	var fastest agent.ID
	best := float32(-1)
	for i := range 256 {
		id := agent.FromParts("claude-code", fmt.Sprintf("/p/fast%d.jsonl", i))
		if m := physics.SpeedMult(id); m > best {
			best, fastest = m, id
		}
	}
	if best <= 1.176 {
		t.Fatalf("the fastest agent's speed is %v", best)
	}
	const px = 200
	length := uint32(px) * physics.OctileStraightCost
	for _, intent := range []physics.Intent{physics.Entry, physics.WanderOut, physics.SnapBack} {
		prof := physics.WalkProfile(length, intent, fastest)
		turns, last := 0, -1
		for ms := uint64(0); ms <= prof.DurationMS; ms += 33 {
			seg := physics.Straight(layout.Point{}, layout.Point{X: px}, physics.WalkProgress(&prof, ms))
			frame := WalkFrame(seg.Traveled(), walkAnim)
			if last >= 0 && frame != last {
				turns++
			}
			last = frame
		}
		if want := px / perFrame; math.Abs(float64(turns)-want) > 1 {
			t.Errorf("intent %d: %d steps over %d px, %v by its stride", intent, turns, px, want)
		}
	}
}

// opaqueCols are the columns of row y of f that are drawn.
func opaqueCols(f *art.Frame, y int) []int {
	var xs []int
	for x := range f.W() {
		if p, _ := f.Get(x, y); p.Opaque {
			xs = append(xs, x)
		}
	}
	return xs
}

// hipsRow is the row under the last full-width one of f, where a dropped hand
// hangs.
func hipsRow(f *art.Frame) int {
	for y := f.H() - 1; y >= 0; y-- {
		if len(opaqueCols(f, y)) == f.W() {
			return y + 1
		}
	}
	return 0
}

// pose/pure/tests.rs:334 a_base_walker_keeps_the_standing_figure.
func TestABaseWalkerKeepsTheStandingFigure(t *testing.T) {
	stand := packOf(t).Piece(art.Standing).FrameAt(0)
	hips := hipsRow(stand)
	if hips == 0 {
		t.Fatal("no full-width row")
	}
	for _, piece := range []art.Piece{art.Walking, art.WalkingBack, art.WalkingCoffee} {
		for i, f := range packOf(t).Piece(piece).Frames() {
			if f.W() != stand.W() || f.H() != stand.H() {
				t.Fatalf("%v %d is %dx%d", piece, i, f.W(), f.H())
			}
			for y := range f.H() {
				got, rest := opaqueCols(f, y), opaqueCols(stand, y)
				if err := sameFigureRow(y, hips, f.H()-1, f.W(), got, rest); err != "" {
					t.Errorf("%v %d: %s", piece, i, err)
				}
			}
		}
	}
}

// sameFigureRow is what row y of a walk frame, got, breaks of the standing figure's
// rest: a hand may hang at the hips' sides, a foot step a column or clear the
// ground, and every other row is the same.
func sameFigureRow(y, hips, ground, w int, got, rest []int) string {
	near := func(x int) bool { return slices.ContainsFunc(rest, func(r int) bool { return r-x <= 1 && x-r <= 1 }) }
	switch y {
	case hips:
		for _, x := range got {
			if !slices.Contains(rest, x) && x != 0 && x != w-1 {
				return fmt.Sprintf("hips %v", got)
			}
		}
		for _, x := range rest {
			if !slices.Contains(got, x) {
				return fmt.Sprintf("hips %v", got)
			}
		}
	case ground:
		if !slices.ContainsFunc(got, func(x int) bool { return !near(x) }) {
			return ""
		}
		return fmt.Sprintf("feet %v", got)
	default:
		if !slices.Equal(got, rest) {
			return fmt.Sprintf("row %d is %v, want %v", y, got, rest)
		}
	}
	return ""
}

// pose/pure/tests.rs:383 a_walker_s_dust_rises_under_its_planted_foot, for
// every walker the office draws: the office's and the study room's walks, and
// each of the hawkthorne cast's, among them the skirts and dresses, whose hem
// is wider than their shoes.
//
// The planted foot (PlantedFoot) is the one a walker bears its weight on in
// that frame, so it stands on the ground: the frame's bottom row. Its dust,
// read back in the art's own columns (unmirrored when the figure is drawn
// mirrored), is on that row's shoe on the planted foot's side: every column
// from the row's westmost opaque one to the dust's is opaque for the art's
// west foot, and every column from the dust's to the row's eastmost opaque one
// for its east foot. That holds drawn as the art is and mirrored. And the walks
// pass a foot: somewhere the dust of the other, lifted foot would land on a
// bare column of the bottom row, which shows the check tells the feet apart.
func TestAWalkersDustRisesUnderItsPlantedFoot(t *testing.T) {
	walks := []art.Piece{art.Walking, art.WalkingBack, art.WalkingCoffee}
	study, err := world.Load("study-room")
	if err != nil {
		t.Fatal(err)
	}
	for _, theme := range []struct {
		name string
		pack *art.Pack
	}{{"office", packOf(t)}, {"study-room", study.Pack}} {
		passing := 0
		for _, piece := range walks {
			passing += checkDustUnderPlantedFoot(t, fmt.Sprintf("%s %v", theme.name, piece), theme.pack.Piece(piece))
		}
		if passing == 0 {
			t.Errorf("%s: the walks never pass a foot", theme.name)
		}
	}
	w, err := world.Load("hawkthorne")
	if err != nil {
		t.Fatal(err)
	}
	c := w.Figures.Characters
	passing := 0
	for i, ch := range c.Characters {
		for _, piece := range walks {
			name, ok := c.Draws(i, piece.Name())
			if !ok || w.Pack.Named(name) == nil {
				t.Fatalf("hawkthorne %s draws no %v", ch.Name, piece)
			}
			passing += checkDustUnderPlantedFoot(t, "hawkthorne "+name, w.Pack.Named(name))
		}
	}
	if passing == 0 {
		t.Error("hawkthorne: the walks never pass a foot")
	}
}

// checkDustUnderPlantedFoot is that the dust of each frame of anim, drawn as
// the art is and mirrored, is on the bottom row's shoe of the planted foot
// (TestAWalkersDustRisesUnderItsPlantedFoot); it is how many of them the
// lifted foot's dust would land on a bare column of the bottom row.
func checkDustUnderPlantedFoot(t *testing.T, where string, anim *art.Sprite) int {
	t.Helper()
	frames, passing := anim.Frames(), 0
	for i, f := range frames {
		ground := opaqueCols(f, f.H()-1)
		if len(ground) == 0 {
			t.Errorf("%s %d: nothing on the ground", where, i)
			continue
		}
		// artCol is the column of f, in the art's own columns, a dust under foot
		// rises at, the figure drawn mirrored or not.
		artCol := func(foot uint64, flip bool) int {
			e := Effect{Kind: WalkingDust, Phase: foot, Flip: flip}
			x := e.sized(f).Cells()[0].At.X
			if flip {
				x = f.W() - 1 - x
			}
			return x
		}
		// onShoe is whether every column of the bottom row from x out to its
		// westmost opaque one, for the west foot, or its eastmost, for the
		// east, is opaque.
		onShoe := func(x int, west bool) bool {
			from, to := ground[0], x
			if !west {
				from, to = x, ground[len(ground)-1]
			}
			if from > to {
				return false
			}
			for c := from; c <= to; c++ {
				if !slices.Contains(ground, c) {
					return false
				}
			}
			return true
		}
		west := PlantedFoot(i, len(frames), false) == 1
		for _, flip := range []bool{false, true} {
			foot := uint64(PlantedFoot(i, len(frames), flip))
			if x := artCol(foot, flip); !onShoe(x, west) {
				t.Errorf("%s %d (flip %v): the dust at column %d is not under the planted %s foot's shoe on the ground, %v",
					where, i, flip, x, map[bool]string{true: "west", false: "east"}[west], ground)
			}
			if !slices.Contains(ground, artCol(1-foot, flip)) {
				passing++
			}
		}
	}
	return passing
}

// pose/pure/tests.rs:416 the_planted_foot_changes_at_the_halfway_strike.
func TestThePlantedFootChangesAtTheHalfwayStrike(t *testing.T) {
	for _, east := range [][]int{{0, 1}, {0, 0, 0, 0, 1, 1, 1, 1}} {
		for i, foot := range east {
			if got := PlantedFoot(i, len(east), false); got != foot {
				t.Errorf("%d of %d: %d", i, len(east), got)
			}
			if got := PlantedFoot(i, len(east), true); got != 1-foot {
				t.Errorf("%d of %d, mirrored: %d", i, len(east), got)
			}
		}
	}
}

// corridorLeg is a leg 20 px east along the corridor, halfway along it.
func corridorLeg(s *layout.Scene) physics.Segment {
	a := layout.Point{X: s.Corridor.X + 20, Y: s.Corridor.Y + 2}
	return legFrom(a, layout.Point{X: a.X + 20, Y: a.Y})
}

func legFrom(a, b layout.Point) physics.Segment {
	return physics.Straight(a, b, physics.LegOf(1, 2))
}

func walkerOn(t *testing.T, s *layout.Scene, slot *agent.Slot, seg physics.Segment) Placement {
	t.Helper()
	in := inputOf(t, s, rigNow, clock.Full, slot).withPoses(map[agent.ID]walk.Pose{slot.ID: walking(seg)})
	return onlyOne(t, in)
}

func TestAWalkerFacesTheWayItGoes(t *testing.T) {
	s := officeOf(t)
	slot := atDesk(3, 0, agent.IdleActivity())
	a := layout.Point{X: s.Corridor.X + 20, Y: s.Corridor.Y + 2}
	for _, c := range []struct {
		name     string
		from, to layout.Point
		piece    art.Piece
		flip     bool
		backward bool
	}{
		{"east", a, layout.Point{X: a.X + 20, Y: a.Y}, art.Walking, false, false},
		{"west", layout.Point{X: a.X + 20, Y: a.Y}, a, art.Walking, true, false},
		{"up", layout.Point{X: a.X, Y: a.Y + 20}, a, art.WalkingBack, false, false},
		{"down", a, layout.Point{X: a.X, Y: a.Y + 20}, art.Walking, false, false},
		{"up and west", layout.Point{X: a.X + 10, Y: a.Y + 10}, a, art.Walking, true, false},
	} {
		p := walkerOn(t, s, slot, legFrom(c.from, c.to))
		if p.Piece != c.piece || p.Flip != c.flip {
			t.Errorf("%s: %v flipped %v, want %v flipped %v", c.name, p.Piece, p.Flip, c.piece, c.flip)
		}
	}
}

func TestAWalkerSettlingOntoItsChairTakesTheSeatsView(t *testing.T) {
	s := officeOf(t)
	slot := atDesk(3, 0, agent.IdleActivity())
	for i, d := range s.HomeDesks {
		chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, d.At, d.Facing, s.Inner)
		// pixel_painter/tests.rs:1477: desks face only north or south
		// (DeskWalkAnchorFacing), so a chair of another facing has no view to take.
		if d.Facing != art.North && d.Facing != art.South {
			continue
		}
		want := art.Walking
		if d.Facing == art.North {
			want = art.WalkingBack
		}
		// from the east, the way that would mirror it; and from the south, the way that would show its back
		for _, other := range []layout.Point{{X: chair.X - 6, Y: chair.Y}, {X: chair.X, Y: chair.Y + 6}, {X: chair.X, Y: chair.Y - 6}} {
			for _, seg := range []physics.Segment{legFrom(other, chair), legFrom(chair, other)} {
				slot.Desk = &agent.FloorDesk{Index: i}
				p := walkerOn(t, s, slot, seg)
				if p.Piece != want || p.Flip || p.SortRow != chair.Y {
					t.Errorf("desk %d (%v), %v->%v: %v flipped %v sort %d, want %v unflipped sort %d",
						i, d.Facing, seg.From(), seg.To(), p.Piece, p.Flip, p.SortRow, want, chair.Y)
				}
			}
		}
		if i > 8 {
			break
		}
	}
}

func TestAWalkerStandsOnItsFeetWithoutBreath(t *testing.T) {
	s := officeOf(t)
	pack := packOf(t)
	slot := atDesk(3, 0, agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit}))
	seg := corridorLeg(s)
	at := seg.At()
	in := inputOf(t, s, rigNow, clock.Full, slot).withPoses(map[agent.ID]walk.Pose{slot.ID: walking(seg)})
	for _, ms := range []uint64{0, 2250} {
		p := onlyOne(t, in.on(clock.BeatAtMS(ms)))
		want := keepInside(layout.Point{X: at.X - 4, Y: at.Y - 12}, 8, 12, s.Inner)
		if p.TopLeft != want {
			t.Errorf("beat %d: top-left %v, want %v", ms, p.TopLeft, want)
		}
		if p.LabelAnchor != (layout.Point{X: p.TopLeft.X + 4, Y: p.TopLeft.Y}) {
			t.Errorf("badge at %v", p.LabelAnchor)
		}
		if p.SortRow != at.Y || p.Glow != nil {
			t.Errorf("sort row %d, glow %v", p.SortRow, p.Glow)
		}
		if p.Frame != WalkFrame(seg.Traveled(), pack.Piece(art.Walking)) {
			t.Errorf("frame %d", p.Frame)
		}
	}
}

func TestAWalkerRaisesDustAndCarriesNoMark(t *testing.T) {
	s := officeOf(t)
	pack := packOf(t)
	th := inputOf(t, s, rigNow, clock.Full).Theme
	child := atDesk(5, 0, agent.RunningActivity(nil))
	child.ParentID = new(agent.ID(9))
	for _, c := range []struct {
		slot *agent.Slot
		want []EffectKind
	}{
		{atDesk(3, 0, agent.IdleActivity()), []EffectKind{WalkingDust}},
		{atDesk(3, 0, agent.RequiresActionActivity(nil)), []EffectKind{WalkingDust}},
		{child, []EffectKind{WalkingDust, SubagentCap}},
	} {
		for _, flip := range []bool{false, true} {
			seg := corridorLeg(s)
			if flip {
				seg = legFrom(seg.To(), seg.From())
			}
			p := walkerOn(t, s, c.slot, seg)
			if got := kindsOf(&p); !slices.Equal(got, c.want) {
				t.Fatalf("%v carries %v, want %v", c.slot.State.Kind, got, c.want)
			}
			dust := p.Effects[0]
			if dust.At != DustAt(s.Room(), p.TopLeft) || dust.Ink != th.Effects.WalkingDust ||
				dust.Phase != uint64(PlantedFoot(p.Frame, len(pack.Piece(art.Walking).Frames()), p.Flip)) {
				t.Errorf("dust %+v", dust)
			}
			cells := dust.Cells()
			x := 6
			if dust.Phase == 1 {
				x = 1
			}
			at := layout.Point{X: p.TopLeft.X + x, Y: p.TopLeft.Y + 12}
			if len(cells) != 1 || cells[0].At != at || cells[0].Alpha != 0.45 || cells[0].C != th.Effects.WalkingDust {
				t.Errorf("dust cells %+v", cells)
			}
		}
	}
}

func TestAMirroredWalkersCapMirrorsWithIt(t *testing.T) {
	s := officeOf(t)
	pack := packOf(t)
	child := atDesk(5, 0, agent.RunningActivity(nil))
	child.ParentID = new(agent.ID(9))
	east := walkerOn(t, s, child, corridorLeg(s))
	seg := corridorLeg(s)
	west := walkerOn(t, s, child, legFrom(seg.To(), seg.From()))
	if !west.Flip || east.Flip {
		t.Fatal("not mirrored as walked")
	}
	if east.Frame != west.Frame {
		// the same ground covered on both legs: the same frame
		t.Fatalf("frames %d, %d", east.Frame, west.Frame)
	}
	head, _, ok := pack.Piece(west.Piece).Head(west.Frame)
	if !ok {
		t.Fatal("no head")
	}
	we, ee := west.Effects[1], east.Effects[1]
	if we.At.X != west.TopLeft.X+7-head.X {
		t.Errorf("brow at %d, want %d", we.At.X, west.TopLeft.X+7-head.X)
	}
	// the unflipped cap, mirrored about the brow
	un := Effect{Kind: SubagentCap, At: layout.Point{X: 50, Y: 40}, Ink: ee.Ink, Line: ee.Line, View: ee.View}
	fl := un
	fl.Flip = true
	got := map[layout.Point]Cell{}
	for _, c := range fl.Cells() {
		got[c.At] = c
	}
	want := un.Cells()
	if len(got) != len(want) {
		t.Fatalf("%d cells, want %d", len(got), len(want))
	}
	for _, c := range want {
		m := layout.Point{X: 2*un.At.X - c.At.X, Y: c.At.Y}
		if g, ok := got[m]; !ok || g.C != c.C {
			t.Errorf("cell %v mirrors to %v: %+v", c.At, m, g)
		}
	}
	if !we.Flip {
		t.Error("the cap is not flipped")
	}
}

func TestPosesDecideWhoIsDrawn(t *testing.T) {
	s := officeOf(t)
	seated := atDesk(3, 0, agent.IdleActivity())
	absent := atDesk(4, 1, agent.IdleActivity())
	leaver := atDesk(5, 2, agent.IdleActivity())
	leaver.ExitingAt = new(rigNow)
	base := inputOf(t, s, rigNow, clock.Full, seated, absent, leaver)
	want := Place(inputOf(t, s, rigNow, clock.Full, seated))
	in := base.withPoses(map[agent.ID]walk.Pose{seated.ID: {}})
	if got := Place(in); !reflect.DeepEqual(got, want) {
		t.Errorf("a seated pose: %+v, want %+v", got, want)
	}
	seg := corridorLeg(s)
	in = base.withPoses(map[agent.ID]walk.Pose{seated.ID: {}, leaver.ID: walking(seg)})
	got := Place(in)
	if len(got) != 2 || got[1].ID != leaver.ID || got[1].Piece != art.Walking {
		t.Errorf("a leaver walking: %+v", got)
	}
}

func TestAWalkerLightsNoScreen(t *testing.T) {
	desk := layout.Point{X: 40, Y: 30}
	sc := oneDesk(desk, art.North, bareOffice)
	slot := atDesk(3, 0, agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit}))
	slot.TokensUsed = firstTierTokens
	in := inputOf(t, sc, rigNow, clock.Full, slot)
	seated := Desks(in.withPoses(map[agent.ID]walk.Pose{slot.ID: {}}))[0]
	if seated.Screen == nil {
		t.Fatal("a seated typist's screen is dark")
	}
	chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk, art.North, bareOffice)
	seg := legFrom(layout.Point{X: chair.X, Y: chair.Y + 20}, chair)
	got := Desks(in.withPoses(map[agent.ID]walk.Pose{slot.ID: walking(seg)}))[0]
	if got.Screen != nil || got.Tier != seated.Tier || got.Tier == 0 {
		t.Errorf("walking: screen %v tier %d, seated tier %d", got.Screen, got.Tier, seated.Tier)
	}
	if want := Desks(in)[0]; !reflect.DeepEqual(want, seated) {
		t.Errorf("without poses: %+v, want %+v", want, seated)
	}
}

// sim/mod.rs:811-813: sheet_fall is set whatever the tier.
func TestASheetAtTierZeroIsInTheAirButNotDrawn(t *testing.T) {
	slot := atDesk(3, 0, agent.IdleActivity())
	slot.TokensUsed = 0
	slot.LastUsage = spent(bigSpend, rigNow).LastUsage
	d := Desks(inputOf(t, oneDesk(layout.Point{X: 40, Y: 30}, art.South, bareOffice), rigNow, clock.Full, slot))[0]
	if d.Tier != 0 || d.Sheet == nil || d.Papers != nil {
		t.Errorf("tier %d, sheet %v, papers %v", d.Tier, d.Sheet, d.Papers)
	}
}
