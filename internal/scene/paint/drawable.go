package paint

import (
	"cmp"
	"math"
	"slices"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// layer says which of two drawables on one row paints on top; the order is the
// paint order.
type layer int

const (
	// underFigures is a fixture a figure at its row sits on or stands in front of.
	underFigures layer = iota
	// creatureLayer is a pet's, under a figure tied with it on a row: a later
	// slice's.
	creatureLayer
	// figureLayer is an agent's figure.
	figureLayer
	// overFigures is a fixture that hides a figure at its row, and a glass wall's
	// band, which composites over whoever stands behind it.
	overFigures
)

// drawable is one thing the y-sort paints.
type drawable struct {
	// row is where it touches the floor: the larger is closer to the viewer and
	// paints later.
	row   int
	layer layer
	paint func(*Context, *pix.Buffer)
	// placed is the figure it paints, if it paints one.
	placed *figure.Placement
}

// sortDrawables puts ds in paint order. Drawables tied on row and layer keep
// their queue order: the roster's among fixtures.
func sortDrawables(ds []drawable) {
	slices.SortStableFunc(ds, func(a, b drawable) int {
		return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.layer, b.layer))
	})
}

// blitCentred blits f centered on at.
func blitCentred(f *art.Frame, at layout.Point, buf *pix.Buffer) {
	tl := layout.AnchoredTopLeft(layout.PivotCenter, at, f.W(), f.H())
	art.Blit(f, tl.X, tl.Y, buf)
}

// blitCentredFlipped is blitCentred with f upside down.
func blitCentredFlipped(f *art.Frame, at layout.Point, buf *pix.Buffer) {
	w, h := f.W(), f.H()
	tl := layout.AnchoredTopLeft(layout.PivotCenter, at, w, h)
	for i, p := range f.Cells() {
		if p.Opaque {
			buf.Put(tl.X+i%w, tl.Y+h-1-i/w, p.C)
		}
	}
}

// queueRoomWalls is every band of every room wall, its glass the theme's sg.
// Queued after the fixtures, so the glass also covers a chair tied with a band's
// row.
func queueRoomWalls(s *layout.Scene, th *theme.Theme, sg *world.SeeThrough) []drawable {
	var out []drawable
	for _, p := range s.WallPieces {
		g, dark := newGlass(p, th, sg), th.Office.RoomWallTrimDark
		for _, b := range p.SortBands() {
			// A character tied with a band's row still paints behind the glass.
			out = append(out, drawable{row: b.Depth, layer: overFigures, paint: func(_ *Context, buf *pix.Buffer) {
				paintWallBand(buf, p, g, b.Rows, dark)
			}})
		}
	}
	return out
}

// paintWallBand paints the rows of one room wall: its glass over what is already
// drawn behind it, then the jamb posts, in jamb, where a doorway cuts it. The
// glass is laid from the wall's own top, so its rhythm runs on across the bands.
func paintWallBand(buf *pix.Buffer, p layout.WallPiece, g *glass, rows layout.Span, jamb pix.RGB) {
	box := p.Visual()
	for y := rows.Start; y < min(rows.End, buf.H()); y++ {
		for x := box.TL.X; x < min(box.TL.X+box.Size.W, buf.W()); x++ {
			buf.Put(x, y, g.over(buf.At(x, y), x-box.TL.X, y-box.TL.Y))
		}
	}
	for _, post := range p.Jambs() {
		top, bottom := max(post.TL.Y, rows.Start), min(post.TL.Y+post.Size.H, rows.End)
		fill(buf, layout.Bounds{X: post.TL.X, Y: top, W: post.Size.W, H: bottom - top}, jamb)
	}
}

// glass is one room wall's glass. The panes are see-through: a pane cell is what
// lies behind it, stepped up its own ramp, so a figure behind the glass keeps its
// hues and a cell that was one color stays one. Only the frame and a face-on
// pane's glint are colors of their own, drawn from the theme's trim.
type glass struct {
	rim, post pix.RGB
	pane      *light.SteppedColours
	// faceOn is an E-W wall, seen face-on; a N-S one is seen edge-on.
	faceOn bool
	depth  int
	// posts is where each mullion stands along the run, west or north first:
	// spread evenly over its clear run, so none doubles a jamb or a joint's frame.
	posts []int
	// glintAt is how far into a pane, along plus across, its glint runs: the
	// diagonal shine a pane catches in its top corner. Its second stroke runs
	// glintGap beyond its first.
	glintAt, glintGap int
}

// newGlass is p's glass, as the theme's sg makes it: the variant's trim lifted
// by its rim's and its posts' lifts, panes that lift what is behind them its
// pane's ramp stops (edge-on, it is seen through more glass, so a stop denser),
// and posts about its stride apart, so it reads as paneled partitions instead of
// one unbroken sheet.
func newGlass(p layout.WallPiece, th *theme.Theme, sg *world.SeeThrough) *glass {
	trim, size := th.Office.RoomWallTrimLight, p.Visual().Size
	lift := func(by [3]uint8) pix.RGB {
		up := func(v, by uint8) uint8 { return v + min(by, math.MaxUint8-v) }
		return pix.RGB{R: up(trim.R, by[0]), G: up(trim.G, by[1]), B: up(trim.B, by[2])}
	}
	g := &glass{
		rim: lift(sg.RimLift), post: lift(sg.PostLift), faceOn: p.Axis == layout.Horizontal, depth: size.H,
		glintAt: sg.GlintAt, glintGap: sg.GlintGap,
	}
	stops := sg.PaneLift
	if !g.faceOn {
		g.depth, stops = size.W, sg.PaneLift+1
	}
	g.pane = light.NewSteppedColours(stops)
	run, stride := p.ClearRun(), sg.MullionStride
	panes := max((run.Len()+stride/2)/stride, 1)
	for k := 1; k < panes; k++ {
		g.posts = append(g.posts, run.Start+run.Len()*k/panes)
	}
	return g
}

// over is under seen through the cell dx across and dy down the wall's box.
func (g *glass) over(under pix.RGB, dx, dy int) pix.RGB {
	along, across := dx, dy
	if !g.faceOn {
		along, across = dy, dx
	}
	// the pane's own start: the last post at or before it
	start, mullion := 0, false
	for _, p := range g.posts {
		if p <= along {
			start, mullion = p, p == along
		}
	}
	glint := along - start + across - g.glintAt
	switch {
	case mullion || across+1 == g.depth:
		return g.post
	case across == 0 || (g.faceOn && (glint == 0 || glint == g.glintGap)):
		return g.rim
	}
	return g.pane.Of(under)
}
