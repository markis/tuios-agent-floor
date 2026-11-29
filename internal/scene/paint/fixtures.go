package paint

import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
)

// queueFixtures is an office's fixtures as the classic paints them: the backdrop
// in roster order, and the rest queued for the y-sort.
func queueFixtures(fixtures []layout.Fixture) ([]layout.Fixture, []drawable) {
	var backdrop []layout.Fixture
	var sorted []drawable
	for i := range fixtures {
		if f := &fixtures[i]; f.Backdrop {
			backdrop = append(backdrop, *f)
		} else {
			sorted = append(sorted, fixtureDrawable(f))
		}
	}
	return backdrop, sorted
}

func fixtureDrawable(f *layout.Fixture) drawable {
	l := underFigures
	if f.Tie == layout.FixtureOver {
		l = overFigures
	}
	return drawable{row: f.SortRow, layer: l, paint: func(ctx *Context, buf *pix.Buffer) { paintFixture(ctx, buf, f) }}
}

// sparedTheWash reports whether the hour's object wash skips a fixture of kind
// k under parts, since it lights itself: the neon sign and the dial do, and a
// sign or a clock face of art does not. Only the background pass can spare one:
// the foreground's wash reaches everything the y-sort paints.
func sparedTheWash(k layout.FixtureKind, parts *world.Parts) bool {
	switch k { //nolint:exhaustive // no other kind lights itself
	case layout.FixtureNeonSign:
		return parts.Sign.Neon != nil
	case layout.FixtureClock:
		return parts.Clock.Dial != nil
	}
	return false
}

// paintFixture paints f as it stands this frame: a desk with what its occupant
// shows on it, the engine's own door, sign and clock as the theme's parts draw
// them, and every other fixture as its catalog piece.
func paintFixture(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
	switch f.Kind { //nolint:exhaustive // every other kind is a catalog piece, drawn by paintPiece
	case layout.FixtureDesk:
		paintDesk(ctx, buf, f)
	case layout.FixtureDoor:
		// The elevator shows the frame of its art its walkers have it at: 0 is shut.
		door := ctx.Pack.Named(ctx.Parts.Door.Elevator.Sprite)
		art.Blit(door.FrameAt(ctx.Door), f.TopLeft().X, f.TopLeft().Y, buf)
	case layout.FixtureNeonSign:
		if s := ctx.Parts.Sign.Sprite; s != nil {
			// A board of art: the board's text is the host's, over it.
			art.Blit(ctx.Pack.Named(s.Sprite).FrameAt(0), f.Visual.X, f.Visual.Y, buf)
			return
		}
		look := neonLookOf(ctx.Lights.NeonLevels, ctx.Theme, ctx.Parts.Sign.Neon)
		paintNeonPanel(buf, f.Visual, ctx.Scene.Room().NeonPanelBorder, look)
	case layout.FixtureClock:
		if h := ctx.Parts.Clock.SpriteHands; h != nil {
			paintArtClock(buf, f.TopLeft(), ctx.Timing.Now, ctx.Theme, ctx.Pack.Named(h.Sprite).FrameAt(0), h)
			return
		}
		paintClock(buf, f.TopLeft(), ctx.Timing.Now, ctx.Theme, ctx.Parts.Clock.Dial)
	default:
		e, ok := ctx.Pack.Furniture(f.Furniture)
		if !ok {
			// It cannot fire: the engine resolves its layouts against the pack it
			// paints with, so every fixture names one of that pack's entries, and a
			// layout naming a piece the pack lacks lays out nothing; the office
			// refuses one as it starts (blueprint.Check).
			panic("paint: a fixture names no catalog piece: \"" + f.Furniture + "\"")
		}
		paintPiece(ctx, buf, e, f)
	}
}

// loopingFrame is the frame of s showing on beat: one each of its own frame
// time, round and round.
func loopingFrame(s *art.Sprite, beat clock.Beat) int {
	step := beat.MS() / uint64(max(s.FrameMS(), 1))
	return wrap(step, len(s.Frames()))
}

// wrap is step wrapped into [0, length).
func wrap(step uint64, length int) int {
	return int(step % uint64(length)) //nolint:gosec // length is above 0, and the rest below it
}

