// Package scene is the office's one entry for a terminal: Render turns a
// viewport, a theme and an instant into the pixels of one frame.
package scene

import (
	"cmp"
	"image"
	"maps"
	"slices"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/chitchat"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/clouds"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/floor"
	"tuios-agent-floor/internal/scene/footer"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/paint"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/room"
	"tuios-agent-floor/internal/scene/route"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/skyline"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/walk"
	"tuios-agent-floor/internal/scene/world"
)

// layoutCacheSize is how many layouts an Engine keeps: enough to flip between
// a few floors at one size, and a fixed bound however often the terminal is
// resized. A capacity sweep lays out ten floors, so it does not come through
// here (floor.Capacities): it would drop the floors that are shown.
const layoutCacheSize = 4

// Input is everything one frame depends on, besides the light of the live frames of
// its floor before it and the cloud rasters earlier frames have yet to draw (Engine).
type Input struct {
	Viewport layout.Viewport
	// Layout is the name of the layout the office is laid out by: "" for none
	// chosen, which is the layout office, any other a built-in layout's
	// (blueprint.Scene).
	Layout string
	// World is the theme the frame is drawn from: the parts of the room, the
	// agents' figures and the live signals it shows. Its pack is the engine's
	// (NewEngine). A frame with none, or with a theme of another pack, is the
	// caller's mistake, which Render panics on.
	World *world.World
	// Theme is the colors the frame is drawn in.
	Theme  *theme.Theme
	Timing clock.Timing
	// weather is the room's light under a weather the reference snapshots
	// were drawn in. Only this package's tests set it; the zero value is
	// sky.Clear, the weather every office is under.
	weather sky.Weather
	// CPU is the machine's recent load: closed slices, oldest first; nil for none.
	CPU []busy.Slice
	// Floor is the floor's index, 0 the ground floor. Its building is as many
	// floors tall as Agents say (placeOf), which the wall board and the floor
	// indicator count from; the sky's altitude counts the floor alone (altitude).
	Floor int
	// Agents are the whole office's, for reading only; nil for nobody, which,
	// unlike an empty Scene, tells the cast nothing (recast). The frame shows
	// those with a desk on Floor.
	Agents *agent.Scene
	// Settled is for a still image, which has no time to fade in: the frame is of a
	// floor that has long been as it is, and leaves the live ones as they were. Its
	// walks are its own, from a fresh floor, as if the office opened at its instant:
	// every idle agent sits. It shows no cup and no bubble, and records none. Its
	// clouds are whole: none waits to be drawn or grows in.
	Settled bool
	Scale   int             // 1 in stage 1; the zoom camera uses more
	Crop    image.Rectangle // in scaled pixels; the zero Rectangle means everything
}

// Frame is a rendered frame and the layout it was painted from.
type Frame struct {
	Pixels *pix.Buffer
	// Layout is always the unscaled layout, whatever Scale and Crop did to Pixels.
	Layout *layout.Scene
	// Placements are the figures drawn, in the order they were: whose badge
	// hangs where, the last on top.
	Placements []figure.Placement
	// Text is what the terminal writes over the unscaled picture: a badge over
	// each figure drawn, in Placements' order, a bubble over the badge of each
	// agent speaking, then the wall board's lines and the floor indicator.
	Text text.Layer
}

