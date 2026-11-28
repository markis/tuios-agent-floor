package paint

import (
	"math"
	"time"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/outside"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
)

// What lies flat under the sorted scene: the ground, the north wall and its
// windows, the hour's wash, the lights and shadows, and the backdrop fixtures no
// pack art draws.

// The blend anchors: a lit tube is its hue pushed toward white, an unlit one
// toward black.
var (
	white = pix.RGB{R: 255, G: 255, B: 255}
	black = pix.RGB{}
)

// wall is the north wall as its windows cut it: the columns they tile, the band
// bandH tall, and the windows it shows, in the room whose wall it is.
type wall struct {
	room  *art.Room
	span  layout.Span
	bandH int
	bays  []layout.WindowBay
}

func wallOf(s *layout.Scene) wall {
	return wall{room: s.Room(), span: s.WallSpan(), bandH: s.WallBandH(), bays: s.WindowBays()}
}

// carpet is the carpet's three tones one frame lays.
type carpet struct{ lit, base, dark pix.RGB }

// carpetOf is the theme's carpet, cast by the weather's ground tint.
func carpetOf(tones *sky.Tones, th *theme.Theme) carpet {
	s, tint := &th.Surface, tones.GroundTint
	return carpet{
		lit:  s.CarpetLight.Mix(tint, sky.GroundTintShare),
		base: s.CarpetBase.Mix(tint, sky.GroundTintShare),
		dark: s.CarpetDark.Mix(tint, sky.GroundTintShare),
	}
}

// specklePeriod is the carpet speckle's cycle: the hash modulo it picks the
// tone, two of its values each speckle tone and the rest the base.
const specklePeriod = 17

// at is the tone of the carpet's pixel (x, y): its speckle hash is two linear
// mixes of x and y, xored.
func (c carpet) at(x, y int) pix.RGB {
	ux, uy := uint32(x), uint32(y) //nolint:gosec // a hash, which wraps
	hash := (ux*73 + uy*151) ^ (ux * 11) ^ (uy * 37)
	switch hash % specklePeriod {
	case 0, 1:
		return c.lit
	case 2, 3:
		return c.dark
	}
	return c.base
}

// paintGroundAndWalls paints the ground and the wall's band, the posts between
// its windows included, over the whole of buf.
func paintGroundAndWalls(buf *pix.Buffer, w wall, tones *sky.Tones, th *theme.Theme) {
	bandH := min(w.bandH, buf.H())
	fill(buf, layout.Bounds{W: buf.W(), H: bandH}, th.Surface.Wall)
	carpet := carpetOf(tones, th)
	for y := bandH; y < buf.H(); y++ {
		for x := range buf.W() {
			buf.Put(x, y, carpet.at(x, y))
		}
	}
	rows := layout.WindowRows(w.room, w.bandH)
	for _, post := range layout.WindowPosts(w.room, w.span) {
		fill(buf, layout.Bounds{X: post.Start, Y: rows.Start, W: post.Len(), H: rows.Len()}, th.Surface.WindowFrame)
	}
	fill(buf, layout.Bounds{Y: layout.WallTrimRow(w.room, w.bandH), W: buf.W(), H: w.room.TrimH}, th.Surface.WallTrim)
}

// paintWindows paints the wall's windows: their frames, and on the glass what
// views show, a view to each window in order. With none, the glass is flat in the
// sky's zenith color.
func paintWindows(buf *pix.Buffer, w wall, views []outside.View, tones *sky.Tones, th *theme.Theme) {
	rows := layout.WindowRows(w.room, w.bandH)
	for i, bay := range w.bays {
		size := layout.Size{W: bay.W, H: rows.Len()}
		for dy := range size.H {
			for dx := range size.W {
				x, y := bay.X+dx, rows.Start+dy
				if layout.WindowFrame(w.room, dx, dy, size) {
					buf.Put(x, y, th.Surface.WindowFrame)
					continue
				}
				buf.Put(x, y, glassOf(views, i, dx, dy, tones))
			}
		}
	}
}

