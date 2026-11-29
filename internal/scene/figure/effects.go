package figure

import (
	"image"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
)

// EffectKind is what an Effect is.
type EffectKind int

const (
	// SubagentCap is the cap of a subagent's team.
	SubagentCap EffectKind = iota
	// SleepZ is a z rising off a sleeper's head.
	SleepZ
	// RequiresActionMark is the question mark over who waits for the human.
	RequiresActionMark
	// WalkingDust is the speck a walker's planted foot kicks up.
	WalkingDust
)

// Beneath is whether the effect is drawn under its figure, not over it: the dust
// alone (effects.rs:45-47).
func (k EffectKind) Beneath() bool { return k == WalkingDust }

// Effect is one thing that rides on a figure this frame.
type Effect struct {
	Kind EffectKind
	// At is the point its cells are drawn from: a cap's brow, a dust's DustAt, or
	// else the top-left of its figure.
	At layout.Point
	// Phase is the ms a z is into its rise, or which foot a dust is under, as
	// its figure is drawn: 0 the east, 1 the west (PlantedFoot); 0 for the
	// others, which are still.
	Phase uint64
	Ink   pix.RGB
	// Line is the color around a cap, and View how the head it sits on is seen.
	Line pix.RGB
	View art.HeadView
	// Flip is whether its figure is drawn mirrored: a cap's cells then mirror
	// about its brow, and a dust's West and East across the frame's width W.
	Flip bool
	// W is the width of the frame its figure is drawn in, and Top the row of it
	// its figure starts at (see figureTop): a z and a question mark are placed
	// by them, and a mirrored dust's feet are mirrored across W.
	W, Top int
	// West and East are the columns of its frame a dust rises under: the
	// legs' outer columns, each kept over the shoe on the ground on its side
	// (see setFeet).
	West, East int
}

// Cell is a pixel an effect draws: C over Alpha of what is there, 1 for all.
type Cell struct {
	At    layout.Point
	C     pix.RGB
	Alpha float32
}

const (
	// zRiseMS is how long a z rises, fading, and zRestMS how long until the next.
	zRiseMS = 2000
	zRestMS = 400
	// zRiseRows is how many rows a z is up by its end.
	zRiseRows = 4
	// zFadeInMS is how long a fresh z takes to show at zPeak, its most, lest it pop
	// up. One fainter than zFaintest is not drawn.
	zFadeInMS = 150
	zPeak     = 0.9
	zFaintest = 0.06

	// outlineKey is the palette key of the line around a character's own parts.
	outlineKey = 'κ'
	// capShadeLevel is the step of its ink a cap is shaded in: the darkest ink's
	// still reads against the line.
	capShadeLevel = -1

	// dustAlpha is how faint a speck of dust is (effects/look.rs:239-256).
	dustAlpha = 0.45
	// dustWestCol is the column of the west foot a dust rises under, from the
	// frame's left, and dustEastInset how far in from the frame's east edge the
	// east foot's is (6 at 8 wide), for a frame with no opaque pixel on its last
	// two rows; any other frame's feet are its own (setFeet).
	dustEastInset = 2
	dustWestCol   = 1
	// zEastInset is how far in from the frame's east edge a z's left column is
	// (5 at 8 wide).
	zEastInset = 3
	// markRise is how many rows over the figure's top the question mark's
	// first row is.
	markRise = 5
	// keptPad is how many blank rows over a figure an effect still counts as
	// part of its frame, as they always have over the office's sleeping frames,
	// which keep one or two over the head; a frame padded by more is padded
	// around the figure, and its effects follow the figure.
	keptPad = 2
)

// figureTop is the row of f the effects over its figure count from: the topmost
// row with an opaque pixel, or the first row where no more than keptPad blank
// rows are over it (and for a frame with no opaque pixel).
func figureTop(f *art.Frame) int {
	for y := range f.H() {
		for x := range f.W() {
			if p, _ := f.Get(x, y); p.Opaque {
				if y <= keptPad {
					return 0
				}
				return y
			}
		}
	}
	return 0
}

