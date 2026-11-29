package scene

import (
	"cmp"
	"image"
	"slices"
	"testing"
	"time"
	"unicode/utf8"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/paint"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
)

// The text of a badge, as the reference sets it over a figure (S/badge.rs,
// S/nameplate.rs, S/display/text.rs): a marker, the agent's label, and where
// another on its floor wears that label too, a separator and four hex digits; on
// the cell row over its anchor's, centered on its column.
const (
	badgeMarkerCells = 1
	badgeSuffixCells = 5
	badgeMaxCells    = 14
	labelGap         = 2
)

// badgeCells are the cells the badges of ctx's figures cover, in pixels.
func badgeCells(t *testing.T, ctx *paint.Context) []image.Rectangle {
	t.Helper()
	if ctx.Agents == nil {
		return nil
	}
	wearers := map[string]int{}
	for _, s := range ctx.Agents.Agents {
		wearers[s.Label.Text]++
	}
	var out []image.Rectangle
	for _, p := range ctx.Figures {
		label := ctx.Agents.Agents[p.ID].Label.Text
		w := badgeMarkerCells + utf8.RuneCountInString(label)
		if wearers[label] > 1 {
			w += badgeSuffixCells
		}
		if w > badgeMaxCells {
			t.Fatalf("%q is cut to fit its badge", label)
		}
		row := max(p.LabelAnchor.Y-labelGap, 0) / 2
		col := p.LabelAnchor.X - w/2
		if col < 0 || col+w > ctx.Scene.BufW {
			t.Fatalf("the badge of %q runs off the canvas at column %d", label, col)
		}
		out = append(out, image.Rect(col, 2*row, col+w, 2*row+2))
	}
	return out
}

// agentReferences are the references with agents in them.
func agentReferences() []reference {
	var out []reference
	for _, r := range references {
		if r.agents > 0 {
			out = append(out, r)
		}
	}
	return out
}

// within says whether every pixel of box in got but those of mask is within tol
// of want's; the first that is not, where one is not.
func within(got, want *pix.Buffer, box image.Rectangle, mask []image.Rectangle, tol int) (image.Point, bool) {
	box = box.Intersect(image.Rect(0, 0, want.W(), want.H()))
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			p := image.Pt(x, y)
			if slices.ContainsFunc(mask, p.In) {
				continue
			}
			g, w := got.At(x, y), want.At(x, y)
			if absDiff(g.R, w.R) > tol || absDiff(g.G, w.G) > tol || absDiff(g.B, w.B) > tol {
				return p, false
			}
		}
	}
	return image.Point{}, true
}

func absDiff(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }

// drawnBox is a box the agents draw something in, and what.
type drawnBox struct {
	what string
	box  image.Rectangle
}

// agentsDrawn is every box ctx's agents draw in: their figures, each cell of
// their marks, their papers and their lit screens.
func agentsDrawn(ctx *paint.Context, pack *art.Pack) []drawnBox {
	var out []drawnBox
	at := func(what string, x, y, w, h int) { out = append(out, drawnBox{what, image.Rect(x, y, x+w, y+h)}) }
	for _, p := range ctx.Figures {
		fr := pack.Piece(p.Piece).FrameAt(p.Frame)
		at("figure", p.TopLeft.X, p.TopLeft.Y, fr.W(), fr.H())
		for _, fx := range p.Effects {
			for _, c := range fx.Cells() {
				at("mark", c.At.X, c.At.Y, 1, 1)
			}
		}
	}
	for i, d := range ctx.Desks {
		for _, pr := range d.Papers {
			fr := pack.Piece(pr.Piece).FrameAt(pr.Frame)
			at("papers", pr.At.X, pr.At.Y, fr.W(), fr.H())
		}
		if d.Screen != nil {
			desk := ctx.Scene.HomeDesks[i].At
			at("screen", desk.X+3, pack.DeskArtTop(art.North, desk.Y), 8, 5)
		}
	}
	return out
}

