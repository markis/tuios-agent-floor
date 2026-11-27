package paint

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
)

// Furniture the classic stamps from its box, without pack art.

// paintAreaRug fills rug with a bordered area rug: the meeting and lounge rugs
// and both pantry mats.
func paintAreaRug(buf *pix.Buffer, rug layout.Bounds, th *theme.Theme) {
	f := &th.Furniture
	fill(buf, rug, f.RugTrim)
	fill(buf, inset(rug, 1), f.RugAccent)
	fill(buf, inset(rug, 2), f.RugField)
}

// inset is box with by taken off every side; it fills nothing once by meets in
// the middle.
func inset(box layout.Bounds, by int) layout.Bounds {
	return layout.Bounds{X: box.X + by, Y: box.Y + by, W: box.W - 2*by, H: box.H - 2*by}
}

// centredOn is where a size w by h piece centered on at starts: unclamped, so one
// past the north or west edge is clipped there and not moved.
func centredOn(at layout.Point, size layout.Size) layout.Point {
	return layout.Point{X: at.X - size.W/2, Y: at.Y - size.H/2}
}

// sizeOf is box's size.
func sizeOf(box layout.Bounds) layout.Size { return layout.Size{W: box.W, H: box.H} }

// paintSideTable paints the lounge's side table, size centered on at, a magazine
// stack on top so the silhouette reads as "side table with a book".
func paintSideTable(buf *pix.Buffer, at layout.Point, size layout.Size, th *theme.Theme) {
	f := &th.Furniture
	tl := centredOn(at, size)
	fill(buf, layout.Bounds{X: tl.X, Y: tl.Y, W: size.W, H: size.H - 1}, f.WoodTop)
	fill(buf, layout.Bounds{X: tl.X, Y: tl.Y + size.H - 1, W: size.W, H: 1}, f.WoodTrim)
	fill(buf, layout.Bounds{X: at.X - 1, Y: at.Y - 1, W: 3, H: 1}, f.Magazine)
	fill(buf, layout.Bounds{X: at.X - 1, Y: at.Y, W: 3, H: 1}, f.MagazineTrim)
}

// paintKitchenIsland paints the pantry's counter-height center piece, size
// centered on at.
func paintKitchenIsland(buf *pix.Buffer, at layout.Point, size layout.Size, th *theme.Theme) {
	f := &th.Furniture
	w, h, tl := size.W, size.H, centredOn(at, size)
	put := func(dx, dy int, c pix.RGB) { buf.Put(tl.X+dx, tl.Y+dy, c) }
	for dy := range h {
		for dx := range w {
			// Rows 2 and on are a pixel in on each side, so the countertop overhangs;
			// its far corners are cut.
			if (dx == 0 || dx == w-1) && (dy == 0 || dy >= 2) {
				continue
			}
			switch {
			case dy < 2:
				put(dx, dy, f.WoodTop)
			case dy == h-1:
				put(dx, dy, f.ChairTrim)
			default:
				put(dx, dy, f.WoodTrim)
			}
		}
	}
	// A seam and two handles, so the body reads as cabinetry and not a slab.
	for dy := 2; dy < h-1; dy++ {
		put(w/2, dy, f.ChairTrim)
	}
	put(w/2-2, 3, f.ChairTrim)
	put(w/2+2, 3, f.ChairTrim)
	// Two fruits, and one mug in a third accent so it can't blend into the pair.
	drinks := &th.Appliance.VendingDrinks
	put(3, 0, drinks[0])
	put(4, 0, drinks[1])
	put(w-5, 0, drinks[2])
}

// paintNoticeBoard fills board with a notice board.
func paintNoticeBoard(buf *pix.Buffer, board layout.Bounds, th *theme.Theme) {
	fill(buf, board, th.Office.RoomWallTrimDark)
	fill(buf, inset(board, 1), th.Furniture.RugAccent)
}

// paintDoormat fills mat with a doormat.
func paintDoormat(buf *pix.Buffer, mat layout.Bounds, th *theme.Theme) {
	fill(buf, mat, th.Furniture.RugTrim)
	fill(buf, inset(mat, 1), th.Furniture.RugField)
}

const (
	// coolerBottleRows is the water cooler's bottle, over its body.
	coolerBottleRows = 3
	// glugStepMS is how long the bubble holds each row it climbs the bottle by.
	glugStepMS = 3 * clock.FullTickMS
	// glugCycleMS is how often one climbs, over the first steps of the cycle.
	glugCycleMS = 5 * glugStepMS
	glugSteps   = 2
)

// paintWaterCooler fills cooler with a water cooler: a bubble climbs its bottle
// each cycle.
func paintWaterCooler(buf *pix.Buffer, cooler layout.Bounds, beat clock.Beat, th *theme.Theme) {
	fill(buf, cooler, th.Office.BuildingLight)
	bottle := cooler
	bottle.H = min(coolerBottleRows, cooler.H)
	fill(buf, bottle, art.CoolerWater)
	if step := beat.MS() % glugCycleMS / glugStepMS; step < glugSteps {
		buf.Put(cooler.X+1, cooler.Y+1-int(step), th.Furniture.TankWaterLine)
	}
}

// The trash bin's colors are neutral grays on purpose, whatever the theme.
var (
	binOuter = pix.RGB{R: 70, G: 70, B: 78}
	binRim   = pix.RGB{R: 100, G: 100, B: 108}
	bagLiner = pix.RGB{R: 200, G: 200, B: 210}
	bagFill  = pix.RGB{R: 160, G: 160, B: 170}
)

