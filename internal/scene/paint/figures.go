package paint

import (
	"math"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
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

// paintPapers paints the props that stand on a desk, in the variant's paper.
func paintPapers(ctx *Context, buf *pix.Buffer, papers []figure.Prop) {
	if len(papers) == 0 {
		return
	}
	over := propOverrides(ctx.Parts.Furniture.Recolour, ctx.Theme)
	for _, p := range papers {
		f := ctx.Pack.Piece(p.Piece).Recolored(p.Frame, over)
		if p.Mirrored {
			f = f.MirrorH()
		}
		art.Blit(f, p.At.X, p.At.Y, buf)
	}
}

// propOverrides are the pack keys the desk props take the variant's colors in,
// the furniture part f's: their cup's body and shadow, and the token tower's and
// its sheet's paper.
func propOverrides(f *world.RecolourFurniture, th *theme.Theme) map[rune]art.Pixel {
	c := &th.Furniture
	return map[rune]art.Pixel{
		f.CupKey:        opaque(c.CoffeeCup),
		f.CupShadeKey:   opaque(c.CoffeeCupShadow),
		f.PaperKey:      opaque(c.Paper),
		f.PaperShadeKey: opaque(c.PaperShade),
	}
}

// The rows of a monitor's casing and chin, from its desk art's top: the glass's
// are screenGlassRowStart to screenGlassRowEnd.
const (
	screenCasingRows = 2
	screenChinRow    = 4
)

// white is the top of every channel, which a lift toward white climbs toward.
var white = pix.RGB{R: math.MaxUint8, G: math.MaxUint8, B: math.MaxUint8}

// paintScreenGlow lights the monitor of the desk whose art's top-left is top with
// work of the hue tint, its scanline on that column of the glass: the casing a
// column proud of the glass each side, the glass, the chin under it, on the
// room's glass columns. The furniture part f says how far a lit casing takes the
// work's hue (untinted, the variant's cool lit frame reads as a metal plate
// capping the glow), and how far the glass's upper row and its scanline are
// lifted toward white.
func paintScreenGlow(
	buf *pix.Buffer, room *art.Room, top layout.Point, scanline int, tint pix.RGB, th *theme.Theme, f *world.RecolourFurniture,
) {
	glassStart, glassEnd := room.ScreenGlassColStart, room.ScreenGlassColEnd
	frameLit := th.Effects.MonitorFrameLit.Mix(tint, f.ScreenCasingTint)
	put := func(dx, dy int, c pix.RGB) { buf.Put(top.X+dx, top.Y+dy, c) }
	for dy := range screenCasingRows {
		for dx := glassStart - 1; dx <= glassEnd+1; dx++ {
			put(dx, dy, frameLit)
		}
	}
	upper := tint.Mix(white, f.ScreenUpperLift)
	for dx := glassStart; dx <= glassEnd; dx++ {
		put(dx, screenGlassRowStart, upper)
		put(dx, screenGlassRowEnd, tint)
		put(dx, screenChinRow, frameLit)
	}
	line := tint.Mix(white, f.ScanlineLift)
	for dy := screenGlassRowStart; dy <= screenGlassRowEnd; dy++ {
		put(glassStart+scanline, dy, line)
	}
}
