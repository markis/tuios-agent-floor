package tui

import (
	"image"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/floor"
	"tuios-office/internal/scene/footer"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
)

// Live is the agents an Office shows, and who is told how many desks it has for them.
// Each of its functions may be nil, for nobody, no death and no one told.
type Live struct {
	// Scene is the newest scene, which nobody changes; nil for nobody.
	Scene func() *agent.Scene
	// Dead is the names of the sources that died, in order.
	Dead func() []string
	// Seats is told how many desks each floor has, after the first frame of an
	// office at a size the last it was told of was not.
	Seats func(caps *[agent.MaxFloors]int)
	// MostDesks caps the desks of a floor; 0 caps none.
	MostDesks int
}

// Office paints the office of live agents, a floor at a time. A cell is one pixel
// wide and two tall, so an area of cols x rows cells is a cols x 2*rows viewport.
// Its Paint and Step are for the goroutine that runs the App, which uses its
// engine.
type Office struct {
	e    *scene.Engine
	th   *theme.Theme
	m    clock.Motion
	w    sky.Policy
	live Live
	// need is the smallest terminal that holds an office, footer included.
	need image.Point

	nav floor.Nav
	// floors is how many floors the building had in the last frame, which the floor
	// keys go by.
	floors int
	sweep  floor.Sweep
}

// NewOffice is the office of live drawn by e, in th, moving as m says, in the weather
// w gives.
func NewOffice(e *scene.Engine, th *theme.Theme, m clock.Motion, w sky.Policy, live Live) *Office {
	return &Office{e: e, th: th, m: m, w: w, live: live, need: Need(), floors: 1}
}

// Need is the smallest terminal that holds an office, its footer row included: what
// the too-small notice names. The scene part is at least 20 cells by 12, as the
// reference's.
func Need() image.Point {
	least := layout.MinSize()
	return image.Pt(max(least.W, 20), max((least.H+1)/2, 12)+FooterRows)
}

// Paint is the Office's Painter. Each frame takes the newest scene and the deaths
// once, keeps the floor shown in the building that scene has, and has the engine
// draw that floor of the whole office. The footer is there whether or not an office
// fits; a frame that is too small has the notice's ink. Once an office is drawn at
// another size than the last that Live.Seats was told of, it is told of its desks: so
// the frame of a new size is of the scene before it, and the next one of the agents
// at the new layout's desks, as soon as the feed has seated them.
func (o *Office) Paint(cols, rows int, now time.Time) Frame {
	var agents *agent.Scene
	if o.live.Scene != nil {
		agents = o.live.Scene()
	}
	o.floors = 1
	if agents != nil {
		o.floors = floor.Count(agents)
	}
	o.nav.Settle(o.floors)
	var dead []string
	if o.live.Dead != nil {
		dead = o.live.Dead()
	}
	in := &scene.Input{
		Viewport: layout.Full(cols, rows*2),
		Theme:    o.th,
		Timing:   o.m.Timing(now),
		Weather:  o.w,
		Floor:    o.nav.Current(),
		Agents:   agents,
		Scale:    1,
	}
	f := Frame{
		Footer: scene.FooterOf(in, cols, footer.Warning(dead), FooterKeys, FooterAlertKeys),
		Need:   o.need, NoticeInk: o.th.UI.TooltipDim,
	}
	if cols < o.need.X || rows+FooterRows < o.need.Y {
		return f
	}
	drawn, ok := o.e.Render(in)
	if !ok {
		return f
	}
	f.Pixels, f.Text, f.OK = drawn.Pixels, drawn.Text, true
	if o.live.Seats != nil {
		if caps, fresh := o.sweep.Capacities(in.Viewport, o.live.MostDesks); fresh {
			o.live.Seats(&caps)
		}
	}
	return f
}

// Step shows the floor by floors above the one shown, below it where by is under 0,
// if the building as the last frame drew it has that floor; else the floor stays.
func (o *Office) Step(by int) { o.nav.Navigate(o.nav.Current()+by, o.floors) }

// Boot is how many desks each floor has on a terminal of cols x termRows cells, as
// Capacities says, at most Live.MostDesks: what the feed starts with. A terminal that
// is smaller than Need, which holds no office, has those of one of Need's size, so that
// whoever comes is seated and counted by the footer, and at a desk once it grows.
// Live.Seats is not told of them by the first frame at that size, which computes none;
// a frame of another size tells it of its own.
func (o *Office) Boot(cols, termRows int) [agent.MaxFloors]int {
	if cols < o.need.X || termRows < o.need.Y {
		cols, termRows = o.need.X, o.need.Y
	}
	caps, _ := o.sweep.Capacities(painted(cols, termRows), o.live.MostDesks)
	return caps
}

// Capacities is how many desks each floor has on a terminal of cols x termRows
// cells, as an App paints it: the part past 1000x400 cells left out, and the
// footer's row. A floor has no more than most, where that is above 0, and none
// where no office fits.
func Capacities(cols, termRows, most int) [agent.MaxFloors]int {
	return floor.Capacities(painted(cols, termRows), most)
}

// painted is the viewport of a terminal of cols x termRows cells that an App has
// painted: that of its frames.
func painted(cols, termRows int) layout.Viewport {
	w, h := min(max(cols, 0), maxCols), min(max(termRows, 0), maxRows)
	return layout.Full(w, max(h-FooterRows, 0)*2)
}
