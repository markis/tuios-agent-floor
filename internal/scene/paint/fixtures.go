package paint

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/figure"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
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

// sparedTheWash reports whether the hour's object wash skips a fixture, since it
// lights itself. Only the background pass can spare one: the foreground's wash
// reaches everything the y-sort paints.
func sparedTheWash(k layout.FixtureKind) bool {
	return k == layout.FixtureNeonSign || k == layout.FixtureClock
}

// paintFixture paints f as it stands this frame, a desk with what its occupant
// shows on it.
func paintFixture(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { //nolint:gocyclo // a case per kind, as the reference's paint_drawable
	th, beat := ctx.Theme, ctx.Timing.Beat
	first := func(p art.Piece) *art.Frame { return ctx.Pack.Piece(p).FrameAt(0) }
	switch f.Kind {
	case layout.FixtureDesk:
		paintDesk(ctx, buf, f)
	case layout.FixtureFilingCabinet, layout.FixtureDeskChair, layout.FixtureWall:
		art.Blit(first(f.Piece), f.TopLeft().X, f.TopLeft().Y, buf)
	case layout.FixtureDoor:
		// The elevator shows the frame its walkers have it at: 0 is shut.
		art.Blit(ctx.Pack.Piece(f.Piece).FrameAt(ctx.Door), f.TopLeft().X, f.TopLeft().Y, buf)
	case layout.FixtureStation:
		paintStation(ctx, buf, f)
	case layout.FixturePlant, layout.FixturePod:
		s := ctx.Pack.Piece(f.Piece)
		blitCentred(s.FrameAt(loopingFrame(s, beat)), f.At, buf)
	case layout.FixtureMeetingTable, layout.FixtureFloorLamp:
		blitCentred(first(f.Piece), f.At, buf)
	case layout.FixtureMeetingSofa:
		// A sofa whose back we see is the sofa's art turned upside down: its backrest
		// is its top rows. The pack's own back view is the other look's.
		if f.FacesAway {
			blitCentredFlipped(first(art.MeetingSofa), f.At, buf)
		} else {
			blitCentred(first(art.MeetingSofa), f.At, buf)
		}
	case layout.FixtureLoungeCouch:
		// Facing the windows, its back to us.
		blitCentredFlipped(first(art.MeetingSofa), f.At, buf)
	case layout.FixtureMeetingRug, layout.FixtureLoungeRug, layout.FixturePantryMat, layout.FixtureIslandMat:
		paintAreaRug(buf, f.Visual, th)
	case layout.FixtureMeetingChair:
		// The backrest is on the side away from the table: a chair facing east
		// stands west of it.
		paintMeetingChair(buf, f.At, f.Facing == art.East, th)
	case layout.FixtureCoatRack:
		paintCoatRack(buf, f.At, th)
	case layout.FixtureDoormat:
		paintDoormat(buf, f.Visual, th)
	case layout.FixtureNoticeBoard:
		paintNoticeBoard(buf, f.Visual, th)
	case layout.FixtureSideTable:
		paintSideTable(buf, f.At, th)
	case layout.FixtureFishTank:
		paintFishTank(buf, f.At, beat, th)
	case layout.FixtureKitchenIsland:
		paintKitchenIsland(buf, f.At, th)
	case layout.FixtureWaterCooler:
		paintWaterCooler(buf, f.Visual, beat, th)
	case layout.FixtureTrashBin:
		paintTrashBin(buf, f.Visual)
	case layout.FixtureRunner:
		paintRunner(buf, f.Visual, th)
	case layout.FixtureNeonSign:
		paintNeonPanel(buf, f.Visual, neonLookOf(ctx.Lights.NeonLevels, th))
	case layout.FixtureClock:
		paintClock(buf, f.TopLeft(), ctx.Timing.Now, th)
	default:
		panic("paint: unknown fixture kind")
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
	if props.Cup != nil {
		paintPapers(ctx, buf, []figure.Prop{*props.Cup})
		if props.Steaming {
			paintSteam(buf, props.Cup.At, ctx.Timing.Beat, ctx.Theme.Effects.CoffeeSteam)
		}
	}
	paintPapers(ctx, buf, props.Papers)
	if front {
		art.Blit(ctx.Pack.Piece(art.DeskFront).FrameAt(0), top.X, top.Y, buf)
	}
	l := ctx.Lights.Desks[f.Desk]
	paintLight(buf, l.Lamp, ctx.Theme.Lighting.DeskLamp)
	paintScreenIdle(buf, top, ctx.Theme.Effects.MonitorIdle, l.ScreenIdle)
	if props.Screen != nil {
		paintScreenGlow(buf, top, props.Scanline, *props.Screen, ctx.Theme)
	}
}

// The rows of a back-turned desk's art its monitor's glass spans, from the
// art's top row, both ends included.
const screenGlassRowStart, screenGlassRowEnd = 2, 3

// paintScreenIdle lays a standby tint on the glass of the desk whose art's
// top-left is top: a grid of black rectangles reads as "everyone went home".
func paintScreenIdle(buf *pix.Buffer, top layout.Point, tint pix.RGB, strength float32) {
	if strength <= 0 {
		return
	}
	for dx := layout.ScreenGlassColStart; dx <= layout.ScreenGlassColEnd; dx++ {
		for dy := screenGlassRowStart; dy <= screenGlassRowEnd; dy++ {
			blendPixel(buf, top.X+dx, top.Y+dy, tint, strength)
		}
	}
}

// paintStation paints a station, an appliance playing its busy loop while someone
// rests at it.
func paintStation(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
	s := ctx.Pack.Piece(f.Piece)
	switch f.Station {
	case layout.StationPantryCounter:
		blitCentred(s.FrameAt(0), f.At, buf)
		// The coffee machine always steams.
		paintSteam(buf, steamSpout(f), ctx.Timing.Beat, ctx.Theme.Effects.CoffeeSteam)
	case layout.StationVendingMachine, layout.StationPrinter:
		busy := f.Waypoint >= 0 && f.Waypoint < len(ctx.Busy) && ctx.Busy[f.Waypoint]
		frame := applianceFrame(s, busy, ctx.Timing.Beat)
		blitCentred(s.Recolored(frame, art.ApplianceOverrides(&ctx.Theme.Appliance)), f.At, buf)
	case layout.StationSnackShelf:
		blitCentred(s.FrameAt(0), f.At, buf)
	default:
		panic("paint: unknown station")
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

// steamSpout is where the steam rises from a pantry counter.
func steamSpout(f *layout.Fixture) layout.Point {
	dx := steamDXSmall
	if f.Piece == art.Pantry {
		dx = steamDXLarge
	}
	return layout.Point{X: max(f.At.X+dx, 0), Y: max(f.At.Y-2, 0)}
}

const (
	// steamCycleMS is one puff's rise, from its spout to gone.
	steamCycleMS = 1800
	// steamPuffs is the puffs in flight at once, spaced evenly through the cycle.
	steamPuffs = 3
	// steamRowMS is how long a puff holds each row of its rise: one Full beat, so
	// it rises evenly.
	steamRowMS = clock.FullTickMS
	// steamWiggleMS is how long it holds each side of its wiggle, in whole beats.
	steamWiggleMS = 2 * clock.FullTickMS
)

// paintSteam paints the steam rising from a spout, in ink.
func paintSteam(buf *pix.Buffer, spout layout.Point, beat clock.Beat, ink pix.RGB) {
	for puff := range uint64(steamPuffs) {
		phase := (beat.MS() + puff*(steamCycleMS/steamPuffs)) % steamCycleMS
		alpha := 1 - float32(phase)/steamCycleMS
		if alpha < 0.15 {
			continue
		}
		rise, wiggle := int(phase/steamRowMS), int(phase/steamWiggleMS%2)
		blendPixel(buf, spout.X+wiggle, max(spout.Y-(rise+2), 0), ink, alpha*0.55)
	}
}

// blendPixel composites c over the pixel at (x, y) by a.
func blendPixel(buf *pix.Buffer, x, y int, c pix.RGB, a float32) {
	buf.Put(x, y, pix.Blend(buf.At(x, y), c, a))
}
