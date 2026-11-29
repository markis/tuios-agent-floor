package figure

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

const (
	// riseMS and cycleMS are how long a z rises and how long until the next.
	riseMS, cycleMS = 2000, 2400
	outline         = 'κ'
)

var effectAt = layout.Point{X: 20, Y: 30}

// zPhase is the phase of the z over effectAt; -1 while there is none.
func zPhase(seed, ms uint64) int {
	e, ok := sleepZ(effectAt, seed, clock.BeatAtMS(ms), pix.RGB{})
	if !ok {
		return -1
	}
	return int(e.Phase)
}

// Ports of S/effects.rs.

func TestASleepZRisesThenRestsUnseen(t *testing.T) {
	for ms, want := range map[uint64]int{0: 0, 1: 1, riseMS - 1: riseMS - 1, cycleMS: 0, cycleMS + 5: 5} {
		if got := zPhase(0, ms); got != want {
			t.Errorf("at %d ms: phase %d, want %d", ms, got, want)
		}
	}
	for ms := uint64(riseMS); ms < cycleMS; ms++ {
		if got := zPhase(0, ms); got != -1 {
			t.Errorf("resting at %d ms: phase %d", ms, got)
		}
	}
}

func TestASleepZsSeedStaggersIt(t *testing.T) {
	const seed = 500
	if got := zPhase(seed, 0); got != seed {
		t.Errorf("phase %d, want the seed", got)
	}
	if a, b := zPhase(seed+cycleMS, 0), zPhase(seed, 0); a != b {
		t.Errorf("a whole cycle of seed changes %d to %d", b, a)
	}
	for _, s := range []uint64{1 << 63, math.MaxUint64, 1_700_000_000_123} {
		for _, ms := range []uint64{0, 125, 1_700_000_000_000} {
			want := int(remainderOf(ms, s%cycleMS, cycleMS))
			if want >= riseMS {
				want = -1
			}
			if got := zPhase(s, ms); got != want {
				t.Errorf("seed %d at %d ms: phase %d, want %d", s, ms, got, want)
			}
		}
	}
}

// A sleeper's z is staggered by its id, rises off its breathed top-left and holds
// where it is at rest.
func TestASleepersZIsItsOwn(t *testing.T) {
	s := officeOf(t)
	for _, id := range []agent.ID{0, 125, 1999, 2000, 2399, 2400, 1 << 63, math.MaxUint64} {
		in := inputOf(t, s, rigNow, clock.Full, atDesk(id, 2, agent.IdleActivity()))
		for step := range 20 {
			at := in.at(rigNow.Add(time.Duration(step) * 125 * time.Millisecond))
			p := onlyOne(t, at)
			phase := remainderOf(at.Beat.MS(), uint64(id)%cycleMS, cycleMS)
			want := []Effect{{Kind: SleepZ, At: p.TopLeft, Phase: phase, Ink: worldtest.Variants()[0].Effects.SleepZ, W: 8}}
			if phase >= riseMS {
				want = nil
			}
			if !slices.Equal(p.Effects, want) {
				t.Errorf("%s, %d steps on: %+v, want %+v", id, step, p.Effects, want)
			}
		}
		still := inputOf(t, s, rigNow, clock.Still, atDesk(id, 2, agent.IdleActivity()))
		for step := range 4 {
			p := onlyOne(t, still.at(rigNow.Add(time.Duration(step)*time.Second)))
			phase := uint64(id) % cycleMS
			if (len(p.Effects) == 1) != (phase < riseMS) || (len(p.Effects) == 1 && p.Effects[0].Phase != phase) {
				t.Errorf("%s at rest: %+v, want phase %d", id, p.Effects, phase)
			}
		}
	}
}

// Ports of S/sim/mod.rs.

