package tui

import (
	"cmp"
	"image"
	"slices"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/scene"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/floor"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// Live is the agents an Office shows, and who is told how many desks it has for them.
// Each of its functions may be nil, for nobody, no warning and no one told.
type Live struct {
	// Scene is the newest scene, which nobody changes; nil for nobody.
	Scene func() *agent.Scene
	// Warning is the footer's warning, "" for none.
	Warning func() string
	// Seats is told how many desks each floor has, after the first frame of an
	// office at a size the last it was told of was not.
	Seats func(caps *[agent.MaxFloors]int)
	// CPU is the newest history of the machine's load, nil for none.
	CPU func() []busy.Slice
	// Go goes to an agent's pane, as the person asked by clicking its figure or picking it;
	// nil for nowhere.
	Go func(id agent.ID)
	// MostDesks caps the desks of a floor; 0 caps none.
	MostDesks int
	// Layout is the name of the layout the office is laid out by: "" for none
	// chosen, which is the theme's own (World.Layout), any other a built-in
	// layout's (blueprint.Scene).
	Layout string
}

// Office paints the office of live agents, a floor at a time. A cell is one pixel
// wide and two tall, so an area of cols x rows cells is a cols x 2*rows viewport.
// Its Paint and Step are for the goroutine that runs the App, which uses its
// engine.
type Office struct {
	e *scene.Engine
	// w is the theme the office is drawn from, whose pack e draws with.
	w    *world.World
	th   *theme.Theme
	m    clock.Motion
	live Live
	// need is the smallest terminal that holds an office, footer included.
	need image.Point

	nav floor.Nav
	// floors is how many floors the building had in the last frame, which the floor
	// keys go by.
	floors int
	sweep  floor.Sweep

	// hit is the last frame's figures and text, which a pointer or a pick is taken against;
	// a copy, as the engine's own are for its next frame.
	hit scene.Frame
	// hover and picked are the agent under the pointer and the one picked, each if its flag
	// is set. Both are dropped by the frame that does not have the agent's figure.
	hover, picked      agent.ID
	hovering, isPicked bool

	// cpu is the history Live.CPU gave at the instant cpuAt, if cpuRead: what a frame at
	// that instant shows again, so a pause holds the clouds.
	cpu     []busy.Slice
	cpuAt   time.Time
	cpuRead bool
}

// NewOffice is the office of live drawn from the theme w, in th, one of w's
// variants, moving as m says, by an engine of its own that draws with w's pack.
// Its layouts are resolved against that pack, and where live chooses none it is
// laid out by w's.
func NewOffice(w *world.World, th *theme.Theme, m clock.Motion, live Live) *Office {
	live.Layout = cmp.Or(live.Layout, w.Layout)
	e := scene.NewEngine(w.Pack)
	return &Office{e: e, w: w, th: th, m: m, live: live, need: Need(e.Pack(), live.Layout), floors: 1}
}

// Need is the smallest terminal that holds an office under the layout called name,
// resolved against pack (blueprint.MinSize), its footer row included: what the
// too-small notice names. The scene part is at least 20 cells by 12, as the
// reference's, and is that where the layout lays out nothing with pack.
func Need(pack *art.Pack, name string) image.Point {
	least, _ := blueprint.MinSize(pack, name)
	return image.Pt(max(least.Size.W, 20), max((least.Size.H+1)/2, 12)+FooterRows)
}

// Paint is the Office's Painter. Each frame takes the newest scene and the warning
// once, and the CPU's history once its instant has moved (history), keeps the floor
// shown in the building that scene has, and has the engine draw that floor of the
// whole office. The footer is there whether or not an office
// fits; a frame that is too small has the notice's ink. Once an office is drawn at
// another size than the last that Live.Seats was told of, it is told of its desks: so
// the frame of a new size is of the scene before it, and the next one of the agents
// at the new layout's desks, as soon as the source has seated them.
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
	warning := ""
	if o.live.Warning != nil {
		warning = o.live.Warning()
	}
	in := &scene.Input{
		Viewport: layout.Full(cols, rows*2),
		Layout:   o.live.Layout,
		World:    o.w,
		Theme:    o.th,
		Timing:   o.m.Timing(now),
		Floor:    o.nav.Current(),
		Agents:   agents,
		Scale:    1,
	}
	in.CPU = o.history(now)
	f := Frame{
		Footer: scene.FooterOf(in, cols, warning, FooterKeys, FooterShortKeys, FooterAlertKeys),
		Need:   o.need, NoticeInk: o.th.UI.TooltipDim,
	}
	if cols < o.need.X || rows+FooterRows < o.need.Y {
		o.forget()
		return f
	}
	drawn, ok := o.e.Render(in)
	if !ok {
		o.forget()
		return f
	}
	f.Pixels, f.Text, f.OK = drawn.Pixels, drawn.Text, true
	o.hit = scene.Frame{Placements: slices.Clone(drawn.Placements), Text: drawn.Text.Clone()}
	o.dropGone()
	if id, ok := o.lit(); ok {
		f.Text = o.highlighted(id)
		f.Text.Card = o.card(id, agents, &drawn, cols, rows, now)
	}
	if o.live.Seats != nil {
		if caps, fresh := o.sweep.Capacities(o.e.Pack(), in.Viewport, o.live.MostDesks, o.live.Layout); fresh {
			o.live.Seats(&caps)
		}
	}
	return f
}

