// Package outside is what the office's windows show: the sky, and in front of it
// the city and the clouds. It paints no pixel itself; it hands each window a
// view of the glass, one color per cell, for the painter to lay.
package outside

import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// Wall is the north wall as its windows cut it: the columns they tile, the band
// bandH tall, and the windows it shows (outside.rs Wall), in the room whose
// windows they are.
type Wall struct {
	Room  *art.Room
	Span  layout.Span
	BandH int
	Bays  []layout.WindowBay
	// SignEast is the first column east of the neon sign, which hangs before
	// the glass at the wall's west end; 0 where it hangs before none of the
	// glass's rows (eastOf).
	SignEast int
}

// WallOf is the wall of s.
func WallOf(s *layout.Scene) Wall {
	w := Wall{Room: s.Room(), Span: s.WallSpan(), BandH: s.WallBandH(), Bays: s.WindowBays()}
	w.SignEast = w.eastOf(s.BoardPanel())
	return w
}

// eastOf is the first column east of sign where it hangs before any of the
// glass's rows, which it hides; 0 where it hangs before none of them, or is no
// box at all.
func (w Wall) eastOf(sign layout.Bounds) int {
	top := w.GlassTop()
	if sign.W <= 0 || sign.H <= 0 || sign.Y >= top+w.GlassH() || sign.Bottom() <= top {
		return 0
	}
	return sign.Right()
}

// Run is the columns the city's strip spans: the window run, the door's slot
// included.
func (w Wall) Run() layout.Span { return layout.WindowRun(w.Room, w.Span) }

// Axis is the columns the clouds' time axis spans: from the first glass column
// east of the sign (SignEast) to the eastmost glass's east end, so the whole of
// it is glass that shows. With SignEast 0 it starts at the westmost glass's west
// column. {0, 0} with no window, or with no glass east of the sign.
func (w Wall) Axis() layout.Span {
	if len(w.Bays) == 0 {
		return layout.Span{}
	}
	rows := w.Rows()
	last := w.Bays[len(w.Bays)-1].GlassBox(rows)
	for _, bay := range w.Bays {
		glass := bay.GlassBox(rows)
		if west := max(glass.X, w.SignEast); west < glass.Right() {
			return layout.Span{Start: west, End: last.Right()}
		}
	}
	return layout.Span{}
}

// Rows is the rows a window spans, frame included.
func (w Wall) Rows() layout.Span { return layout.WindowRows(w.Room, w.BandH) }

// GlassTop is the glass's first row, under the window's top frame.
func (w Wall) GlassTop() int { return w.Rows().Start + w.Room.FrameW }

// GlassH is the glass's rows.
func (w Wall) GlassH() int { return layout.GlassRows(w.Room, w.Rows().Len()) }

// View is what one window shows: a color for every cell of its box, the joinery's
// cells holding none.
type View struct {
	room *art.Room
	// crossed is whether the theme's window part crosses the glass with a
	// mullion, and with a transom transomPct down it (layout.WindowFrame): a
	// frame does, and a frame of art, which lays its own joinery over the
	// glass, does not.
	crossed    bool
	transomPct int
	bay        layout.WindowBay
	rows       layout.Span
	colors     []pix.RGB
}

// newView is the view of bay, its rows rows, framed as the theme's window
// part window frames it.
func newView(room *art.Room, window *world.Window, bay layout.WindowBay, rows layout.Span) View {
	v := View{room: room, bay: bay, rows: rows, colors: make([]pix.RGB, bay.W*rows.Len())}
	if f := window.Frame; f != nil {
		v.crossed, v.transomPct = true, f.TransomPct
	}
	return v
}

func (v *View) size() layout.Size { return layout.Size{W: v.bay.W, H: v.rows.Len()} }