// Engine renders the office. One goroutine uses it at a time. A live frame depends
// on the ones of its floor before it by what rooms and walks keep, and on any frame
// before it by the clouds: a live frame draws only a few of the cloud rasters that a
// resize, new slices or a step of the light leave missing or stale, newest first,
// and lays the rest as earlier frames left them, until all are drawn. It depends on
// nothing else: the looks and the city it keeps only spare their making again.
// The rooms' light goes by one clock across live frames: an instant behind the last
// frame's counts as no time and the next one ahead in full, so the steps of two
// clocks fed to one engine add up. Walks go by wall time instead: a floor shown again
// derives its walks afresh from its frame's instant, whatever frames came before. An
// arrival still inside its first 4 s (the entry window) walks on from where the clock
// puts it, a later one is at its desk, an exit restarts from the chair, and a wanderer
// sits at its desk; a new layout starts the walks of its floor afresh too. A still has a
// clock of its own. The cups on the desks and the conversations are the whole office's,
// whichever floor is shown. It draws with one pack, a theme's (NewEngine), and each
// frame from that theme's parts, as its input names it (Input.World).
type Engine struct {
	pack    *art.Pack
	city    skyline.Cache  // the city behind the windows, drawn again only when its colors change
	clouds  clouds.Cache   // the CPU's clouds, a raster to a slice
	layouts []cachedLayout // most recently used last
	// rooms are the lights of a building's floors, by index. A floor not drawn for
	// any time is frozen, and finds its light again when it is.
	rooms [agent.MaxFloors]room.State
	// walks are the walks of a building's floors, by index, each made as its floor is
	// drawn. Only the floor shown steps and keeps its walks: one left forgets them, as
	// it sees no one come or go, and is walked afresh by wall time when shown again,
	// so an arrival still inside its entry window is as far on as the clock says, a later
	// one is at its desk, an exit starts again from the chair, and a wanderer sits at its
	// desk.
	walks [agent.MaxFloors]*walk.Floor
	// shown is the floor of the last live frame of the building's floors: the one
	// whose walks are kept.
	shown int
	// looks are the agents' frames in their own colors, kept while they are in the
	// office.
	looks *figure.Cache
	// coffee is the office's cups, kept across floors while their agents are in the
	// office (floor/mod.rs:307-313): each live frame stamps those who carry one.
	coffee *figure.Coffee
	// chats are the office's conversations, each keyed by its venue, the venue's
	// floor in the key (floor/mod.rs:534-536). One whose floor is left expires.
	chats map[chitchat.Venue]*chitchat.Chat
	// cast is the index each agent in the office was given, by id: in a theme
	// whose figures are a cast, the character it wears plus the cast's length
	// for each round of recolouring (figure.CharacterOf). A main agent takes
	// the lowest index free as it arrives, in the order the office first saw
	// it, and frees it when its slot is gone; a subagent takes none of its own,
	// and holds its parent's (recast). It lives in memory: a new engine, as
	// after a restart, starts with no one cast. castSeq is the Seq of the slot
	// each index was given to, so that a slot made anew under an id is a new
	// arrival.
	cast    map[agent.ID]int
	castSeq map[agent.ID]uint64
}

// layoutKey is what a cached layout is of: two layouts never share one. The
// pack is the one the layout was resolved against, whose entries its pieces are.
type layoutKey struct {
	pack     *art.Pack
	name     string
	viewport layout.Viewport
	floor    int
}

type cachedLayout struct {
	key   layoutKey
	scene *layout.Scene
}

// NewEngine is an engine that draws with pack: the pack of the theme its frames
// are drawn from (Input.World).
func NewEngine(pack *art.Pack) *Engine {
	return &Engine{
		pack: pack, looks: figure.NewCache(pack), coffee: figure.NewCoffee(), chats: map[chitchat.Venue]*chitchat.Chat{},
		cast: map[agent.ID]int{}, castSeq: map[agent.ID]uint64{},
	}
}

// FigureBounds is the pixels of p's figure: its frame's size from its top-left pixel, in the
// unscaled picture a Frame's Placements are of.
//
//nolint:gocritic // hugeParam: a Placement is passed by value, as the hit test takes its bounds
func (e *Engine) FigureBounds(p figure.Placement) image.Rectangle {
	fr := e.looks.Art(p.ID, p.Piece).FrameAt(p.Frame)
	return image.Rect(p.TopLeft.X, p.TopLeft.Y, p.TopLeft.X+fr.W(), p.TopLeft.Y+fr.H())
}

// Render paints the office of in.Floor, lit for who is in it; false where the
// viewport is too small for an office.
func (e *Engine) Render(in *Input) (Frame, bool) {
	ctx, bubbles, ok := e.contextOf(in)
	if !ok {
		return Frame{}, false
	}
	s := ctx.Scene
	buf := pix.NewBuffer(s.BufW, s.BufH, pix.RGB{})
	drawn := paint.Frame(ctx, buf)
	return Frame{Pixels: scaled(buf, in.Scale, in.Crop), Layout: s, Placements: drawn, Text: textOf(in, ctx, drawn, bubbles)}, true
}