// A subagent wears a cap in every frame of every pose, its brim on the art's head
// mark. No desk mirrors who sits at it, so no cap is mirrored here.
func TestACapSitsOnTheBaseHeadsBrowInEveryFrame(t *testing.T) {
	pack := bundled(t)
	in := &Input{Pack: pack, Figures: &worldtest.Office().Figures}
	lead := idOf("/brow/lead.jsonl")
	line, _ := pack.Palette().Get(outline)
	child := makeSlot(idOf("/brow/child.jsonl"), agent.IdleActivity())
	for _, p := range people {
		for i := range pack.Piece(p).Frames() {
			head, view, ok := pack.Piece(p).Head(i)
			if !ok {
				t.Fatalf("%s frame %d marks no head", p.Name(), i)
			}
			child.ParentID = nil
			if e, worn := capOn(in, child, p, i, effectAt, false); worn {
				t.Errorf("%s frame %d: a lead wears %+v", p.Name(), i, e)
			}
			child.ParentID = &lead
			e, worn := capOn(in, child, p, i, effectAt, false)
			want := Effect{
				Kind: SubagentCap, At: layout.Point{X: effectAt.X + head.X, Y: effectAt.Y + head.Y},
				Ink: CapInk(lead, officeLooks().CapInks), Line: line.C, View: view,
			}
			if !worn || e != want {
				t.Errorf("%s frame %d: %+v, %v, want %+v", p.Name(), i, e, worn, want)
			}
		}
	}
	if hexOf(line.C) != "16121a" {
		t.Errorf("the line is %s", hexOf(line.C))
	}
	for _, p := range []art.Piece{art.Desk, art.CatSit} {
		if e, worn := capOn(in, child, p, 0, effectAt, false); worn {
			t.Errorf("%s marks no head and wears %+v", p.Name(), e)
		}
	}
}

// A cap rides under a sleeper's z and a waiter's mark, which it would hide where
// they meet over a wide head; it follows the breath with them.
func TestACapRidesUnderTheZAndTheMark(t *testing.T) {
	s := officeOf(t)
	for _, c := range []struct {
		state agent.Activity
		want  []EffectKind
	}{
		{agent.IdleActivity(), []EffectKind{SubagentCap, SleepZ}},
		{agent.RequiresActionActivity(nil), []EffectKind{SubagentCap, RequiresActionMark}},
		{agent.RunningActivity(nil), []EffectKind{SubagentCap}},
	} {
		for _, desk := range []int{facingDesk(t, s, art.North), facingDesk(t, s, art.South)} {
			child := atDesk(1000, desk, c.state)
			child.ParentID = new(agent.ID(77))
			in := inputOf(t, s, rigNow, clock.Full, child)
			for _, ms := range []uint64{0, 2000, 4500} {
				p := onlyOne(t, in.on(clock.BeatAtMS(ms)))
				if c.state.Kind == agent.ActivityIdle && zPhase(1000, ms) < 0 {
					t.Fatalf("no z at %d ms", ms)
				}
				if got := kindsOf(&p); !slices.Equal(got, c.want) {
					t.Errorf("%v at %d ms: %v, want %v", c.state.Kind, ms, got, c.want)
				}
				head, view, _ := in.Pack.Piece(p.Piece).Head(p.Frame)
				if e := p.Effects[0]; e.At != (layout.Point{X: p.TopLeft.X + head.X, Y: p.TopLeft.Y + head.Y}) || e.View != view {
					t.Errorf("%v at %d ms: the cap is at %v, seen from %s", c.state.Kind, ms, e.At, e.View)
				}
				for _, e := range p.Effects[1:] {
					if e.At != p.TopLeft {
						t.Errorf("%v at %d ms: %+v is off %v", c.state.Kind, ms, e, p.TopLeft)
					}
				}
			}
		}
	}
}

// A subagent's cap takes its lead's ink, whoever the subagent is, so a team
// matches; and two leads' teams can differ.
func TestATeamSharesItsCapInkAndTeamsCanDiffer(t *testing.T) {
	s := officeOf(t)
	inkOn := func(child, lead agent.ID) pix.RGB {
		slot := atDesk(child, 0, agent.RunningActivity(nil))
		slot.ParentID = &lead
		p := onlyOne(t, inputOf(t, s, rigNow, clock.Full, slot))
		return p.Effects[0].Ink
	}
	lead, first := idOf("/team/lead.jsonl"), idOf("/team/child-0.jsonl")
	var sibling agent.ID
	for n := 1; n < 64 && (sibling == 0 || CapInk(sibling, officeLooks().CapInks) == CapInk(first, officeLooks().CapInks)); n++ {
		sibling = idOf(fmt.Sprintf("/team/child-%d.jsonl", n))
	}
	if CapInk(sibling, officeLooks().CapInks) == CapInk(first, officeLooks().CapInks) {
		t.Fatal("two children whose own ids pick different inks")
	}
	if inkOn(first, lead) != inkOn(sibling, lead) || inkOn(first, lead) != CapInk(lead, officeLooks().CapInks) {
		t.Error("siblings wear different inks")
	}
	inks := map[pix.RGB]bool{}
	for n := range 32 {
		inks[inkOn(first, idOf(fmt.Sprintf("/other/lead-%d.jsonl", n)))] = true
	}
	if len(inks) < 2 {
		t.Error("every team wears one ink")
	}
}

