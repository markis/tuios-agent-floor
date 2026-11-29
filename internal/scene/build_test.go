package scene

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/paint"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// builtTop is the first floor row of a 120x90 pane.
const builtTop = 27

// builtFloor is a small office from layout.Build on a 120x90 pane: four desks
// facing south, a couch facing the windows on its rug with a lamp beside it, a
// bookshelf on the wall, a printer in the lane and a plant.
func builtFloor(t *testing.T) *layout.Scene {
	t.Helper()
	cat := worldtest.Office().Pack.Catalog()
	pt := func(x, y int) layout.Point { return layout.Point{X: x, Y: y} }
	f := &layout.Floor{
		Pack:     worldtest.Office().Pack,
		Viewport: layout.Full(120, 90),
		Regions: []layout.Region{
			{Name: "floor", Bounds: layout.Bounds{X: 0, Y: builtTop, W: 120, H: 90 - builtTop}, Wander: 1},
			{Name: "lane", Bounds: layout.Bounds{X: 0, Y: 78, W: 120, H: 12}},
		},
		Lane:     "lane",
		Finishes: []layout.Finish{{Piece: cat["area_rug"], Bounds: layout.Bounds{X: 19, Y: 36, W: 22, H: 7}}},
		Pieces: []layout.Placed{
			{Piece: cat["lounge_couch"], At: pt(30, builtTop+9), Facing: art.North},
			{Piece: cat["floor_lamp"], At: pt(46, builtTop+9), Facing: art.South},
			{Piece: cat["bookshelf"], At: pt(70, 0), Facing: art.South, OnWall: true},
			{Piece: cat["printer"], At: pt(60, 84), Facing: art.South},
			{Piece: cat["plant"], At: pt(110, builtTop+18), Facing: art.South},
		},
	}
	for i := range 4 {
		f.Desks = append(f.Desks, layout.HomeDesk{At: pt(6+26*i, builtTop+20), Facing: art.South})
	}
	s, err := layout.Build(f)
	if err != nil {
		t.Fatalf("the built floor: %v", err)
	}
	if s.TopMargin != builtTop {
		t.Fatalf("premise: the floor starts at row %d, not %d", s.TopMargin, builtTop)
	}
	return s
}

// A floor from layout.Build is drawn and walked on as Compute's is: two agents
// work at their desks, and of two idle ones, one walks to the printer and rests
// there, all of them painted over the built office.
func TestABuiltFloorPaintsAndWalks(t *testing.T) {
	s := builtFloor(t)
	e := testEngine(t)
	// The engine's layout cache is the seam: the built scene stands in for the
	// floor's at its pane.
	e.layouts = []cachedLayout{{key: layoutKey{pack: e.pack, viewport: layout.Full(s.BufW, s.BufH), floor: 0}, scene: s}}

	slot := func(name string, desk int, state agent.Activity) *agent.Slot {
		return &agent.Slot{
			ID: agent.FromParts("claude-code", fmt.Sprintf("/built/%s.jsonl", name)), Source: "claude-code",
			State: state, StateStartedAt: nightfall, CreatedAt: nightfall, LastEventAt: nightfall,
			Desk: &agent.FloorDesk{Index: desk},
		}
	}
	working := []*agent.Slot{slot("a", 0, editing()), slot("b", 1, editing())}
	idle := []*agent.Slot{slot("c", 2, agent.IdleActivity()), slot("d", 3, agent.IdleActivity())}
	office := peopled(append(slices.Clone(working), idle...)...)

	printer := slices.IndexFunc(s.Waypoints, func(w layout.Waypoint) bool { return w.Piece.Name == "printer" })
	if printer < 0 {
		t.Fatal("premise: the built floor has a printer stop")
	}
	ctx := restingAt(t, e, s, office, printer)
	if len(ctx.Figures) != len(office.Agents) {
		t.Fatalf("%d figures, want all %d agents", len(ctx.Figures), len(office.Agents))
	}
	for _, a := range working {
		d := s.HomeDesks[a.Desk.Index]
		p := figureOf(t, ctx.Figures, a.ID)
		wantFigureAt(t, &p, layout.DeskWalkAnchorFacing(worldtest.Office().Pack, d.At, d.Facing, s.Inner))
	}
	// The visitor stands beside the printer, where the built scene says.
	visitors := 0
	for _, a := range idle {
		stand := s.Stand(&s.Waypoints[printer], s.HomeDesks[a.Desk.Index].At)
		if p := figureOf(t, ctx.Figures, a.ID); p.SortRow == stand.Y && abs(p.LabelAnchor.X-stand.X) <= 1 {
			visitors++
		}
	}
	if visitors != 1 {
		t.Errorf("%d idle figures stand at the printer, want one: %+v", visitors, ctx.Figures)
	}
	wantFiguresPainted(t, e, ctx)
}

// restingAt steps e's floor 0 of office on s a second at a time from nightfall
// until someone rests at waypoint, at most 30 minutes, and returns that frame's
// context.
func restingAt(t *testing.T, e *Engine, s *layout.Scene, office *agent.Scene, waypoint int) *paint.Context {
	t.Helper()
	for at := nightfall; !at.After(nightfall.Add(30 * time.Minute)); at = at.Add(time.Second) {
		ctx, _, ok := e.contextOf(sized(live(0, at, office), s.BufW, s.BufH))
		if !ok {
			t.Fatalf("at %v the built floor's pane draws no office", at)
		}
		if ctx.Scene != s {
			t.Fatalf("at %v the engine draws its own floor, not the built one", at)
		}
		if waypoint < len(ctx.Busy) && ctx.Busy[waypoint] {
			return ctx
		}
	}
	t.Fatal("premise: nobody rested at the waypoint in 30 minutes")
	return nil
}

// wantFigureAt fails t unless p sits or stands at cell: its feet on its row,
// its badge over its column.
func wantFigureAt(t *testing.T, p *figure.Placement, cell layout.Point) {
	t.Helper()
	if p.SortRow != cell.Y || abs(p.LabelAnchor.X-cell.X) > 1 {
		t.Errorf("%s sorts at row %d with its badge at column %d, want at %v", p.ID, p.SortRow, p.LabelAnchor.X, cell)
	}
}

// wantFiguresPainted paints ctx's frame, and fails t unless every figure is
// drawn and shows over the office: its pixels differ from the same frame's with
// no one in it.
func wantFiguresPainted(t *testing.T, e *Engine, ctx *paint.Context) {
	t.Helper()
	s := ctx.Scene
	buf := pix.NewBuffer(s.BufW, s.BufH, pix.RGB{})
	drawn := paint.Frame(ctx, buf)
	if len(drawn) != len(ctx.Figures) {
		t.Errorf("%d figures drawn of %d", len(drawn), len(ctx.Figures))
	}
	empty := *ctx
	empty.Figures = nil
	bare := pix.NewBuffer(s.BufW, s.BufH, pix.RGB{})
	paint.Frame(&empty, bare)
	for _, p := range drawn {
		if !differsWithin(buf, bare, e.FigureBounds(p)) {
			t.Errorf("%s's figure at %v paints nothing over the office", p.ID, p.TopLeft)
		}
	}
}

// figureOf is the figure of id among figures, failing t where there is none.
func figureOf(t *testing.T, figures []figure.Placement, id agent.ID) figure.Placement {
	t.Helper()
	for _, p := range figures {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("%s has no figure", id)
	return figure.Placement{}
}

// differsWithin reports whether a and b differ at some pixel of box.
func differsWithin(a, b *pix.Buffer, box image.Rectangle) bool {
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return true
			}
		}
	}
	return false
}

func abs(n int) int { return max(n, -n) }