// paintTrashBin fills bin with a trash bin: its rim and liner, the bag's fill
// showing a row down, then its body.
func paintTrashBin(buf *pix.Buffer, bin layout.Bounds) {
	row := func(dy int) layout.Bounds { return layout.Bounds{X: bin.X, Y: bin.Y + dy, W: bin.W, H: 1} }
	within := func(b layout.Bounds) layout.Bounds { b.X, b.W = b.X+1, b.W-2; return b }
	fill(buf, bin, binOuter)
	fill(buf, row(0), binRim)
	fill(buf, within(row(0)), bagLiner)
	fill(buf, within(row(1)), bagFill)
}

const (
	// How long a fish holds each column of its patrol: the two steps and the
	// second's head start differ, so the pair never mirrors in lockstep.
	fishStepMS        = 3 * clock.FullTickMS
	fishAltStepMS     = 4 * clock.FullTickMS
	fishAltPhaseSteps = 7
	// bubbleRiseStepMS is how long the bubble holds each row of its rise.
	bubbleRiseStepMS = 2 * clock.FullTickMS
	fishW            = 3
)

// paintFishTank paints the aquarium on its low cabinet, size centered on at: two
// fish patrol opposite lanes, a bubble rises, and a sprig of weed stands in front
// of them.
func paintFishTank(buf *pix.Buffer, at layout.Point, size layout.Size, beat clock.Beat, th *theme.Theme) {
	f, frame := &th.Furniture, th.Office.RoomWallTrimDark
	w, h := size.W, size.H
	tl := layout.AnchoredTopLeft(layout.PivotCenter, at, w, h)
	put := func(dx, dy int, c pix.RGB) { buf.Put(tl.X+dx, tl.Y+dy, c) }
	row := func(dy int, c pix.RGB) { fill(buf, layout.Bounds{X: tl.X, Y: tl.Y + dy, W: w, H: 1}, c) }
	row(0, frame)
	row(h-3, frame)
	for dy := 1; dy <= h-4; dy++ {
		put(0, dy, frame)
		put(w-1, dy, frame)
		for dx := 1; dx < w-1; dx++ {
			switch {
			case dy == 1:
				put(dx, dy, f.TankWaterLine)
			case dy < h-4:
				put(dx, dy, f.TankWater)
			case dx%2 == 0: // the gravel
				put(dx, dy, f.WoodTrim)
			default:
				put(dx, dy, f.WoodTop)
			}
		}
	}
	row(h-2, f.WoodTop)
	put(w/2, h-2, f.WoodTrim)
	row(h-1, f.WoodTrim)

	// A triangle wave over the columns a fish may start at, a lane each.
	ms, span := beat.MS(), w-2-fishW
	fish := func(lane int, c pix.RGB, stepMS, phase uint64) {
		step := wrap(ms/stepMS+phase, 2*span)
		start := 1 + min(step, 2*span-step)
		fill(buf, layout.Bounds{X: tl.X + start, Y: tl.Y + lane, W: fishW, H: 1}, c)
	}
	fish(3, f.TankFish, fishStepMS, 0)
	fish(5, f.TankFishAlt, fishAltStepMS, fishAltPhaseSteps)
	put(w-3, h-5-wrap(ms/bubbleRiseStepMS, h-6), f.TankWaterLine)
	for _, p := range [][2]int{{2, 5}, {2, 6}, {2, 7}, {3, 6}} {
		put(p[0], p[1], f.TankPlant)
	}
}

// The meeting chairs are upholstered as the sofas they flank, whose art no theme
// recolors: copies of the pack's colors for it, pinned by a test.
var (
	meetingFabric    = pix.RGB{R: 0x4f, G: 0x6d, B: 0x77}
	meetingFabricLit = pix.RGB{R: 0x6a, G: 0x8e, B: 0x98}
)

// paintMeetingChair paints a head-of-table meeting chair. Its backrest is on the
// outer side, so it carries the sitter's orientation even when empty. box is the
// chair's own box.
func paintMeetingChair(buf *pix.Buffer, box layout.Bounds, backWest bool, th *theme.Theme) {
	size, tl := box, layout.Point{X: box.X, Y: box.Y}
	trim := th.Furniture.ChairTrim
	part := func(dx, dy, w, h int, c pix.RGB) {
		fill(buf, layout.Bounds{X: tl.X + dx, Y: tl.Y + dy, W: w, H: h}, c)
	}
	back := size.W - 1
	if backWest {
		back = 0
	}
	part(back, 0, 1, 5, trim)
	part(1, 1, size.W-2, 1, meetingFabricLit)
	part(1, 2, size.W-2, 3, meetingFabric)
	part(1, 5, 1, 2, trim)
	part(size.W-2, 5, 1, 2, trim)
}

// paintCoatRack paints a meeting room's coat rack, its pole's top at pole: three
// coats on alternating hooks.
func paintCoatRack(buf *pix.Buffer, pole layout.Point, th *theme.Theme) {
	f := &th.Furniture
	fill(buf, layout.Bounds{X: pole.X, Y: pole.Y, W: 1, H: layout.CoatRackBaseDY + 1}, f.WoodTrim)
	fill(buf, layout.Bounds{X: max(pole.X-1, 0), Y: pole.Y + layout.CoatRackBaseDY, W: 3, H: 1}, f.WoodTop)
	for i, coat := range th.Appliance.Coats {
		x := pole.X + layout.CoatHookDX
		if i%2 == 0 {
			x = pole.X - (layout.CoatHookDX + layout.CoatW - 1)
		}
		fill(buf, layout.Bounds{X: x, Y: pole.Y + 1 + 2*i, W: layout.CoatW, H: 2}, coat)
	}
}
