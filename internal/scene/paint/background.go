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

// wall is the north wall as its windows cut it: the columns they tile, the band
// bandH tall, and the windows it shows, in the room whose wall it is, each framed
// as the theme's window part frames one.
type wall struct {
	room  *art.Room
	frame *world.Frame
	span  layout.Span
	bandH int
	bays  []layout.WindowBay
}

// wallOf is the wall of s, its windows window.
func wallOf(s *layout.Scene, window *world.Window) wall {
	return wall{room: s.Room(), frame: window.Frame, span: s.WallSpan(), bandH: s.WallBandH(), bays: s.WindowBays()}
}

// carpet is the carpet one frame lays: its speckle's hash, and the tone it lays
// for each code the hash comes to.
type carpet struct {
	mix   [4]uint32
	tones []pix.RGB
}

// carpetOf is the theme's carpet, speckled as s says in the variant's tones, each
// cast by the weather's ground tint a share of the way.
func carpetOf(s *world.Speckle, share float32, tones *sky.Tones, th *theme.Theme) carpet {
	surface, tint := &th.Surface, tones.GroundTint
	lit, base, dark := surface.CarpetLight.Mix(tint, share), surface.CarpetBase.Mix(tint, share), surface.CarpetDark.Mix(tint, share)
	c := carpet{tones: make([]pix.RGB, max(s.Period, 1))}
	for i, m := range s.Mix {
		c.mix[i] = uint32(m) //nolint:gosec // a hash's multiplier, from 0 to 65535 (world.Load)
	}
	for i := range c.tones {
		c.tones[i] = base
	}
	// The light codes last, so a code both name is light, as the first case of a
	// switch over them would have it.
	for _, codes := range [...]struct {
		codes []int
		tone  pix.RGB
	}{{s.DarkCodes, dark}, {s.LightCodes, lit}} {
		for _, code := range codes.codes {
			c.tones[code] = codes.tone
		}
	}
	return c
}

// at is the tone of the carpet's pixel (x, y): its speckle hash is two linear
// mixes of x and y, xored, modulo the speckle's period.
func (c carpet) at(x, y int) pix.RGB {
	ux, uy := uint32(x), uint32(y) //nolint:gosec // a hash, which wraps
	m := &c.mix
	hash := (ux*m[0] + uy*m[1]) ^ (ux * m[2]) ^ (uy * m[3])
	return c.tones[hash%uint32(len(c.tones))] //nolint:gosec // the period, from 1 to 1024 (world.Load)
}

// paintGroundAndWalls paints the ground, its carpet the floor part's of parts,
// and the wall's band, the posts between its windows included, over the whole of
// buf.
func paintGroundAndWalls(buf *pix.Buffer, w wall, tones *sky.Tones, th *theme.Theme, parts *world.Parts) {
	bandH := min(w.bandH, buf.H())
	fill(buf, layout.Bounds{W: buf.W(), H: bandH}, th.Surface.Wall)
	carpet := carpetOf(parts.Floor.Speckle, parts.View.CitySky.GroundTintShare, tones, th)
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
				if layout.WindowFrame(w.room, w.frame.TransomPct, dx, dy, size) {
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

// neonLookOf is levels in th's colors, as the theme's sign n lights them: its
// tube is the hue pushed its whiten toward white (the core of a real neon reads
// near-white, the color lives in the halo), then toward black as far as it is
// starved, and its dark interior picks up its tint of the hue at full power. How
// strongly the halo throws them is the lights' call.
func neonLookOf(levels light.NeonLevels, th *theme.Theme, n *world.Neon) neonLook {
	hue := th.UI.NeonBrand.Mix(th.UI.NeonAlert, levels.Alert)
	return neonLook{
		tube:     pix.Blend(n.Black, pix.Blend(hue, n.White, n.TubeWhiten), levels.Power),
		interior: pix.Blend(th.Office.NeonPanelBg, hue, n.InteriorTint*levels.Power),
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

// paintClock paints the wall clock at at, telling now in now's own zone: the
// theme's dial d, R its rim and F its face, and hands from its middle that
// quantize to 8 directions, drawn as multi-pixel rays so they read clearly at
// this size.
func paintClock(buf *pix.Buffer, at layout.Point, now time.Time, th *theme.Theme, d *world.Dial) {
	o := &th.Office
	for dy, row := range d.Rows {
		for dx, ch := range row {
			switch ch {
			case 'R':
				buf.Put(at.X+dx, at.Y+dy, o.ClockRim)
			case 'F':
				buf.Put(at.X+dx, at.Y+dy, o.ClockFace)
			}
		}
	}
	// The dial's middle pixel: a theme's dial has a row at least (world.Load).
	mid := layout.Point{X: at.X + len(d.Rows[0])/2, Y: at.Y + len(d.Rows)/2}
	hand := func(dx, dy, reach int) {
		for step := 0; step <= reach; step++ {
			buf.Put(mid.X+dx*step, mid.Y+dy*step, o.ClockHand)
		}
	}
	hour, minute := float32(now.Hour()%12), float32(now.Minute())
	h := octantOffset((hour + minute/60) / 12)
	hand(h[0], h[1], d.HourReach)
	m := octantOffset(minute / 60)
	// A round dial has a wider face at its cardinals than at its diagonals, so a
	// diagonal minute hand as long as a cardinal one would overwrite the rim and gap
	// the border.
	reach := d.MinuteReach
	if m[0] != 0 && m[1] != 0 {
		reach = d.DiagonalMinuteReach
	}
	hand(m[0], m[1], reach)
}

// octantOffset is turn, in turns from north, as the nearest of 8 directions.
func octantOffset(turn float32) [2]int {
	octants := [8][2]int{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}
	return octants[int(math.Round(float64(turn*8)))%8]
}

// paintRunner paints the corridor's runner carpet, along the cubicle aisle so
// the eye traces a path connecting the door, the rooms, the cubicles and the
// lounge: its diamonds the furniture part f's stride apart.
func paintRunner(buf *pix.Buffer, box layout.Bounds, th *theme.Theme, f *world.RecolourFurniture) {
	o, stride := &th.Office, f.RunnerLatticeStride
	bottom := min(box.Bottom(), buf.H())
	for y := box.Y; y < bottom; y++ {
		for x := box.X; x < min(box.Right(), buf.W()); x++ {
			dx, dy := x-box.X, y-box.Y
			c := o.RunnerBase
			switch {
			case y == box.Y || y+1 == bottom:
				c = o.RunnerEdge
			case (dx+dy)%stride == 0 || (dx-dy)%stride == 0:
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