// textOf is the text over ctx's frame, which drew drawn: their badges, each named
// among the agents of its floor, those drawn nowhere and those leaving included;
// then bubbles, in their order, each over its speaker's badge, none for a speaker
// with no badge (pixel_painter/mod.rs:299-306); then the signs, which speak for that
// floor.
func textOf(in *Input, ctx *paint.Context, drawn []figure.Placement, bubbles []chitchat.Bubble) text.Layer {
	l := text.Layer{Within: ctx.Scene.TextArea()}
	if ctx.Agents != nil {
		names := text.NamesakesOf(maps.Values(ctx.Agents.Agents))
		for i := range drawn {
			if s := ctx.Agents.Agents[drawn[i].ID]; s != nil {
				l.Badges = append(l.Badges, text.NewBadge(drawn[i].LabelAnchor, s, names, ctx.Scene.Room().BadgeCells(), in.Theme))
			}
		}
	}
	for _, b := range bubbles {
		if i := slices.IndexFunc(l.Badges, func(badge text.Badge) bool { return badge.Agent == b.Speaker }); i >= 0 {
			l.Bubbles = append(l.Bubbles, text.NewBubble(&l.Badges[i], b.Text, in.Theme))
		}
	}
	place := placeOf(in)
	board := text.WallBoard(ctx.Agents, place, in.Timing, ctx.Scene.Room().NeonPanelInnerW())
	board.WriteOn(&in.World.Parts.Sign, &in.World.Signals, in.Theme)
	l.Signs = text.Signs(&board, ctx.Scene, place, in.Theme)
	return l
}

// FooterOf is the footer of in's floor, width cells wide, with warning and the key
// hints keys, shortKeys (which may be "") and alertKeys: the counts of the agents with a desk on it, and the
// whole office's beside them. It needs no office, so a terminal too small for one
// has it all the same.
func FooterOf(in *Input, width int, warning, keys, shortKeys, alertKeys string) []text.Span {
	place := placeOf(in)
	fi := footer.Inputs{Floor: place.Index, Floors: place.Floors, Warning: warning, Keys: keys, ShortKeys: shortKeys, AlertKeys: alertKeys}
	if in.Agents != nil {
		shown := floor.Project(in.Agents, in.Floor)
		fi.Counts, fi.Tools = tally.Of(shown), tally.Tools(shown)
		fi.PerFloor, fi.Unseated, fi.All = tally.PerFloor(in.Agents), tally.Unseated(in.Agents), len(in.Agents.Agents)
	}
	return footer.Of(&fi, width, in.Theme)
}

// placeOf is where in's floor stands, the one count of its building's floors the
// sky, the board and the indicator share (floor/mod.rs FloorPlace): one floor past
// the highest any agent has a desk on, and at least the one shown.
func placeOf(in *Input) text.Place {
	floors := 1
	if in.Agents != nil {
		floors = floor.Count(in.Agents)
	}
	return text.Place{Index: in.Floor, Floors: max(floors, in.Floor+1)}
}

// contextOf is what in's frame shows, and the bubbles of the conversations held on
// its floor; false where the viewport is too small for an office. A live frame
// first forgets the cups of those who have left the office, draws the desks with
// the office's cups, and after the frame stamps those who carry one; a still has
// no cups and keeps the office's as they were, and holds no conversation.
func (e *Engine) contextOf(in *Input) (*paint.Context, []chitchat.Bubble, bool) {
	w := e.worldOf(in)
	agents := e.floorOf(in)
	s, ok := e.layoutFor(in.Layout, in.Viewport, in.Floor)
	if !ok {
		return nil, nil, false
	}
	e.show(in)
	if !in.Settled {
		e.coffee.Evict(in.Agents)
	}
	moment := momentOf(in)
	indoor, neon := e.roomLight(in, agents)
	ctx := &paint.Context{
		Scene: s, Pack: e.pack, Theme: in.Theme, Parts: &w.Parts, Signals: &w.Signals,
		Moment: moment, Timing: in.Timing, Agents: agents, Looks: e.looks,
	}
	ctx.Outside = outside.Views(e.outsideOf(in, s, &moment))
	var bubbles []chitchat.Bubble
	if agents != nil {
		bubbles = e.figuresOf(in, ctx, agents)
	}
	ctx.Lights = light.Of(s, &moment, e.pack, &light.Inputs{
		IndoorScale: indoor,
		Neon:        neon,
		Beat:        in.Timing.Beat,
		Screens:     litScreens(ctx.Desks),
		Light:       &w.Parts.Light,
		Sign:        &w.Parts.Sign,
		Signals:     &w.Signals,
	})
	return ctx, bubbles, true
}