// The bar the share alone does not set: every figure, every prop on a desk, every
// lit screen and every mark over a head is where the reference draws it, and in
// its colors, wherever no text covers it.
func TestEveryFigurePropAndMarkIsInPlace(t *testing.T) {
	e := testEngine(t)
	for _, r := range agentReferences() {
		t.Run(r.name, func(t *testing.T) {
			f, want := rendered(t, e, r)
			in := r.input(want.W(), want.H())
			ctx, _, _ := e.contextOf(in)
			mask := referenceMask(t, e, in)
			seen := map[string]int{}
			for _, d := range agentsDrawn(ctx, e.pack) {
				if p, ok := within(f.Pixels, want, d.box, mask, 3); !ok {
					t.Errorf("%s: %v is %v, want %v", d.what, p, f.Pixels.At(p.X, p.Y), want.At(p.X, p.Y))
				}
				if !slices.ContainsFunc(mask, d.box.Min.In) {
					seen[d.what]++
				}
			}
			// desks 1, 2, 3 and 5 stand papers; the one at work at a north desk lights
			// its screen
			if want := map[string]int{"figure": r.agents, "papers": 4, "screen": 1}; seen["mark"] == 0 ||
				seen["figure"] != want["figure"] || seen["papers"] != want["papers"] || seen["screen"] != want["screen"] {
				t.Errorf("in sight: %v, want %v and a mark", seen, want)
			}
		})
	}
}

// The painters' half of S/floor/tests.rs a_subagent_wears_a_cap_and_a_lead_does_not:
// the cap is drawn, and the badges stay where they were.
func TestASubagentWearsACapAndALeadDoesNot(t *testing.T) {
	r := referenceNamed(t, "agents-day")
	plain, dispatched := r.input(168, 116), r.input(168, 116)
	cast := dispatched.Agents.Sorted()
	cast[1].ParentID = new(cast[0].ID)
	bare, _ := testEngine(t).Render(plain)
	capped, _ := testEngine(t).Render(dispatched)
	if slices.Equal(bare.Pixels.Pix(), capped.Pixels.Pix()) {
		t.Error("the classic drew no cap")
	}
	anchors := func(ps []figure.Placement) []layout.Point {
		out := make([]layout.Point, 0, len(ps))
		for _, p := range ps {
			out = append(out, p.LabelAnchor)
		}
		return out
	}
	if got, want := anchors(capped.Placements), anchors(bare.Placements); len(want) != 6 || !slices.Equal(got, want) {
		t.Errorf("the cap moved a badge: %v, then %v", want, got)
	}
}

// referenceNamed is the reference of that name.
func referenceNamed(t *testing.T, name string) reference {
	t.Helper()
	i := slices.IndexFunc(references, func(r reference) bool { return r.name == name })
	if i < 0 {
		t.Fatalf("no reference %s", name)
	}
	return references[i]
}

// ambientOffice is S/floor/tests.rs ambient_office: two typists, one who waits and,
// at rest, two asleep, settled an hour before t0.
func ambientOffice(t0 time.Time, resting bool) *agent.Scene {
	settled := t0.Add(-time.Hour)
	n := 3
	if resting {
		n = 5
	}
	s := refimg.SampleScene(settled, sampleDesks, n)
	for i, sl := range s.Sorted() {
		sl.CreatedAt, sl.ArrivedAt, sl.StateStartedAt, sl.LastEventAt = settled, new(settled), settled, settled
		switch i {
		case 0, 1:
			sl.State = editing()
		case 2:
			sl.State = agent.RequiresActionActivity(new("ok?"))
		default:
			sl.State = agent.IdleActivity()
		}
	}
	return s
}

// The classic's half of S/floor/tests.rs both_painters_paint_one_frame_per_beat:
// two instants on one beat paint one frame, and at rest every instant does.
func TestBothPaintersPaintOneFramePerBeat(t *testing.T) {
	for _, c := range []struct {
		hour    int
		weather sky.Weather
	}{{23, sky.Storm}, {12, sky.Clear}} {
		t0 := time.Date(2026, 1, 2, c.hour, 0, 5, 0, time.UTC)
		for _, m := range []struct {
			motion clock.Motion
			later  time.Duration
		}{{clock.Full, clock.FullTick - time.Millisecond}, {clock.Calm, clock.CalmTick - time.Millisecond}, {clock.Still, 3 * clock.CalmTick}} {
			agents := ambientOffice(t0, m.motion == clock.Still)
			frame := func(at time.Time) []pix.RGB {
				in := live(0, at, agents)
				in.weather, in.Timing = c.weather, m.motion.Timing(at)
				f, ok := testEngine(t).Render(in)
				if !ok {
					t.Fatal("too small")
				}
				return f.Pixels.Pix()
			}
			if !slices.Equal(frame(t0), frame(t0.Add(m.later))) {
				t.Errorf("%v %v: the classic moved", m.motion, c.weather.Name())
			}
		}
	}
}