// glassOf is the color of window i's glass at (dx, dy).
func glassOf(views []outside.View, i, dx, dy int, tones *sky.Tones) pix.RGB {
	if i < len(views) {
		if c, ok := views[i].At(dx, dy); ok {
			return c
		}
	}
	return tones.GlassZenith
}

// paintGroundWash lays each of wash over the ground band of rows top to
// bottom-1, in order.
func paintGroundWash(buf *pix.Buffer, top, bottom int, wash [2]sky.Wash) {
	for _, w := range wash {
		blendGroundBand(buf, top, bottom, w)
	}
}

func blendGroundBand(buf *pix.Buffer, top, bottom int, wash sky.Wash) {
	start, end := min(top, buf.H())*buf.W(), min(bottom, buf.H())*buf.W()
	if wash.Strength <= 0 || start >= end {
		return
	}
	l := tabulate(func(c pix.RGB) pix.RGB { return pix.Blend(c, wash.Tint, wash.Strength) })
	band := buf.Pix()[start:end]
	for i, c := range band {
		band[i] = l.of(c)
	}
}

// blendTone blends c over the pixel at (x, y) by level, stepped to one of lit's
// falloff tones of peak.
func blendTone(buf *pix.Buffer, lit *world.Light, x, y int, c pix.RGB, level, peak float32) {
	if tone := light.Stepped(lit, level, peak, x, y); tone > 0 {
		buf.Put(x, y, pix.Blend(buf.At(x, y), c, tone))
	}
}

// paintLight blends e's light in c over what is already painted, at the level
// the model gives each cell stepped in lit, the window glass included.
func paintLight(buf *pix.Buffer, lit *world.Light, e light.Emitter, c pix.RGB) {
	if e.Strength <= 0 {
		return
	}
	b, peak := e.Bounds(), e.Peak()
	for y := b.Y; y < min(b.Bottom(), buf.H()); y++ {
		for x := b.X; x < min(b.Right(), buf.W()); x++ {
			blendTone(buf, lit, x, y, c, e.LevelAt(x, y), peak)
		}
	}
}

// paintMonitorHalos paints each halo over a lit monitor in the hue of the work on
// it. On dark themes only: on a light one the tint reads as grime.
func paintMonitorHalos(buf *pix.Buffer, lit *world.Light, th *theme.Theme, halos []light.Emitter) {
	if th.Kind != theme.Dark {
		return
	}
	for _, h := range halos {
		paintLight(buf, lit, h, h.Hue)
	}
}

// paintShadows lays the floor's shadows in c, strength deep at a shadow's
// center, stepped in lit.
func paintShadows(buf *pix.Buffer, lit *world.Light, depths *pix.Grid[float32], strength float32, c pix.RGB) {
	w := depths.W()
	for i, d := range depths.Cells() {
		if d > 0 {
			blendTone(buf, lit, i%w, i/w, c, d*strength, strength)
		}
	}
}

// neonLook is the neon sign's colors: a bright tube, the halo it throws on the
// wall and whatever hangs there, and a faintly tinted interior.
type neonLook struct{ tube, interior, halo pix.RGB }

const (
	// neonTubeWhiten is how far a lit tube's hue is pushed toward white: the core
	// of a real neon reads near-white, the color lives in the halo.
	neonTubeWhiten float32 = 0.38
	// neonInteriorTint is how much of the hue the dark interior picks up at full
	// power.
	neonInteriorTint float32 = 0.07
)

// neonLookOf is levels in th's colors; how strongly the halo throws them is the
// lights' call.
func neonLookOf(levels light.NeonLevels, th *theme.Theme) neonLook {
	hue := th.UI.NeonBrand.Mix(th.UI.NeonAlert, levels.Alert)
	return neonLook{
		tube:     pix.Blend(black, pix.Blend(hue, white, neonTubeWhiten), levels.Power),
		interior: pix.Blend(th.Office.NeonPanelBg, hue, neonInteriorTint*levels.Power),
		halo:     hue,
	}
}