// history is the CPU's history for a frame at now: Live.CPU's newest once now is another
// instant than the last it was read at, else what that read gave. A pause holds the frame's
// instant while the sampler goes on, and each slice it closes pushes the oldest drawn out of
// the newest; so the paused frame keeps its clouds. A clock stepped back is another instant
// too, and reads the history afresh.
func (o *Office) history(now time.Time) []busy.Slice {
	if o.live.CPU == nil {
		return nil
	}
	if !o.cpuRead || !now.Equal(o.cpuAt) {
		o.cpu, o.cpuAt, o.cpuRead = o.live.CPU(), now, true
	}
	return o.cpu
}

// forget is what a frame with no office leaves: no figure to point at or pick, so neither a
// click nor Enter goes anywhere until an office is drawn again.
func (o *Office) forget() {
	o.hit = scene.Frame{}
	o.hovering, o.isPicked = false, false
}

// dropGone forgets the hover and the pick whose figure the last frame did not draw.
func (o *Office) dropGone() {
	has := func(id agent.ID) bool {
		return slices.ContainsFunc(o.hit.Placements, func(p figure.Placement) bool { return p.ID == id })
	}
	o.hovering = o.hovering && has(o.hover)
	o.isPicked = o.isPicked && has(o.picked)
}

// lit is the agent whose badge is highlighted: the one under the pointer, else the picked.
func (o *Office) lit() (agent.ID, bool) {
	switch {
	case o.hovering:
		return o.hover, true
	case o.isPicked:
		return o.picked, true
	}
	return 0, false
}

// highlighted is the text of the last frame with id's badge inverted: the tooltip's title ink
// as its plate and its background as the name's ink. It is a copy: the layer the engine
// handed over is kept.
func (o *Office) highlighted(id agent.ID) text.Layer {
	l := o.hit.Text.Clone()
	for i := range l.Badges {
		if l.Badges[i].Agent == id {
			l.Badges[i].Plate, l.Badges[i].Name.Ink = o.th.UI.TooltipTitle, o.th.UI.TooltipBg
		}
	}
	return l
}

// card is id's card beside its figure in the frame drawn, kept to the scene's cells; nil
// when agents has no slot for id or drawn no figure of it. The layer the hit test reads
// never holds it, so a press on a cell it covers goes to the figure under it.
func (o *Office) card(id agent.ID, agents *agent.Scene, drawn *scene.Frame, cols, rows int, now time.Time) *text.Card {
	if agents == nil {
		return nil
	}
	slot := agents.Agents[id]
	i := slices.IndexFunc(drawn.Placements, func(p figure.Placement) bool { return p.ID == id })
	if slot == nil || i < 0 {
		return nil
	}
	p := drawn.Placements[i]
	area := text.CardArea(drawn.Text.Within, min(cols, drawn.Pixels.W()), min(rows, drawn.Pixels.H()/2))
	c := text.LayCard(text.CardRows(slot, agents, o.th, now), text.FigureAnchor(o.e.FigureBounds(p), p.LabelAnchor), area, o.th)
	return &c
}

