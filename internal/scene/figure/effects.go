package figure

import (
	"image"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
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
	// Phase is the ms a z is into its rise, or which foot a dust is under: 0 the
	// art's east, 1 its west; 0 for the others, which are still.
	Phase uint64
	Ink   pix.RGB
	// Line is the color around a cap, and View how the head it sits on is seen.
	Line pix.RGB
	View art.HeadView
	// Flip mirrors a cap's cells about its brow, on a mirrored figure.
	Flip bool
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

	// dustAlpha is how faint a speck of dust is (effects/look.rs:239-256), and
	// dustEastCol and dustWestCol the columns of the feet it rises under, from the
	// frame's left, on the row under it.
	dustAlpha   = 0.45
	dustEastCol = 6
	dustWestCol = 1
)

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
		col := dustEastCol
		if e.Phase != 0 {
			col = dustWestCol
		}
		return e.stamp([]dot{{image.Pt(0, 0), '#'}}, layout.Point{X: e.At.X + col, Y: e.At.Y}, dustAlpha)
	case RequiresActionMark:
		// its first row is a terminal cell's own
		return e.stamp(questionDots, layout.Point{X: e.At.X + 2, Y: max(e.At.Y-5, 0) &^ 1}, 1)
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
	return e.stamp(zDots, layout.Point{X: e.At.X + 5, Y: max(e.At.Y-(rise+3), 0)}, alpha)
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