// setFeet sets e's West and East to the columns of f a dust rises under: the
// leftmost and rightmost opaque columns of the row over its bottom row, the
// legs over the shoes, which a lifted foot leaves be (1 and W-2 in the office's
// 8-wide walking frames). Each is then kept over the shoe in its half of the
// bottom row: moved in to the shoe's outer column where a skirt's or a dress's
// hem on the legs' row is wider than the shoes, never out past the legs. A side
// whose half of the bottom row is bare, its foot lifted, keeps the legs'
// column. With no opaque pixel on the legs' row it is the bottom row's
// extremes, and with none there either, dustWestCol and W-dustEastInset.
func (e *Effect) setFeet(f *art.Frame) {
	w, bottom := f.W(), f.H()-1
	legs, ground := opaqueExtent(f, bottom-1, 0, w), opaqueExtent(f, bottom, 0, w)
	switch {
	case legs.found:
		e.West, e.East = legs.west, legs.east
	case ground.found:
		e.West, e.East = ground.west, ground.east
	default:
		e.West, e.East = dustWestCol, w-dustEastInset
		return
	}
	half := w / 2
	if shoe := opaqueExtent(f, bottom, 0, half); shoe.found {
		e.West = max(e.West, shoe.west)
	}
	if shoe := opaqueExtent(f, bottom, w-half, w); shoe.found {
		e.East = min(e.East, shoe.east)
	}
}

// extent is the leftmost and rightmost opaque columns of some of a row;
// found is whether any is opaque.
type extent struct {
	west, east int
	found      bool
}

// opaqueExtent is the extent of row y of f over its columns from up to, not
// including, to; none for a row outside f.
func opaqueExtent(f *art.Frame, y, from, to int) extent {
	out := extent{}
	if y < 0 || y >= f.H() {
		return out
	}
	for x := from; x < to; x++ {
		if p, _ := f.Get(x, y); p.Opaque {
			if !out.found {
				out.west, out.found = x, true
			}
			out.east = x
		}
	}
	return out
}

// sized is e placed by f, the frame its figure is drawn in.
func (e *Effect) sized(f *art.Frame) *Effect {
	e.W, e.Top = f.W(), figureTop(f)
	if e.Kind == WalkingDust {
		e.setFeet(f)
	}
	return e
}

// DustAt is where the dust of a walker drawn from topLeft in room is drawn
// from: the row under its frame, the walking sprite's height below its top, at
// the frame's west column.
func DustAt(room *art.Room, topLeft layout.Point) layout.Point {
	return layout.Point{X: topLeft.X, Y: topLeft.Y + room.WalkingYOff}
}

// What a glyph draws in: nothing, its ink's shade, the line around it, or for any
// other its ink.
const (
	gap   = '.'
	shade = '%'
	line  = 'o'
)

// glyph is rows of dots, all as wide as the first.
type glyph []string

// dot is a cell of a glyph, off some point of it, and what it is drawn in.
type dot struct {
	off image.Point
	in  byte
}

// dots are g's, all but its gaps, off its cell at from.
func (g glyph) dots(from image.Point) []dot {
	var out []dot
	for y, row := range g {
		for x := range len(row) {
			if row[x] != gap {
				out = append(out, dot{image.Pt(x, y).Sub(from), row[x]})
			}
		}
	}
	return out
}

var (
	zDots = glyph{
		"##",
		".#",
		"##",
	}.dots(image.Point{})
	questionDots = glyph{
		"###",
		"..#",
		".#.",
		".#.",
	}.dots(image.Point{})
)

// caps is what each side of a head shows of the cap on it, off the brow: the middle
// of these glyphs' last row.
var caps = map[art.HeadView][]dot{
	art.HeadFront: ringed(glyph{
		"..######..",
		"..%%%%%%..",
	}),
	// the strap's nub under the crown
	art.HeadBack: ringed(glyph{
		"..######..",
		"....##....",
	}),
	// facing east, the peak jutting past the brow
	art.HeadSide: ringed(glyph{
		"...#####..",
		"...#####%%",
	}),
	// the peak a shade on the crown
	art.HeadCrown: ringed(glyph{
		"...####...",
		"..##%%##..",
	}),
}

// ringed is a cap and a line along its sides: on its own rows and the one over
// them, never under the brow, so that a cap keeps to its frame and reads against
// any carpet.
func ringed(g glyph) []dot {
	brow := image.Pt(len(g[0])/2, len(g)-1)
	out := g.dots(brow)
	filled := map[image.Point]bool{}
	for _, d := range out {
		filled[d.off] = true
	}
	for y := -1; y < len(g); y++ {
		for x := -1; x <= len(g[0]); x++ {
			off := image.Pt(x, y).Sub(brow)
			beside := filled[off.Add(image.Pt(1, 0))] || filled[off.Sub(image.Pt(1, 0))] ||
				filled[off.Add(image.Pt(0, 1))] || filled[off.Sub(image.Pt(0, 1))]
			if beside && !filled[off] {
				out = append(out, dot{off, line})
			}
		}
	}
	return out
}