// Point is the pointer over the cell (col, row) of the last frame: the figure or badge there is
// highlighted, and a press on it goes to its agent and picks it. A press elsewhere goes nowhere.
func (o *Office) Point(col, row int, press bool) {
	id, ok := hitTest(&o.hit, o.e.FigureBounds, col, row)
	o.hover, o.hovering = id, ok
	if ok && press {
		o.picked, o.isPicked = id, true
		o.goTo(id)
	}
}

// Pick acts on a pick key: Tab and Shift+Tab pick the next and the previous figure of the floor
// shown by its desk, round the floor, Enter goes to the picked agent and Esc picks none. The
// pointer's highlight gives way to the pick until the pointer moves.
func (o *Office) Pick(k PickKey) {
	switch k {
	case PickGo:
		if o.isPicked {
			o.goTo(o.picked)
		}
	case PickClear:
		o.isPicked, o.hovering = false, false
	case PickNext, PickPrev:
		o.hovering = false
		o.step(k == PickNext)
	}
}

// step picks the figure after the picked one in desk order, or the one before it; with none
// picked, the first or the last.
func (o *Office) step(forward bool) {
	order := slices.Clone(o.hit.Placements)
	if len(order) == 0 {
		return
	}
	slices.SortStableFunc(order, func(a, b figure.Placement) int { return cmp.Compare(a.Desk, b.Desk) })
	at := slices.IndexFunc(order, func(p figure.Placement) bool { return o.isPicked && p.ID == o.picked })
	switch {
	case at < 0 && forward:
		at = 0
	case at < 0:
		at = len(order) - 1
	case forward:
		at = (at + 1) % len(order)
	default:
		at = (at + len(order) - 1) % len(order)
	}
	o.picked, o.isPicked = order[at].ID, true
}

// goTo goes to id's pane, where Live.Go is set.
func (o *Office) goTo(id agent.ID) {
	if o.live.Go != nil {
		o.live.Go(id)
	}
}

// Step shows the floor by floors above the one shown, below it where by is under 0,
// if the building as the last frame drew it has that floor; else the floor stays.
func (o *Office) Step(by int) { o.nav.Navigate(o.nav.Current()+by, o.floors) }

// Boot is how many desks each floor has on a terminal of cols x termRows cells, as
// Capacities says, at most Live.MostDesks: what the source starts with. A terminal that
// is smaller than Need, which holds no office, has those of one of Need's size, so that
// whoever comes is seated and counted by the footer, and at a desk once it grows.
// Live.Seats is not told of them by the first frame at that size, which computes none;
// a frame of another size tells it of its own.
func (o *Office) Boot(cols, termRows int) [agent.MaxFloors]int {
	if cols < o.need.X || termRows < o.need.Y {
		cols, termRows = o.need.X, o.need.Y
	}
	caps, _ := o.sweep.Capacities(o.e.Pack(), painted(cols, termRows), o.live.MostDesks, o.live.Layout)
	return caps
}

// Capacities is how many desks each floor has on a terminal of cols x termRows
// cells under the layout called name, resolved against pack, as an App paints it:
// the part past 1000x400 cells left out, and the footer's row. A floor has no more
// than most, where that is above 0, and none where no office fits.
func Capacities(pack *art.Pack, cols, termRows, most int, name string) [agent.MaxFloors]int {
	return floor.Capacities(pack, painted(cols, termRows), most, name)
}

// painted is the viewport of a terminal of cols x termRows cells that an App has
// painted: that of its frames.
func painted(cols, termRows int) layout.Viewport {
	w, h := min(max(cols, 0), maxCols), min(max(termRows, 0), maxRows)
	return layout.Full(w, max(h-FooterRows, 0)*2)
}
