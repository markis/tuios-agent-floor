package paint

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// tierTokens are the tokens one step past each paper tier.
var tierTokens = []uint64{0, 400_000, 3_000_000, 20_000_000}

// sitter is an agent in state at desk index of the floor, whose state and
// session began at at.
func sitter(name string, index int, state agent.Activity, at time.Time) *agent.Slot {
	return &agent.Slot{
		ID: agent.FromParts("claude-code", name), Source: "claude-code", Cwd: "/w/" + name,
		State: state, StateStartedAt: at, CreatedAt: at, LastEventAt: at, Desk: &agent.FloorDesk{Index: index},
	}
}

func editing() agent.Activity { return agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit}) }

// withAgents is ctx with slots in its office, placed as the engine places them.
// The lights stay ctx's.
func withAgents(ctx *Context, slots ...*agent.Slot) *Context {
	c := *ctx
	c.Agents = agent.UniformScene(16)
	for _, s := range slots {
		c.Agents.Agents[s.ID] = s
	}
	in := &figure.Input{
		Scene: c.Scene, Pack: c.Pack, Theme: c.Theme, Figures: &worldtest.Office().Figures, Signals: &worldtest.Office().Signals,
		Agents: c.Agents, Now: c.Timing.Now, Beat: c.Timing.Beat, Motion: clock.Full,
	}
	c.Figures, c.Desks, c.Looks = figure.Place(in), figure.Desks(in), figure.NewCache(c.Pack)
	c.Looks.Wear(&worldtest.Office().Figures)
	return &c
}

// busyOffice is s at now with an agent at every desk: at work, waiting and
// asleep in turn, with towers of every tier, one sheet in the air and one team
// in caps.
func busyOffice(tb testing.TB, s *layout.Scene, th *theme.Theme, now time.Time) *Context {
	tb.Helper()
	states := []agent.Activity{editing(), agent.RequiresActionActivity(nil), agent.IdleActivity(), agent.RunningActivity(nil)}
	slots := make([]*agent.Slot, 0, len(s.HomeDesks))
	for i := range s.HomeDesks {
		sl := sitter(fmt.Sprintf("desk-%d", i), i, states[i%len(states)], now.Add(-time.Minute))
		sl.TokensUsed = tierTokens[i%len(tierTokens)]
		slots = append(slots, sl)
	}
	slots[1].LastUsage = &agent.UsageObservation{Delta: 1 << 20, SeenAt: now.Add(-300 * time.Millisecond)}
	slots[2].ParentID, slots[3].ParentID = new(slots[0].ID), new(slots[0].ID)
	return withAgents(emptyOffice(tb, s, th, now, sky.Clear), slots...)
}

// Ports of S/pixel_painter/tests.rs, of the y-sort.

func TestDrawablesSortAscendingBySortRow(t *testing.T) {
	queue := []drawable{{row: 30}, {row: 10}, {row: 20}}
	sortDrawables(queue)
	rows := []int{queue[0].row, queue[1].row, queue[2].row}
	if !slices.Equal(rows, []int{10, 20, 30}) {
		t.Errorf("rows %v", rows)
	}
}

// tagged is a drawable that paints its tag into the one pixel of a 1x1 buffer.
func tagged(row int, l layer, tag uint8) drawable {
	return standIn(row, l, layout.Bounds{W: 1, H: 1}, pix.RGB{R: tag})
}

func tags(queue []drawable) []uint8 {
	out := make([]uint8, 0, len(queue))
	for _, d := range queue {
		buf := pix.NewBuffer(1, 1, black)
		d.paint(nil, buf)
		out = append(out, buf.At(0, 0).R)
	}
	return out
}

func TestDrawablesSortIsStableOnTies(t *testing.T) {
	queue := []drawable{tagged(10, underFigures, 1), tagged(10, underFigures, 2), tagged(10, underFigures, 3)}
	sortDrawables(queue)
	if got := tags(queue); !slices.Equal(got, []uint8{1, 2, 3}) {
		t.Errorf("painted in the order %v", got)
	}
}

// Which of a fixture and a figure tied on a row paints on top is the layer's
// call, not the queue's: queued in the reverse of paint order, they still paint
// fixture under, creature, figure, fixture over.
func TestATiedRowPaintsByLayerWhateverTheQueueOrder(t *testing.T) {
	queue := []drawable{tagged(10, overFigures, 3), tagged(10, figureLayer, 2), tagged(10, creatureLayer, 4), tagged(10, underFigures, 1)}
	sortDrawables(queue)
	layers := []layer{queue[0].layer, queue[1].layer, queue[2].layer, queue[3].layer}
	if !slices.Equal(layers, []layer{underFigures, creatureLayer, figureLayer, overFigures}) {
		t.Errorf("layers %v", layers)
	}
}

