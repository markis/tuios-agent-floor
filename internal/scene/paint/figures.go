package paint

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/figure"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
)

// What an agent adds to the frame: its figure, what rides on it, and what its
// desk shows of it.

// queueFigures is a drawable of each of ctx's figures, in id order: on its seat's
// row, over the fixtures it sits on or before and under those that hide it.
func queueFigures(ctx *Context) []drawable {
	out := make([]drawable, len(ctx.Figures))
	for i := range ctx.Figures {
		p := &ctx.Figures[i]
		out[i] = drawable{row: p.SortRow, layer: figureLayer, placed: p}
	}
	return out
}

// paintFigure paints the agent p places, in its own colors, and over it what
// rides on it; false, painting nothing, where ctx does not hold that agent.
func paintFigure(ctx *Context, buf *pix.Buffer, p *figure.Placement) bool {
	if ctx.Agents == nil {
		return false
	}
	s := ctx.Agents.Agents[p.ID]
	if s == nil {
		return false
	}
	for i := range p.Effects {
		if p.Effects[i].Kind.Beneath() {
			paintEffect(buf, &p.Effects[i])
		}
	}
	f := ctx.Looks.Frame(s, figure.Pose{Piece: p.Piece, Frame: p.Frame, Flip: p.Flip, Glow: p.Glow})
	art.Blit(f, p.TopLeft.X, p.TopLeft.Y, buf)
	for i := range p.Effects {
		if !p.Effects[i].Kind.Beneath() {
			paintEffect(buf, &p.Effects[i])
		}
	}
	return true
}

// paintEffect paints e's cells: a whole one in its color, any other over what is
// there.
func paintEffect(buf *pix.Buffer, e *figure.Effect) {
	for _, c := range e.Cells() {
		if c.Alpha >= 1 {
			buf.Put(c.At.X, c.At.Y, c.C)
		} else {
			blendPixel(buf, c.At.X, c.At.Y, c.C, c.Alpha)
		}
	}
}

// paintPapers paints the props that stand on a desk, in the theme's paper.
func paintPapers(ctx *Context, buf *pix.Buffer, papers []figure.Prop) {
	if len(papers) == 0 {
		return
	}
	over := art.DeskPropOverrides(ctx.Theme)
	for _, p := range papers {
		f := ctx.Pack.Piece(p.Piece).Recolored(p.Frame, over)
		if p.Mirrored {
			f = f.MirrorH()
		}
		art.Blit(f, p.At.X, p.At.Y, buf)
	}
}

// The rows of a monitor's casing and chin, from its desk art's top: the glass's
// are screenGlassRowStart to screenGlassRowEnd.
const (
	screenCasingRows = 2
	screenChinRow    = 4
	// screenCasingTint is how far a lit casing takes the work's hue: untinted, the
	// theme's cool lit frame reads as a metal plate capping the glow.
	screenCasingTint = 0.35
	// screenUpperLift and scanlineLift are how far the glass's upper row and its
	// scanline are lifted toward white.
	screenUpperLift = 0.4
	scanlineLift    = 0.7
)

// paintScreenGlow lights the monitor of the desk whose art's top-left is top with
// work of the hue tint, its scanline on that column of the glass: the casing a
// column proud of the glass each side, the glass, the chin under it, on the
// room's glass columns.
func paintScreenGlow(buf *pix.Buffer, room *art.Room, top layout.Point, scanline int, tint pix.RGB, th *theme.Theme) {
	glassStart, glassEnd := room.ScreenGlassColStart, room.ScreenGlassColEnd
	frameLit := th.Effects.MonitorFrameLit.Mix(tint, screenCasingTint)
	put := func(dx, dy int, c pix.RGB) { buf.Put(top.X+dx, top.Y+dy, c) }
	for dy := range screenCasingRows {
		for dx := glassStart - 1; dx <= glassEnd+1; dx++ {
			put(dx, dy, frameLit)
		}
	}
	upper := tint.Mix(white, screenUpperLift)
	for dx := glassStart; dx <= glassEnd; dx++ {
		put(dx, screenGlassRowStart, upper)
		put(dx, screenGlassRowEnd, tint)
		put(dx, screenChinRow, frameLit)
	}
	line := tint.Mix(white, scanlineLift)
	for dy := screenGlassRowStart; dy <= screenGlassRowEnd; dy++ {
		put(glassStart+scanline, dy, line)
	}
}
