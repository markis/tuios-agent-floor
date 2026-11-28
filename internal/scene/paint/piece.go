package paint

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
)

// painter draws a painter-backed piece.
type painter func(ctx *Context, buf *pix.Buffer, f *layout.Fixture)

// painters is every built-in painter, by its catalog name: today's code-drawn
// pieces, each from its box or its anchor.
var painters = map[string]painter{
	"area_rug": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintAreaRug(buf, f.Visual, ctx.Theme) },
	"doormat":  func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintDoormat(buf, f.Visual, ctx.Theme) },
	"runner":   func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintRunner(buf, f.Visual, ctx.Theme) },
	"side_table": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintSideTable(buf, f.At, sizeOf(f.Visual), ctx.Theme)
	},
	"kitchen_island": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintKitchenIsland(buf, f.At, sizeOf(f.Visual), ctx.Theme)
	},
	"fish_tank": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintFishTank(buf, f.At, sizeOf(f.Visual), ctx.Timing.Beat, ctx.Theme)
	},
	// The backrest is on the side away from the table: a chair facing east
	// stands west of it.
	"meeting_chair": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintMeetingChair(buf, f.Visual, f.Facing == art.East, ctx.Theme)
	},
	"water_cooler": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintWaterCooler(buf, f.Visual, ctx.Timing.Beat, ctx.Theme)
	},
	"trash_bin": func(_ *Context, buf *pix.Buffer, f *layout.Fixture) { paintTrashBin(buf, f.Visual) },
	// Its pole tops the middle of its box, however the fixture is pinned.
	"coat_rack": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintCoatRack(buf, layout.Point{X: f.Visual.X + f.Visual.W/2, Y: f.Visual.Y}, ctx.Theme)
	},
	"notice_board": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintNoticeBoard(buf, f.Visual, ctx.Theme) },
}

// paintPiece draws f, a fixture of catalog entry e, by e's art and traits: its
// painter, or else the piece or the [sprites] art its sprite names (f.Piece
// where it names none) at the frame its traits pick, pinned by f.Pivot and
// flipped where f.Flipped, then its steam.
func paintPiece(ctx *Context, buf *pix.Buffer, e *art.Furniture, f *layout.Fixture) {
	if e.Painter != "" {
		paint, ok := painters[e.Painter]
		if !ok {
			panic("paint: the catalog entry \"" + e.Name + "\" names no built-in painter: \"" + e.Painter + "\"")
		}
		paint(ctx, buf, f)
		return
	}
	p := f.Piece
	if e.HasPiece {
		p = e.Piece
	}
	s, beat := ctx.Pack.Piece(p), ctx.Timing.Beat
	if e.HasSprite {
		s = ctx.Pack.Sprite(e.Sprite)
	}
	var frame *art.Frame
	switch {
	case e.Has(art.TraitBusy):
		busy := f.Waypoint >= 0 && f.Waypoint < len(ctx.Busy) && ctx.Busy[f.Waypoint]
		frame = s.Recolored(applianceFrame(s, busy, beat), art.ApplianceOverrides(&ctx.Theme.Appliance))
	case e.Has(art.TraitLoop):
		frame = s.FrameAt(loopingFrame(s, beat))
	default:
		frame = s.FrameAt(0)
	}
	switch {
	case f.Flipped:
		blitCentredFlipped(frame, f.At, buf)
	case f.Pivot == layout.PivotCenter:
		blitCentred(frame, f.At, buf)
	default:
		art.Blit(frame, f.TopLeft().X, f.TopLeft().Y, buf)
	}
	if e.Has(art.TraitSteam) {
		paintSteam(buf, steamSpout(f), beat, ctx.Theme.Effects.CoffeeSteam)
	}
}