// joinery reports whether the cell (dx, dy) of the view, size big, is joinery
// that shows nothing: the window frame's ring, the room's frame wide, and
// where the part crosses the glass, its mullion and transom.
func (v *View) joinery(dx, dy int, size layout.Size) bool {
	if v.crossed {
		return layout.WindowFrame(v.room, v.transomPct, dx, dy, size)
	}
	frameW := v.room.FrameW
	return dx < frameW || dx+frameW >= size.W || dy < frameW || dy+frameW >= size.H
}

// Bay is the window the view is of.
func (v *View) Bay() layout.WindowBay { return v.bay }

// Glass is the box of its glass.
func (v *View) Glass() layout.Bounds { return v.bay.GlassBox(v.rows) }

// At is what the cell (dx, dy), counted from the bay's top-left, shows. False on
// the joinery and off the box.
func (v *View) At(dx, dy int) (pix.RGB, bool) {
	size := v.size()
	if dx < 0 || dy < 0 || dx >= size.W || dy >= size.H || v.joinery(dx, dy, size) {
		return pix.RGB{}, false
	}
	return v.colors[dy*size.W+dx], true
}

// Each visits every glass cell row by row, west to east, with its absolute column
// and row, its glass row gy, and what it shows; the cell then shows what f
// returns.
func (v *View) Each(f func(x, y, gy int, c pix.RGB) pix.RGB) {
	size := v.size()
	for dy := range size.H {
		for dx := range size.W {
			if v.joinery(dx, dy, size) {
				continue
			}
			i := dy*size.W + dx
			v.colors[i] = f(v.bay.X+dx, v.rows.Start+dy, dy-1, v.colors[i])
		}
	}
}

// Plain is a view of w's every window, framed as the theme's window part
// frames it, its glass all c.
func Plain(w Wall, window *world.Window, c pix.RGB) []View {
	views := make([]View, len(w.Bays))
	rows := w.Rows()
	for i, bay := range w.Bays {
		views[i] = newView(w.Room, window, bay, rows)
		views[i].Each(func(_, _, _ int, _ pix.RGB) pix.RGB { return c })
	}
	return views
}

// Front is what stands before the sky: the city. x is counted from the wall's
// run start, gy is the glass row.
type Front interface {
	At(x, gy int) (pix.RGB, bool)
}

// Layer paints between the sky and the city: the clouds. front tells it which
// cells the city fills, by absolute column x and glass row gy.
type Layer interface {
	Paint(v *View, front func(x, gy int) bool)
}

// Input is what the windows show.
type Input struct {
	Moment *sky.Moment
	Wall   Wall
	Theme  *theme.Theme
	// View is the theme's view through the windows, and Light its light, whose
	// dither the sky's bands step by (light.Nearest): the frame's theme's, for
	// reading only.
	View  *world.View
	Light *world.Light
	// Window is the theme's window part, which frames each window's glass
	// (layout.WindowFrame): the frame's theme's, for reading only.
	Window *world.Window
	// City and Clouds may be nil.
	City   Front
	Clouds Layer
}

// Views is one view per window of in.Wall, in its order, back to front: the sky,
// the clouds over it, the city before them both, so a cloud never paints a cell
// the city fills. The sky is in.View's.
func Views(in *Input) []View {
	tones := skyOf(in.Moment, in.Theme, in.View, in.Light, in.Wall)
	run, glassH := in.Wall.Run(), in.Wall.GlassH()
	rows := in.Wall.Rows()
	front := func(x, gy int) bool {
		if in.City == nil {
			return false
		}
		_, ok := in.City.At(x-run.Start, gy)
		return ok
	}
	views := make([]View, len(in.Wall.Bays))
	for i, bay := range in.Wall.Bays {
		v := &views[i]
		*v = newView(in.Wall.Room, in.Window, bay, rows)
		v.Each(func(x, y, gy int, _ pix.RGB) pix.RGB {
			if in.City != nil {
				if c, ok := in.City.At(x-run.Start, gy); ok {
					return c
				}
			}
			return tones.over(tones.color(bay, x, y, gy, glassH))
		})
		if in.Clouds != nil {
			in.Clouds.Paint(v, front)
		}
	}
	return views
}