// paintDesk paints a home desk as one piece: its art, what its occupant stands on
// it, what of it stands nearer the viewer, and its lights over all of them, the
// screen its occupant works at last.
func paintDesk(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
	piece, front := art.Desk, f.Facing != art.North
	if !front {
		piece = art.DeskNorth
	}
	// The art's own top row, which the screen's rows count from.
	top := layout.Point{X: f.TopLeft().X, Y: ctx.Pack.DeskArtTop(f.Facing, f.TopLeft().Y)}
	art.Blit(ctx.Pack.Piece(piece).FrameAt(0), top.X, top.Y, buf)
	var props figure.DeskProps
	if f.Desk < len(ctx.Desks) {
		props = ctx.Desks[f.Desk]
	}
	// In the reference's order: the cup, its steam, then the papers; all under the
	// front, which hides what stands behind the monitor.
	furniture := ctx.Parts.Furniture.Recolour
	if props.Cup != nil {
		paintPapers(ctx, buf, []figure.Prop{*props.Cup})
		if props.Steaming {
			paintSteam(buf, props.Cup.At, ctx.Timing.Beat, ctx.Theme.Effects.CoffeeSteam, furniture)
		}
	}
	paintPapers(ctx, buf, props.Papers)
	if front {
		art.Blit(ctx.Pack.Piece(art.DeskFront).FrameAt(0), top.X, top.Y, buf)
	}
	l := ctx.Lights.Desks[f.Desk]
	paintLight(buf, &ctx.Parts.Light, l.Lamp, ctx.Theme.Lighting.DeskLamp)
	room := ctx.Scene.Room()
	paintScreenIdle(buf, room, top, ctx.Theme.Effects.MonitorIdle, l.ScreenIdle)
	if props.Screen != nil {
		paintScreenGlow(buf, room, top, props.Scanline, *props.Screen, ctx.Theme, furniture)
	}
}

// The rows of a back-turned desk's art its monitor's glass spans, from the
// art's top row, both ends included.
const screenGlassRowStart, screenGlassRowEnd = 2, 3

// paintScreenIdle lays a standby tint on the glass of the desk whose art's
// top-left is top, the room's glass columns: a grid of black rectangles reads as
// "everyone went home".
func paintScreenIdle(buf *pix.Buffer, room *art.Room, top layout.Point, tint pix.RGB, strength float32) {
	if strength <= 0 {
		return
	}
	for dx := room.ScreenGlassColStart; dx <= room.ScreenGlassColEnd; dx++ {
		for dy := screenGlassRowStart; dy <= screenGlassRowEnd; dy++ {
			blendPixel(buf, top.X+dx, top.Y+dy, tint, strength)
		}
	}
}

// applianceIdleFrames is how many frames an appliance's art opens with that stand
// still: it shows them idle and loops the rest while busy (pack/lookup.rs:207).
const applianceIdleFrames = 1

// applianceFrame is the frame of s showing on beat: frame 0 when idle or with no
// loop, else its busy loop, one frame each of the art's own frame time
// (pack/lookup.rs:212-219 appliance_frame_index).
func applianceFrame(s *art.Sprite, busy bool, beat clock.Beat) int {
	loop := len(s.Frames()) - applianceIdleFrames
	if !busy || loop <= 0 {
		return 0
	}
	return applianceIdleFrames + wrap(beat.MS()/uint64(max(s.FrameMS(), 1)), loop)
}

// The steam's column from a counter's center, per size: hand-tuned to the art so
// it rises within the coffee machine.
const (
	steamDXLarge = -2
	steamDXSmall = 1
)

// steamSpout is where the steam rises from a pantry counter: off the middle of
// its box, however the fixture is pinned.
func steamSpout(f *layout.Fixture) layout.Point {
	dx := steamDXSmall
	if f.Piece == art.Pantry {
		dx = steamDXLarge
	}
	mid := layout.Point{X: f.Visual.X + f.Visual.W/2, Y: f.Visual.Y + f.Visual.H/2}
	return layout.Point{X: max(mid.X+dx, 0), Y: max(mid.Y-2, 0)}
}

// paintSteam paints the steam rising from a spout, in ink, as the furniture part
// f times it: a puff rises over its cycle, from its spout to gone, holding each
// row of its rise and each side of its wiggle so long; its puffs are in flight
// at once, spaced evenly through the cycle.
func paintSteam(buf *pix.Buffer, spout layout.Point, beat clock.Beat, ink pix.RGB, f *world.RecolourFurniture) {
	// From 1 up (world.Load), so none of them divides by nothing.
	cycleMS, puffs := wholeMS(f.SteamCycleMS), wholeMS(f.SteamPuffs)
	rowMS, wiggleMS := wholeMS(f.SteamRowMS), wholeMS(f.SteamWiggleMS)
	for puff := range puffs {
		phase := (beat.MS() + puff*(cycleMS/puffs)) % cycleMS
		alpha := 1 - float32(phase)/float32(cycleMS)
		if alpha < 0.15 {
			continue
		}
		rise, wiggle := int(phase/rowMS), int(phase/wiggleMS%2) //nolint:gosec // a row of a rise a cycle long, and 0 or 1
		blendPixel(buf, spout.X+wiggle, max(spout.Y-(rise+2), 0), ink, alpha*0.55)
	}
}

// wholeMS is a theme's count of whole milliseconds, or of puffs, which it never
// sets below 0 (world.Load), as a beat counts them.
func wholeMS(v int) uint64 { return uint64(max(v, 0)) }

// blendPixel composites c over the pixel at (x, y) by a.
func blendPixel(buf *pix.Buffer, x, y int, c pix.RGB, a float32) {
	buf.Put(x, y, pix.Blend(buf.At(x, y), c, a))
}