// Port of S/pixel_painter/effects.rs, on the cells instead of the pixels.
func TestSleepZDimsAsItRisesThenRests(t *testing.T) {
	cellsAt := func(ms int64) []Cell {
		e, ok := sleepZ(effectAt, 0, clock.Full.Beat(time.UnixMilli(ms)), pix.RGB{R: 255})
		if !ok {
			return nil
		}
		e.W = 8
		return e.Cells()
	}
	low, high := cellsAt(200), cellsAt(1600)
	if len(low) == 0 || low[0].At != (layout.Point{X: effectAt.X + 5, Y: effectAt.Y - 3}) || low[0].Alpha <= 0 {
		t.Fatalf("near the head: %+v", low)
	}
	if len(high) == 0 || high[0].At.Y >= effectAt.Y-3 || high[0].Alpha >= low[0].Alpha {
		t.Errorf("risen: %+v, near the head %+v", high, low)
	}
	if resting := cellsAt(2300); len(resting) != 0 {
		t.Errorf("at rest: %+v", resting)
	}
}

// picture is cells as rows of text over the box from tl, each by its color's and
// its opacity's rune.
func picture(t *testing.T, cells []Cell, tl layout.Point, w, h int, inks map[pix.RGB]rune) string {
	t.Helper()
	rows := make([][]rune, h)
	for y := range rows {
		rows[y] = []rune(strings.Repeat(".", w))
	}
	for _, c := range cells {
		x, y := c.At.X-tl.X, c.At.Y-tl.Y
		if x < 0 || x >= w || y < 0 || y >= h {
			t.Errorf("%+v is outside %v %dx%d", c, tl, w, h)
			continue
		}
		if rows[y][x] != '.' {
			t.Errorf("%v is drawn twice", c.At)
		}
		ink, ok := inks[c.C]
		if !ok {
			t.Errorf("%+v is of no ink", c)
		}
		rows[y][x] = ink
	}
	lines := make([]string, h)
	for y := range rows {
		lines[y] = string(rows[y])
	}
	return strings.Join(lines, "\n")
}

// A z is a row up each 500 ms, fading in over 150 ms and out as it rises, and is
// not drawn below six hundredths.
func TestASleepZsLook(t *testing.T) {
	ink := pix.RGB{R: 9, G: 8, B: 7}
	for phase := range uint64(riseMS) {
		e := Effect{Kind: SleepZ, At: effectAt, Phase: phase, Ink: ink, W: 8}
		alpha := 0.9 * min(float64(phase)/150, 1) * (1 - float64(phase)/2000)
		cells := e.Cells()
		if alpha < 0.06 {
			if len(cells) != 0 {
				t.Errorf("at %d ms, of opacity %v: %+v", phase, alpha, cells)
			}
			continue
		}
		for _, c := range cells {
			if math.Abs(float64(c.Alpha)-alpha) > 1e-6 {
				t.Errorf("at %d ms: opacity %v, want %v", phase, c.Alpha, alpha)
			}
		}
		tl := layout.Point{X: 25, Y: 27 - int(phase)/500}
		if got := picture(t, cells, tl, 2, 3, map[pix.RGB]rune{ink: '#'}); got != "##\n.#\n##" {
			t.Errorf("at %d ms:\n%s", phase, got)
		}
	}
	// the first and the last that show
	for phase, want := range map[uint64]int{0: 0, 10: 0, 11: 5, 1866: 5, 1867: 0} {
		if got := len((&Effect{Kind: SleepZ, At: effectAt, Phase: phase, W: 8}).Cells()); got != want {
			t.Errorf("at %d ms: %d cells, want %d", phase, got, want)
		}
	}
}