// worldOf is in's theme, which its frame is drawn from. A frame with none,
// with a theme whose pack is not the engine's, or with a part a painter would
// read through a nil (world.World.Check), is the caller's mistake, and
// panics: the engine's layouts are resolved against its pack, the frame is
// drawn with it, and each painter reads its part's kind's values.
func (e *Engine) worldOf(in *Input) *world.World {
	switch {
	case in.World == nil:
		panic("scene: Input.World is nil: a frame is drawn from a loaded theme (world.Load)")
	case in.World.Pack != e.pack:
		panic("scene: Input.World's pack is not the engine's: an engine draws the themes of the pack it is made with (NewEngine)")
	}
	if err := in.World.Check(); err != nil {
		panic("scene: Input.World is no theme a painter can draw: " + err.Error())
	}
	return in.World
}

// figuresOf fills in ctx's figures, desks, busy stations and door for agents, the
// agents of in's floor, and returns the bubbles of the conversations at its venues
// (sim/mod.rs:393-420, floor/mod.rs:362-371).
func (e *Engine) figuresOf(in *Input, ctx *paint.Context, agents *agent.Scene) []chitchat.Bubble {
	s, now := ctx.Scene, in.Timing.Now
	motion := in.Timing.Beat.Motion()
	step := e.walksOf(in).Step(s, agents, now, motion)
	placing := &figure.Input{
		Scene: s, Pack: e.pack, Theme: in.Theme, Figures: &in.World.Figures, Signals: &in.World.Signals,
		Agents: agents, Now: now, Beat: in.Timing.Beat, Motion: motion, Poses: step.Poses, Cast: e.cast,
	}
	chats := e.chats
	if in.Settled {
		chats = map[chitchat.Venue]*chitchat.Chat{}
	} else {
		placing.Coffee = e.coffee
	}
	ctx.Door = step.Door
	ctx.Figures, ctx.Desks = figure.Place(placing), figure.Desks(placing)
	visits := figure.Visits(placing)
	ctx.Busy = busyOf(s, visits)
	bubbles := chitchat.Update(chats, in.Floor, visitorsOf(s, visits), now)
	if !in.Settled {
		// After the desks: a cup is on the desk from the frame after it is carried.
		e.coffee.Record(figure.Carriers(placing), now)
	}
	return bubbles
}

// busyOf is, by s's waypoint index, whether one of visits rests there; nil for no
// visits (pixel_painter/mod.rs:494-498).
func busyOf(s *layout.Scene, visits []figure.Visit) []bool {
	if len(visits) == 0 {
		return nil
	}
	resting := make([]bool, len(s.Waypoints))
	for _, v := range visits {
		if v.Waypoint >= 0 && v.Waypoint < len(resting) {
			resting[v.Waypoint] = true
		}
	}
	return resting
}

// visitorsOf is visits as the conversations see them: those resting where one can
// chat, each under its venue's waypoint, a meeting slot's with its room
// (sim/mod.rs:1016-1023).
func visitorsOf(s *layout.Scene, visits []figure.Visit) []chitchat.Visitor {
	var out []chitchat.Visitor
	for _, v := range visits {
		if v.Waypoint < 0 || v.Waypoint >= len(s.Waypoints) {
			continue
		}
		w := &s.Waypoints[v.Waypoint]
		if !chitchat.Supports(w) {
			continue
		}
		out = append(out, chitchat.Visitor{
			Waypoint: chitchat.VenueWaypoint(v.Waypoint, s.Waypoints),
			ID:       v.ID,
			Group:    w.Group,
			HasGroup: w.HasGroup,
		})
	}
	return out
}

// floorOf is the agents of in's floor; nil for nobody. The looks of all who are
// in the office are kept, in its theme's figures, whichever floor they are on:
// one floor's alone would have the others' made anew each time another is shown.
// The cast is the whole office's too, brought in line with in's agents first.
func (e *Engine) floorOf(in *Input) *agent.Scene {
	e.recast(in.Agents)
	e.looks.Wear(&in.World.Figures)
	e.looks.Cast(e.cast)
	if in.Agents == nil {
		e.looks.Retain(nil)
		return nil
	}
	e.looks.Retain(in.Agents.Agents)
	return floor.Project(in.Agents, in.Floor)
}