// The layer only breaks a tie: a row north still paints first.
func TestARowNorthPaintsFirstWhateverItsLayer(t *testing.T) {
	queue := []drawable{tagged(10, underFigures, 2), tagged(5, overFigures, 1)}
	sortDrawables(queue)
	if got := tags(queue); !slices.Equal(got, []uint8{1, 2}) || queue[0].row != 5 {
		t.Errorf("painted %v", got)
	}
}

// A figure is queued on its seat's row, tied between the fixtures under it and
// those over it, in id order.
func TestAFigureIsQueuedOnItsSeatsRow(t *testing.T) {
	s := office(t, 168, 116)
	ctx := busyOffice(t, s, normal(), atHour(10))
	queue := queueFigures(ctx)
	if len(queue) != len(ctx.Figures) || len(queue) == 0 {
		t.Fatalf("%d queued for %d figures", len(queue), len(ctx.Figures))
	}
	for i, d := range queue {
		if p := ctx.Figures[i]; d.row != p.SortRow || d.layer != figureLayer || d.placed == nil || d.placed.ID != p.ID {
			t.Errorf("figure %d queued at row %d layer %d as %v, want row %d", i, d.row, d.layer, d.placed, p.SortRow)
		}
	}
}

// Asserted on the fixtures queued: a chair's rect also carries the hour and the
// desk's lights, so contrasting a north desk's against a south one's measures
// more than the chair.
func TestEveryNorthFacingDeskEnqueuesAChairAndNoSouthOneDoes(t *testing.T) {
	chairW := testPack(t).Piece(art.DeskChair).FrameAt(0).W()
	for seed := range uint64(8) {
		s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(240, 160), new(layout.ClassicOfficeDesks), seed)
		if !ok {
			t.Fatal("240x160 lays out no office")
		}
		seated := map[layout.Point]bool{}
		for _, f := range s.Fixtures() {
			if f.Kind == layout.FixtureDeskChair && !f.Backdrop {
				seated[f.TopLeft()] = true
			}
		}
		want := map[layout.Point]bool{}
		for _, d := range s.HomeDesks {
			if d.Facing == art.North {
				seat := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, d.At, art.North, s.Inner)
				want[layout.Point{X: max(seat.X-chairW/2, 0), Y: d.At.Y + 6}] = true
			}
		}
		if len(want) == 0 {
			t.Fatalf("seed %d: no north desk", seed)
		}
		if !maps.Equal(seated, want) {
			t.Errorf("seed %d: chairs at %v, want %v", seed, seated, want)
		}
	}
}

// Ports of S/pixel_painter/tests.rs: the glass goes over whoever is behind it,
// and they show through.
func TestGlassWallHBackCapCompositesOverACharacterBehindIt(t *testing.T) {
	const yTop = 20
	// the northmost row a walker's feet can reach
	capRow := yTop - (layout.ObstaclePadPx + 1)
	buf := pix.NewBuffer(48, 48, carpetTan)
	for x := 4; x < 20; x++ {
		buf.Put(x, capRow, behind)
	}
	paintWhole(buf, layout.WallPiece{Axis: layout.Horizontal, Line: yTop, Start: 0, End: 47})
	if after := buf.At(8, capRow); after == behind || after.R <= max(after.G, after.B) {
		t.Errorf("the glass over a figure is %v", after)
	}
}

func TestGlassWallVCompositesOverACharacterBehindItsNorthCap(t *testing.T) {
	const xLeft, yTop, yBot = 10, 20, 40
	// the outer columns are frame, so a pane's cell
	probeX, probeY := xLeft+1, yTop+1
	buf := pix.NewBuffer(48, 48, carpetTan)
	buf.Put(probeX, probeY, behind)
	paintWhole(buf, layout.WallPiece{Axis: layout.Vertical, Line: xLeft, Start: yTop, End: yBot, North: yTop, South: yBot})
	if after := buf.At(probeX, probeY); after == behind || after.R <= max(after.G, after.B) {
		t.Errorf("the glass over a figure is %v", after)
	}
}