// The mark stands on a cell's own two rows, so its first is even.
func TestTheRequiresActionMarksLook(t *testing.T) {
	ink := pix.RGB{R: 1, G: 2, B: 3}
	for y, top := range map[int]int{0: 0, 4: 0, 5: 0, 6: 0, 7: 2, 8: 2, 29: 24, 30: 24, 31: 26, 32: 26} {
		e := Effect{Kind: RequiresActionMark, At: layout.Point{X: 20, Y: y}, Ink: ink, W: 8}
		if got := picture(t, e.Cells(), layout.Point{X: 22, Y: top}, 3, 4, map[pix.RGB]rune{ink: '#'}); got != "###\n..#\n.#.\n.#." {
			t.Errorf("at row %d:\n%s", y, got)
		}
		for _, c := range e.Cells() {
			if c.Alpha != 1 {
				t.Errorf("it is %v opaque", c.Alpha)
			}
		}
	}
}

// At the top of the canvas a z and a mark stay on it, whole.
func TestAZStaysOnTheCanvas(t *testing.T) {
	for y := range 10 {
		for _, phase := range []uint64{200, 700, 1200, 1700} {
			e := Effect{Kind: SleepZ, At: layout.Point{X: 3, Y: y}, Phase: phase, W: 8}
			tl := layout.Point{X: 8, Y: max(y-3-int(phase)/500, 0)}
			if got := picture(t, e.Cells(), tl, 2, 3, map[pix.RGB]rune{{}: '#'}); got != "##\n.#\n##" {
				t.Errorf("off row %d at %d ms:\n%s", y, phase, got)
			}
		}
	}
}

// The cap as it is seen from each side: # its ink, % a step of shade, o its line,
// which runs over it and beside it but never under its brow, the last row here.
func TestACapsLook(t *testing.T) {
	ink, line := CapInk(1, officeLooks().CapInks), pix.RGB{R: 0x16, G: 0x12, B: 0x1a}
	inks := map[pix.RGB]rune{ink: '#', ink.Ramp(-1): '%', line: 'o'}
	if len(inks) != 3 {
		t.Fatal("the inks must differ")
	}
	for view, want := range map[art.HeadView]string{
		art.HeadFront: "..oooooo...\n.o######o..\n.o%%%%%%o..",
		art.HeadBack:  "..oooooo...\n.o######o..\n..oo##oo...",
		art.HeadSide:  "...ooooo...\n..o#####oo.\n..o#####%%o",
		art.HeadCrown: "...oooo....\n..o####o...\n.o##%%##o..",
	} {
		e := Effect{Kind: SubagentCap, At: effectAt, Ink: ink, Line: line, View: view}
		cells := e.Cells()
		if got := picture(t, cells, layout.Point{X: effectAt.X - 5, Y: effectAt.Y - 2}, 11, 3, inks); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", view, got, want)
		}
		for _, c := range cells {
			if c.Alpha != 1 {
				t.Errorf("%s: %+v", view, c)
			}
		}
		// what would lie off the canvas is not drawn
		for _, at := range []layout.Point{{}, {X: 1, Y: 1}, {X: 3}, {Y: 5}} {
			moved := e
			moved.At = at
			var kept []Cell
			for _, c := range cells {
				c.At = layout.Point{X: c.At.X - effectAt.X + at.X, Y: c.At.Y - effectAt.Y + at.Y}
				if c.At.X >= 0 && c.At.Y >= 0 {
					kept = append(kept, c)
				}
			}
			if got := moved.Cells(); !slices.Equal(got, kept) {
				t.Errorf("%s at %v: %+v, want %+v", view, at, got, kept)
			}
		}
	}
}