// capOn is the cap of s in that frame of p, drawn at topLeft: its team's ink of
// in's figures, its brim on the brow of the art s is drawn in (Input.art). On a
// mirrored frame the brow is as far from the east edge as the art's is from the
// west, and the cap mirrors with it (sim/mod.rs:867-890). False for one who is no
// subagent, or whose art marks no head.
func capOn(in *Input, s *agent.Slot, p art.Piece, frame int, topLeft layout.Point, flip bool) (Effect, bool) {
	if s.ParentID == nil {
		return Effect{}, false
	}
	a := in.art(s, p)
	head, view, ok := a.Head(frame)
	if !ok {
		return Effect{}, false
	}
	outline, _ := in.Pack.Palette().Get(outlineKey)
	brow := head.X
	if flip {
		brow = a.FrameAt(frame).W() - 1 - head.X
	}
	return Effect{
		Kind: SubagentCap,
		At:   layout.Point{X: topLeft.X + brow, Y: topLeft.Y + head.Y},
		Ink:  CapInk(*s.ParentID, in.Figures.CapInks()),
		Line: outline.C,
		View: view,
		Flip: flip,
	}, true
}

// sleepZ is the z of the sleeper drawn at topLeft; false while there is none. The
// seed staggers sleepers, whose z's would rise in step.
func sleepZ(topLeft layout.Point, seed uint64, beat clock.Beat, c pix.RGB) (Effect, bool) {
	const cycle = zRiseMS + zRestMS
	phase := (beat.MS() + seed%cycle) % cycle
	if phase >= zRiseMS {
		return Effect{}, false
	}
	return Effect{Kind: SleepZ, At: topLeft, Phase: phase, Ink: c}, true
}

// Cells are the pixels e draws, each once. None lies west of the canvas or above
// it; one may lie past its other edges.
func (e *Effect) Cells() []Cell {
	switch e.Kind {
	case SubagentCap:
		return e.stamp(caps[e.View], e.At, 1)
	case SleepZ:
		return e.zCells()
	case WalkingDust:
		// a mirrored figure's feet are the mirror images of the art's
		west, east := e.West, e.East
		if e.Flip {
			west, east = e.W-1-e.East, e.W-1-e.West
		}
		col := east
		if e.Phase != 0 {
			col = west
		}
		return e.stamp([]dot{{image.Pt(0, 0), '#'}}, layout.Point{X: e.At.X + col, Y: e.At.Y}, dustAlpha)
	case RequiresActionMark:
		// its first row is a terminal cell's own
		return e.stamp(questionDots, layout.Point{X: e.At.X + (e.W-3)/2, Y: max(e.At.Y+e.Top-markRise, 0) &^ 1}, 1)
	}
	panic("figure: unknown effect")
}

// zCells fades as it rises, which is what keeps a z from reading as a mark parked
// over its sleeper.
func (e *Effect) zCells() []Cell {
	t := float32(e.Phase) / zRiseMS
	fadeIn := min(float32(e.Phase)/zFadeInMS, 1)
	alpha := zPeak * fadeIn * (1 - t)
	if alpha < zFaintest {
		return nil
	}
	rise := int(t * zRiseRows)
	return e.stamp(zDots, layout.Point{X: e.At.X + e.W - zEastInset, Y: max(e.At.Y+e.Top-(rise+3), 0)}, alpha)
}

// stamp is dots off at, but for any west of the canvas or above it.
func (e *Effect) stamp(dots []dot, at layout.Point, alpha float32) []Cell {
	out := make([]Cell, 0, len(dots))
	for _, d := range dots {
		dx := d.off.X
		if e.Flip {
			dx = -dx
		}
		p := layout.Point{X: at.X + dx, Y: at.Y + d.off.Y}
		if p.X < 0 || p.Y < 0 {
			continue
		}
		c := e.Ink
		switch d.in {
		case shade:
			c = e.Ink.Ramp(capShadeLevel)
		case line:
			c = e.Line
		}
		out = append(out, Cell{At: p, C: c, Alpha: alpha})
	}
	return out
}