// recast brings the cast in line with agents, the whole office's. A frame with
// no agent list (nil) tells it nothing of who has left, and leaves it as it
// was, so that those in the office before it wear the same characters after
// it; an empty list is an office everyone has left. Such a frame still drops
// the looks, which are made again from the cast as they were, and, if it is
// live, the cups (figure.Coffee.Evict).
//
// It frees the index of each agent whose slot is gone, or was made
// anew under its id. Then each main agent new to it takes the lowest index
// free, in the order the office first saw them (agent.Slot.Seq, then id), so
// that several arriving in one read take theirs in the order they were
// listed. Then each new subagent takes its parent's index without holding
// one: it wears its parent's character, with its team's cap, and does not
// use up the cast. One whose parent is gone wears the first character's, index
// 0. An agent keeps what it was given for as long as its slot lives, so that
// its character never changes while it runs: a subagent whose parent leaves
// keeps its parent's character until it leaves too, while the next to arrive
// takes the index its parent freed. The cast is kept whatever the theme, as it
// costs a walk of the agents; only a cast reads it.
func (e *Engine) recast(agents *agent.Scene) {
	if agents == nil {
		return
	}
	living := agents.Agents
	for id := range e.cast {
		if s := living[id]; s == nil || s.Seq != e.castSeq[id] {
			delete(e.cast, id)
			delete(e.castSeq, id)
		}
	}
	var mains, subs []*agent.Slot
	for id, s := range living {
		switch _, cast := e.cast[id]; {
		case cast:
		case s.ParentID == nil:
			mains = append(mains, s)
		default:
			subs = append(subs, s)
		}
	}
	if len(mains) > 0 {
		taken := map[int]bool{}
		for id, index := range e.cast {
			if living[id].ParentID == nil {
				taken[index] = true
			}
		}
		slices.SortFunc(mains, func(a, b *agent.Slot) int {
			return cmp.Or(cmp.Compare(a.Seq, b.Seq), cmp.Compare(a.ID, b.ID))
		})
		free := 0
		for _, s := range mains {
			for taken[free] {
				free++
			}
			taken[free] = true
			e.cast[s.ID], e.castSeq[s.ID] = free, s.Seq
		}
	}
	for _, s := range subs {
		e.cast[s.ID], e.castSeq[s.ID] = e.cast[*s.ParentID], s.Seq // 0 for a parent gone
	}
}

// keepsWalks is whether in's frame is a live one of a floor of the building's, the
// only kind that keeps walks.
func (e *Engine) keepsWalks(in *Input) bool {
	return !in.Settled && in.Floor >= 0 && in.Floor < len(e.walks)
}

// show makes the floor of in, a live frame of the building's, the one shown: the
// floor it leaves forgets its walks.
func (e *Engine) show(in *Input) {
	if !e.keepsWalks(in) || in.Floor == e.shown {
		return
	}
	e.walks[e.shown] = nil
	e.shown = in.Floor
}

// walksOf is the walks in's frame steps: for a live frame, those of its floor, made
// on the first since it was last left; a fresh floor's for a still, and for a floor
// outside the building's ten, which keeps none.
func (e *Engine) walksOf(in *Input) *walk.Floor {
	if !e.keepsWalks(in) {
		return walk.NewFloor(route.NewAStar())
	}
	if e.walks[in.Floor] == nil {
		e.walks[in.Floor] = walk.NewFloor(route.NewAStar())
	}
	return e.walks[in.Floor]
}

// roomLight is how lit in's floor is and how its sign shines, for agents, who are
// on it, under its theme's sign and light; for a live frame, a step on from its
// last one. A floor past the building's tenth, which no agent has a desk on,
// keeps no light, and is as a still shows it.
func (e *Engine) roomLight(in *Input, agents *agent.Scene) (float32, light.NeonLevels) {
	var counts tally.Counts
	if agents != nil {
		counts = tally.Of(agents)
	}
	occupied := counts.Total > 0
	parts := &in.World.Parts
	if in.Settled || in.Floor < 0 || in.Floor >= len(e.rooms) {
		return room.Settled(&parts.Sign, &parts.Light, &in.World.Signals, counts, occupied, in.Timing)
	}
	return e.rooms[in.Floor].Step(&parts.Sign, &parts.Light, &in.World.Signals, counts, occupied, in.Timing, in.Timing.Now)
}