// Every cap a sitter wears stands on its head: its brow's row is one the art
// draws, and its ring keeps to the rows over that.
func TestEverySittersCapIsSeenFromItsHeadsSide(t *testing.T) {
	s := officeOf(t)
	for _, c := range []struct {
		id          agent.ID
		state       agent.Activity
		front, back art.HeadView
	}{
		{1000, agent.IdleActivity(), art.HeadCrown, art.HeadBack},
		{1001, agent.IdleActivity(), art.HeadCrown, art.HeadBack},
		{1000, agent.RunningActivity(nil), art.HeadFront, art.HeadBack},
		{1000, agent.RequiresActionActivity(nil), art.HeadFront, art.HeadBack},
	} {
		for i, desk := range s.HomeDesks {
			child := atDesk(c.id, i, c.state)
			child.ParentID = new(agent.ID(3))
			p := onlyOne(t, inputOf(t, s, rigNow, clock.Still, child))
			want := c.front
			if desk.Facing == art.North {
				want = c.back
			}
			if e := p.Effects[0]; e.View != want {
				t.Errorf("%s at desk %d: a cap seen from %s, want %s", p.Piece.Name(), i, e.View, want)
			}
		}
	}
}

// opaqueFrame is a w by h frame, opaque from row top down.
func opaqueFrame(w, h, top int) *art.Frame {
	px := make([]art.Pixel, w*h)
	for i := top * w; i < len(px); i++ {
		px[i] = art.Pixel{C: pix.RGB{R: 9}, Opaque: true}
	}
	return art.NewFrame(w, h, px)
}

func TestTheDustRisesUnderATallFiguresFeet(t *testing.T) {
	at := layout.Point{X: 20, Y: 40}
	// legs from the second column to the second from the last, over the shoes
	px := make([]art.Pixel, 10*21)
	for i := range px {
		if x := i % 10; x >= 1 && x <= 8 {
			px[i] = art.Pixel{C: pix.RGB{R: 9}, Opaque: true}
		}
	}
	f := art.NewFrame(10, 21, px)
	for phase, want := range []int{8, 1} {
		e := Effect{Kind: WalkingDust, At: at, Phase: uint64(phase)}
		e.sized(f)
		if cells := e.Cells(); len(cells) != 1 || cells[0].At != (layout.Point{X: at.X + want, Y: at.Y}) {
			t.Errorf("foot %d: %+v, want column %d", phase, cells, want)
		}
		e.Flip = true
		if cells := e.Cells(); len(cells) != 1 || cells[0].At.X != at.X+want {
			t.Errorf("mirrored foot %d: %+v", phase, cells)
		}
	}
}

// paddedFrame is rows drawn at the bottom of a frame 24 rows high.
func paddedFrame(t *testing.T, rows ...string) *art.Frame {
	t.Helper()
	w := len(rows[0])
	px := make([]art.Pixel, w*24)
	for y, row := range rows {
		for x, c := range row {
			if c == '#' {
				px[(24-len(rows)+y)*w+x] = art.Pixel{C: pix.RGB{R: 9}, Opaque: true}
			}
		}
	}
	return art.NewFrame(w, 24, px)
}

func TestTheDustRisesUnderAPaddedFiguresFeet(t *testing.T) {
	at := layout.Point{X: 20, Y: 40}
	symmetric := paddedFrame(t,
		".....##########.....",
		"......########......",
		"....############....",
		"....#####..#####....",
	)
	// legs over 3 to 8, a shoe out at 2 and 9 below them
	lopsided := paddedFrame(t,
		"..........",
		"...######.",
		"..#.....#.",
	)
	// a hem over 4 to 15, wider than the shoes under it at 6 to 8 and 11 to 14
	skirted := paddedFrame(t,
		"..################..",
		"....############....",
		"......###..####.....",
	)
	for _, c := range []struct {
		name       string
		f          *art.Frame
		flip       bool
		west, east int
	}{
		{"padded", symmetric, false, 4, 15},
		{"padded mirrored", symmetric, true, 4, 15},
		{"lopsided", lopsided, false, 3, 8},
		{"lopsided mirrored", lopsided, true, 1, 6},
		{"skirted", skirted, false, 6, 14},
		{"skirted mirrored", skirted, true, 5, 13},
	} {
		for phase, want := range []int{c.east, c.west} {
			e := Effect{Kind: WalkingDust, At: at, Phase: uint64(phase), Flip: c.flip}
			e.sized(c.f)
			if cells := e.Cells(); len(cells) != 1 || cells[0].At != (layout.Point{X: at.X + want, Y: at.Y}) {
				t.Errorf("%s foot %d: %+v, want column %d", c.name, phase, cells, want)
			}
		}
	}
}