// A figure is its frame in its own colors, its marks over it: an opaque mark
// takes the cell, a fading z lies over what is under it.
func TestEffectsRideOverTheirFigure(t *testing.T) {
	s := office(t, 168, 116)
	ctx := busyOffice(t, s, normal(), atHour(10).Add(1200*time.Millisecond))
	kinds := map[figure.EffectKind]int{}
	for i := range ctx.Figures {
		p := &ctx.Figures[i]
		bare, buf := pix.NewBuffer(s.BufW, s.BufH, blank), pix.NewBuffer(s.BufW, s.BufH, blank)
		f := ctx.Looks.Frame(ctx.Agents.Agents[p.ID], figure.Pose{Piece: p.Piece, Frame: p.Frame, Glow: p.Glow})
		art.Blit(f, p.TopLeft.X, p.TopLeft.Y, bare)
		if !paintFigure(ctx, buf, p) {
			t.Fatalf("figure %d is not drawn", i)
		}
		want := bare.Clone()
		for _, e := range p.Effects {
			kinds[e.Kind]++
			for _, c := range e.Cells() {
				if c.Alpha >= 1 {
					want.Put(c.At.X, c.At.Y, c.C)
				} else {
					want.Put(c.At.X, c.At.Y, pix.Blend(want.At(c.At.X, c.At.Y), c.C, c.Alpha))
				}
			}
		}
		expectEqual(t, fmt.Sprintf("figure %d", i), buf, want)
	}
	if kinds[figure.SubagentCap] == 0 || kinds[figure.SleepZ] == 0 || kinds[figure.RequiresActionMark] == 0 {
		t.Errorf("effects drawn: %v", kinds)
	}
}

// A figure whose agent the frame does not hold is not drawn, nor is it among
// those the frame says it drew.
func TestAFigureWithNoAgentIsNotDrawn(t *testing.T) {
	s := office(t, 168, 116)
	ctx := busyOffice(t, s, normal(), atHour(10))
	gone := ctx.Figures[0].ID
	without := *ctx
	without.Agents = agent.UniformScene(16)
	maps.Copy(without.Agents.Agents, ctx.Agents.Agents)
	delete(without.Agents.Agents, gone)
	if paintFigure(&without, pix.NewBuffer(s.BufW, s.BufH, blank), &ctx.Figures[0]) {
		t.Error("a figure with no agent was drawn")
	}
	for _, p := range Frame(&without, pix.NewBuffer(s.BufW, s.BufH, black)) {
		if p.ID == gone {
			t.Error("a figure with no agent is said to be drawn")
		}
	}
}

// Frame tells which figures it drew in the order it drew them: by their rows,
// and in id order on one.
func TestAFrameTellsItsFiguresInPaintOrder(t *testing.T) {
	s := office(t, 226, 148)
	ctx := busyOffice(t, s, normal(), atHour(10))
	drawn := Frame(ctx, pix.NewBuffer(s.BufW, s.BufH, black))
	want := slices.Clone(ctx.Figures)
	slices.SortStableFunc(want, func(a, b figure.Placement) int { return a.SortRow - b.SortRow })
	if !reflect.DeepEqual(drawn, want) {
		t.Errorf("drawn %v, want %v", ids(drawn), ids(want))
	}
	if rows := map[int]bool{}; len(drawn) > 0 {
		for _, p := range drawn {
			rows[p.SortRow] = true
		}
		if len(rows) < 2 || len(rows) == len(drawn) {
			t.Errorf("%d figures on %d rows: nothing to sort", len(drawn), len(rows))
		}
	}
}

func ids(ps []figure.Placement) []agent.ID {
	out := make([]agent.ID, len(ps))
	for i, p := range ps {
		out[i] = p.ID
	}
	return out
}

// The hour's wash is laid over everything the foreground drew, the figures, their
// marks, the desks' papers and their lit screens with it, and over nothing twice.
func TestTheWashCoversFiguresMarksPropsAndScreens(t *testing.T) {
	s := office(t, 168, 116)
	for _, now := range []time.Time{atHour(23).Add(1200 * time.Millisecond), atHour(18)} {
		night := busyOffice(t, s, normal(), now)
		wash := night.Moment.Tones.ObjectWash
		if wash[0].Strength <= 0 {
			t.Fatal("no wash: a figure out of it would pass")
		}
		// The sign's light falls after the wash, and the empty office has none.
		night.Lights.Neon.Strength = 0
		empty := *night
		empty.Agents, empty.Figures, empty.Desks = nil, nil, nil
		bare := func(c *Context) *pix.Buffer {
			u := *c
			u.Moment.Tones.ObjectWash = [2]sky.Wash{}
			return painted(&u)
		}
		with, unwashed, without := painted(night), bare(night), bare(&empty)
		theirs := 0
		for i, c := range unwashed.Pix() {
			if c == without.Pix()[i] {
				continue
			}
			theirs++
			if got, want := with.Pix()[i], washObject(c, wash); got != want {
				t.Fatalf("%v: pixel (%d,%d) is %v, want %v washed: %v", now, i%s.BufW, i/s.BufW, got, c, want)
			}
		}
		if theirs < 1000 {
			t.Errorf("%v: the agents drew %d pixels", now, theirs)
		}
	}
}