// litScreens are the screens of desks that are lit, which the halos over them
// share with the glow on them.
func litScreens(desks []figure.DeskProps) []light.Screen {
	var screens []light.Screen
	for i := range desks {
		if hue := desks[i].Screen; hue != nil {
			screens = append(screens, light.Screen{Desk: i, Hue: *hue})
		}
	}
	return screens
}

// momentOf is the sky of in, seen from its floor, under its theme's view and light.
func momentOf(in *Input) sky.Moment {
	parts := &in.World.Parts
	return sky.Resolve(sky.At(in.Timing, in.weather), in.Theme, &parts.View, &parts.Light, altitude(in.Floor), in.Timing)
}

// altitude is how high floor index stands: 0 on the ground floor and 1 on the
// highest an office can have (agent.MaxFloors), whatever floors are in use, so a
// floor's city does not change as the building grows over it or shrinks back.
// The reference counts from its building's top floor instead.
func altitude(index int) float32 {
	const top = agent.MaxFloors - 1
	return float32(min(max(index, 0), top)) / top
}

// layoutFor is the office of floor index on v under the layout called name,
// resolved against the engine's pack, the one it paints with: the same one
// each time while it is cached; false where none fits.
func (e *Engine) layoutFor(name string, v layout.Viewport, index int) (*layout.Scene, bool) {
	key := layoutKey{e.pack, name, v, index}
	for i, c := range e.layouts {
		if c.key == key {
			e.layouts = append(append(e.layouts[:i], e.layouts[i+1:]...), c)
			return c.scene, true
		}
	}
	s, ok := blueprint.Scene(e.pack, name, v, index, nil)
	if !ok {
		return nil, false
	}
	if len(e.layouts) == layoutCacheSize {
		e.layouts = append(e.layouts[:0], e.layouts[1:]...)
	}
	e.layouts = append(e.layouts, cachedLayout{key, s})
	return s, true
}

// Pack is the pack the engine paints with, which its layouts are resolved
// against: the one whoever asks of a layout for it asks with (blueprint.MinSize,
// floor.Capacities).
func (e *Engine) Pack() *art.Pack { return e.pack }

// outsideOf is what the windows of s show at moment, the view of in's theme: the
// sky, the clouds of in's CPU over it and, for a view with a city, the city
// before them. A nil pointer is left out, as it would be no nil interface.
func (e *Engine) outsideOf(in *Input, s *layout.Scene, moment *sky.Moment) *outside.Input {
	wall := outside.WallOf(s)
	view := &in.World.Parts.View
	out := &outside.Input{
		Moment: moment, Wall: wall, Theme: in.Theme, View: view, Light: &in.World.Parts.Light, Window: &in.World.Parts.Window,
	}
	if view.CitySky != nil {
		if strip := e.city.Strip(&skyline.Input{
			Pack: e.pack, RunW: wall.Run().Len(), GlassH: wall.GlassH(),
			Altitude: moment.Altitude, Tones: &moment.Tones, Theme: in.Theme, View: view,
		}); strip != nil {
			out.City = strip
		}
	}
	if layer := e.clouds.Layer(&clouds.Input{Moment: moment, Wall: wall, CPU: in.CPU, Whole: in.Settled, View: view}); layer != nil {
		out.Clouds = layer
	}
	return out
}

// scaled is the part of buf that crop selects once every pixel is scale pixels
// square, clipped to the scaled frame: all of it for the zero Rectangle, nothing
// for any other empty one. At scale 1 with the zero crop that is buf itself.
func scaled(buf *pix.Buffer, scale int, crop image.Rectangle) *pix.Buffer {
	scale = max(scale, 1)
	everything := crop == image.Rectangle{}
	if scale == 1 && everything {
		return buf
	}
	region := image.Rect(0, 0, buf.W()*scale, buf.H()*scale)
	if !everything {
		region = crop.Intersect(region)
	}
	out := pix.NewBuffer(region.Dx(), region.Dy(), pix.RGB{})
	for y := range region.Dy() {
		sy := (region.Min.Y + y) / scale
		for x := range region.Dx() {
			out.Put(x, y, buf.At((region.Min.X+x)/scale, sy))
		}
	}
	return out
}