// A frame's placements are the figures it drew, in the order it drew them: their
// badges go on in that order, the last on top.
func TestAFramesPlacementsAreItsFiguresInPaintOrder(t *testing.T) {
	in := referenceNamed(t, "agents-day").input(168, 116)
	in.Agents = refimg.SampleScene(in.Timing.Now, 16, 16)
	f, _ := testEngine(t).Render(in)
	if len(f.Placements) != 16 {
		t.Fatalf("%d placements, want 16", len(f.Placements))
	}
	if slices.IsSortedFunc(f.Placements, func(a, b figure.Placement) int { return cmp.Compare(a.ID, b.ID) }) {
		t.Fatal("drawn in id order: no sort to see")
	}
	if !slices.IsSortedFunc(f.Placements, func(a, b figure.Placement) int { return a.SortRow - b.SortRow }) {
		t.Errorf("not in paint order: %+v", f.Placements)
	}
	// Tied on a row, in id order.
	for i := 1; i < len(f.Placements); i++ {
		if a, b := f.Placements[i-1], f.Placements[i]; a.SortRow == b.SortRow && a.ID > b.ID {
			t.Errorf("%v before %v on row %d", a.ID, b.ID, a.SortRow)
		}
	}
	empty, _ := testEngine(t).Render(references[0].input(168, 116))
	if len(empty.Placements) != 0 {
		t.Errorf("an empty office places %+v", empty.Placements)
	}
}

// Input.Agents is the whole office: a frame shows its own floor's, and lights its
// room for them alone.
func TestAFrameShowsItsOwnFloorOfTheOffice(t *testing.T) {
	ground, upstairs := seated("ground", 2, editing()), seated("upstairs", 3, agent.RequiresActionActivity(nil))
	upstairs.Desk.Floor = 1
	whole := peopled(ground, upstairs, exiting(seated("leaving", 4, editing())))
	for fl, want := range [][]agent.ID{{ground.ID}, {upstairs.ID}, nil} {
		in := live(fl, nightfall, whole)
		f, ok := testEngine(t).Render(in)
		if !ok {
			t.Fatal("too small")
		}
		got := make([]agent.ID, 0, len(f.Placements))
		for _, p := range f.Placements {
			got = append(got, p.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("floor %d draws %v, want %v", fl, got, want)
		}
		alone, _ := testEngine(t).Render(live(fl, nightfall, floorOnly(whole, fl)))
		if !slices.Equal(f.Pixels.Pix(), alone.Pixels.Pix()) {
			t.Errorf("floor %d is not drawn as its own agents alone draw it", fl)
		}
	}
}

// floorOnly is the agents of s on floor fl.
func floorOnly(s *agent.Scene, fl int) *agent.Scene {
	out := agent.UniformScene(16)
	for id, sl := range s.Agents {
		if sl.Desk != nil && sl.Desk.Floor == fl {
			out.Agents[id] = sl
		}
	}
	return out
}

// The engine keeps an agent's frames for as long as it is in the office, on
// whichever floor is drawn, and drops them as it leaves.
func TestTheLooksLastAsLongAsTheOffice(t *testing.T) {
	e := testEngine(t)
	ground, upstairs := seated("ground", 2, agent.IdleActivity()), seated("upstairs", 3, agent.IdleActivity())
	upstairs.Desk.Floor = 1
	whole := peopled(ground, upstairs)
	pose := figure.Pose{Piece: art.Seated}
	e.Render(live(0, nightfall, whole))
	first := e.looks.Frame(ground, pose)
	e.Render(live(1, nightfall, whole))
	if e.looks.Frame(ground, pose) != first {
		t.Error("drawing another floor dropped the looks of this one's")
	}
	delete(whole.Agents, ground.ID)
	e.Render(live(1, nightfall, whole))
	if e.looks.Frame(ground, pose) == first {
		t.Error("an agent who left kept its looks")
	}
}

// A sheet falls in real time where anything moves, and lands at once where
// nothing does.
func TestASheetFallsUnlessNothingMoves(t *testing.T) {
	spender := seated("spender", 0, editing())
	spender.TokensUsed = 1 << 20
	spender.LastUsage = &agent.UsageObservation{Delta: 1 << 20, SeenAt: nightfall.Add(-300 * time.Millisecond)}
	for _, m := range clock.Motions {
		in := live(0, nightfall, peopled(spender))
		in.Timing = m.Timing(nightfall)
		ctx, _, _ := testEngine(t).contextOf(in)
		if falling := ctx.Desks[0].Sheet != nil; falling != (m != clock.Still) {
			t.Errorf("%v: a sheet in the air is %v", m, falling)
		}
	}
}