// paintNeonPanel paints the neon sign's panel, a flat dark interior inside a lit
// tube border wide. Its text is the host's.
func paintNeonPanel(buf *pix.Buffer, panel layout.Bounds, border int, look neonLook) {
	fill(buf, panel, look.tube)
	// The room's border, which the board's text box is cut by, so the cells left
	// dark are the cells the text may fill.
	inside := layout.Bounds{X: panel.X + border, Y: panel.Y + border, W: panel.W - 2*border, H: panel.H - 2*border}
	fill(buf, inside, look.interior)
}

// clockDial is the wall clock: R its rim, F its face.
var clockDial = [...]string{
	"..RRR..",
	".RFFFR.",
	"RFFFFFR", //nolint:goconst // a dial, drawn row by row
	"RFFFFFR",
	"RFFFFFR",
	".RFFFR.",
	"..RRR..",
}

// paintClock paints the wall clock at at, telling now in now's own zone: a 7x7
// face whose hands quantize to 8 directions and are drawn as multi-pixel rays so
// they read clearly at this size.
func paintClock(buf *pix.Buffer, at layout.Point, now time.Time, th *theme.Theme) {
	o := &th.Office
	for dy, row := range clockDial {
		for dx, ch := range row {
			switch ch {
			case 'R':
				buf.Put(at.X+dx, at.Y+dy, o.ClockRim)
			case 'F':
				buf.Put(at.X+dx, at.Y+dy, o.ClockFace)
			}
		}
	}
	hand := func(dx, dy, reach int) {
		for step := 0; step <= reach; step++ {
			buf.Put(at.X+3+dx*step, at.Y+3+dy*step, o.ClockHand)
		}
	}
	hour, minute := float32(now.Hour()%12), float32(now.Minute())
	h := octantOffset((hour + minute/60) / 12)
	hand(h[0], h[1], 1)
	m := octantOffset(minute / 60)
	// The disc has a 3 px face at its cardinals but only 1 px at its diagonals, so
	// a diagonal minute hand 2 long would overwrite the rim and gap the border.
	reach := 2
	if m[0] != 0 && m[1] != 0 {
		reach = 1
	}
	hand(m[0], m[1], reach)
}

// octantOffset is turn, in turns from north, as the nearest of 8 directions.
func octantOffset(turn float32) [2]int {
	octants := [8][2]int{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}
	return octants[int(math.Round(float64(turn*8)))%8]
}

// runnerLatticeStride is the spacing of the runner's diamonds.
const runnerLatticeStride = 10

// paintRunner paints the corridor's runner carpet, along the cubicle aisle so
// the eye traces a path connecting the door, the rooms, the cubicles and the
// lounge.
func paintRunner(buf *pix.Buffer, box layout.Bounds, th *theme.Theme) {
	o := &th.Office
	bottom := min(box.Bottom(), buf.H())
	for y := box.Y; y < bottom; y++ {
		for x := box.X; x < min(box.Right(), buf.W()); x++ {
			dx, dy := x-box.X, y-box.Y
			c := o.RunnerBase
			switch {
			case y == box.Y || y+1 == bottom:
				c = o.RunnerEdge
			case (dx+dy)%runnerLatticeStride == 0 || (dx-dy)%runnerLatticeStride == 0:
				c = o.RunnerStripe
			}
			buf.Put(x, y, c)
		}
	}
}

// fill paints box in c.
func fill(buf *pix.Buffer, box layout.Bounds, c pix.RGB) {
	for y := box.Y; y < box.Bottom(); y++ {
		for x := box.X; x < box.Right(); x++ {
			buf.Put(x, y, c)
		}
	}
}