// Port of S/pixel_painter/tests.rs paint_frame_is_pure_and_byte_identical: the
// same context paints the same pixels, and is left as it was.
func TestPaintFrameIsPureAndByteIdentical(t *testing.T) {
	s := office(t, 168, 116)
	ctx := busyOffice(t, s, normal(), atHour(23).Add(120*time.Millisecond))
	agents := ctx.Agents.Clone()
	placed, desks := slices.Clone(ctx.Figures), slices.Clone(ctx.Desks)
	deep := fmt.Sprintf("%+v %+v", ctx.Figures, ctx.Desks)
	lights := fmt.Sprintf("%+v", ctx.Lights)
	one, two := painted(ctx), painted(ctx)
	expectEqual(t, "twice", two, one)
	if !slices.ContainsFunc(one.Pix(), func(c pix.RGB) bool { return c != black }) {
		t.Error("nothing was painted")
	}
	if !ctx.Agents.Equal(agents) || !reflect.DeepEqual(ctx.Figures, placed) || !reflect.DeepEqual(ctx.Desks, desks) ||
		fmt.Sprintf("%+v %+v", ctx.Figures, ctx.Desks) != deep || fmt.Sprintf("%+v", ctx.Lights) != lights {
		t.Error("painting changed what it painted from")
	}
}

// walkerCtx is a context of one walking agent on a plain floor: its placement
// and the floor.
func walkerCtx(t *testing.T, flipped bool) (*Context, *figure.Placement, *pix.Buffer) {
	t.Helper()
	ctx := emptyOffice(t, office(t, 168, 116), normal(), atHour(10), sky.Clear)
	slot := sitter("walker", 0, agent.IdleActivity(), atHour(9))
	ctx.Agents = agent.UniformScene(16)
	ctx.Agents.Agents[slot.ID] = slot
	ctx.Looks = figure.NewCache(ctx.Pack)
	ctx.Looks.Wear(&worldtest.Office().Figures)
	p := &figure.Placement{ID: slot.ID, Piece: art.Walking, Frame: 2, Flip: flipped, TopLeft: layout.Point{X: 20, Y: 20}}
	return ctx, p, pix.NewBuffer(60, 60, carpetTan)
}

func TestAMirroredFigureIsDrawnMirrored(t *testing.T) {
	ctx, p, got := walkerCtx(t, true)
	if !paintFigure(ctx, got, p) {
		t.Fatal("not painted")
	}
	want := pix.NewBuffer(60, 60, carpetTan)
	f := ctx.Looks.Frame(ctx.Agents.Agents[p.ID], figure.Pose{Piece: art.Walking, Frame: 2, Flip: true})
	art.Blit(f, 20, 20, want)
	expectEqual(t, "a mirrored figure", got, want)
	_, plain, flat := walkerCtx(t, false)
	paintFigure(ctx, flat, plain)
	if reflect.DeepEqual(flat.Pix(), got.Pix()) {
		t.Error("mirroring changed nothing")
	}
}

func TestTheDustIsAFaintCellUnderTheFeet(t *testing.T) {
	ctx, p, buf := walkerCtx(t, false)
	ink := ctx.Theme.Effects.WalkingDust
	at := figure.DustAt(officeRoom(), p.TopLeft)
	p.Effects = []figure.Effect{{Kind: figure.WalkingDust, At: at, Phase: 0, Ink: ink, W: 8, West: 1, East: 6}}
	paintFigure(ctx, buf, p)
	// the cell under the east foot is the floor's, a faint ink over it
	x, y := p.TopLeft.X+6, p.TopLeft.Y+12
	if got, want := buf.At(x, y), pix.Blend(carpetTan, ink, 0.45); got != want {
		t.Errorf("dust is %v, want %v", got, want)
	}
	// and beneath: the first sprite pixel on the dust's row of the frame drawn would
	// cover it
	f := ctx.Looks.Frame(ctx.Agents.Agents[p.ID], figure.Pose{Piece: art.Walking, Frame: p.Frame})
	col, row := -1, 8
	for dx := range f.W() {
		if px, _ := f.Get(dx, row); px.Opaque {
			col = dx
			break
		}
	}
	if col < 0 {
		t.Fatalf("row %d of the frame has no opaque pixel", row)
	}
	p.Effects[0].At = layout.Point{X: p.TopLeft.X + col - 6, Y: p.TopLeft.Y - 4}
	covered := pix.NewBuffer(60, 60, carpetTan)
	paintFigure(ctx, covered, p)
	px, _ := f.Get(col, row)
	if got := covered.At(p.TopLeft.X+col, p.TopLeft.Y+row); got != px.C {
		t.Errorf("dust over the figure: %v, the figure is %v", got, px.C)
	}
}

func TestAFigureDrawableHasNoPaintOfItsOwn(t *testing.T) {
	ctx := busyOffice(t, office(t, 168, 116), normal(), atHour(10))
	for i, d := range queueFigures(ctx) {
		if d.placed == nil || d.paint != nil {
			t.Errorf("figure %d: placed %v, paint set %v", i, d.placed, d.paint != nil)
		}
	}
}