func TestTheQuestionMarkCentresOverAWideFigure(t *testing.T) {
	at := layout.Point{X: 20, Y: 40}
	mark := func(w int) layout.Point {
		e := Effect{Kind: RequiresActionMark, At: at}
		e.sized(opaqueFrame(w, 12, 0))
		return e.Cells()[0].At
	}
	if narrow, wide := mark(8), mark(10); wide.X != narrow.X+1 || wide.Y != narrow.Y {
		t.Errorf("over 8 wide at %v, over 10 wide at %v", narrow, wide)
	}
}

func TestTheSleepingZRisesFromAPaddedFigure(t *testing.T) {
	at := layout.Point{X: 20, Y: 40}
	z := func(top int) layout.Point {
		e := Effect{Kind: SleepZ, At: at, Phase: 200}
		e.sized(opaqueFrame(8, 12, top))
		return e.Cells()[0].At
	}
	if bare, padded := z(0), z(4); padded.Y != bare.Y+4 || padded.X != bare.X {
		t.Errorf("bare frame's z at %v, a frame padded by four rows at %v", bare, padded)
	}
}

// cellsOf is the cells of e over a figure drawn in f.
func cellsOf(e *Effect, f *art.Frame) []Cell { return e.sized(f).Cells() }

// checkTodaysDust is that a walker's dust rises at columns 6 and 1 of f; a dust
// rides on walkers alone.
func checkTodaysDust(t *testing.T, where string, piece art.Piece, f *art.Frame, at layout.Point) {
	t.Helper()
	if piece != art.Walking && piece != art.WalkingBack && piece != art.WalkingCoffee {
		return
	}
	for foot, col := range []int{6, 1} {
		cells := cellsOf(&Effect{Kind: WalkingDust, At: at, Phase: uint64(foot)}, f)
		if len(cells) != 1 || cells[0].At != (layout.Point{X: at.X + col, Y: at.Y}) {
			t.Errorf("%s: dust %+v", where, cells)
		}
	}
}

// Every pose frame of the office and the study room is 8 wide and has at most
// keptPad blank rows on top, so the dust, the question mark and the z land where
// the constants of 6, 1, +2, -5, +5 and -3 put them.
func TestTodaysEffectsDoNotMove(t *testing.T) {
	study, err := world.Load("study-room")
	if err != nil {
		t.Fatal(err)
	}
	poses := []art.Piece{
		art.Seated, art.Typing, art.Standing, art.Walking, art.WalkingBack, art.SeatedSleeping,
		art.SeatedSleepingAlt, art.HoldingCoffee, art.BackCouch, art.WalkingCoffee, art.SideSeated, art.SeatedBack, art.TypingBack,
	}
	at := layout.Point{X: 30, Y: 41}
	for name, pack := range map[string]*art.Pack{"office": worldtest.Office().Pack, "study-room": study.Pack} {
		for _, piece := range poses {
			for i, f := range pack.Piece(piece).Frames() {
				where := fmt.Sprintf("%s %v frame %d", name, piece, i)
				checkTodaysDust(t, where, piece, f, at)
				mark := cellsOf(&Effect{Kind: RequiresActionMark, At: at}, f)
				wantMark := layout.Point{X: at.X + 2, Y: max(at.Y-5, 0) &^ 1}
				if len(mark) == 0 || mark[0].At != wantMark {
					t.Errorf("%s: mark %+v, want from %v", where, mark, wantMark)
				}
				for _, phase := range []uint64{200, 900, 1600} {
					cells := cellsOf(&Effect{Kind: SleepZ, At: at, Phase: phase}, f)
					want := layout.Point{X: at.X + 5, Y: at.Y - (int(float32(phase)/zRiseMS*zRiseRows) + 3)}
					if len(cells) == 0 || cells[0].At != want {
						t.Errorf("%s: z at %d ms %+v, want %v", where, phase, cells, want)
					}
				}
			}
		}
	}
}
