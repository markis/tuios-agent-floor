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
		paintSideTable(buf, f.At, ctx.Theme)
	},
	"kitchen_island": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintKitchenIsland(buf, f.At, ctx.Theme)
	},
	"fish_tank": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintFishTank(buf, f.At, ctx.Timing.Beat, ctx.Theme)
	},
	// The backrest is on the side away from the table: a chair facing east
	// stands west of it.
	"meeting_chair": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintMeetingChair(buf, f.At, f.Facing == art.East, ctx.Theme)
	},
	"water_cooler": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintWaterCooler(buf, f.Visual, ctx.Timing.Beat, ctx.Theme)
	},
	"trash_bin":    func(_ *Context, buf *pix.Buffer, f *layout.Fixture) { paintTrashBin(buf, f.Visual) },
	"coat_rack":    func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintCoatRack(buf, f.At, ctx.Theme) },
	"notice_board": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintNoticeBoard(buf, f.Visual, ctx.Theme) },
}

// pieceNamed is every piece by its [animations] name, the name a catalog
// entry's sprite gives.
var pieceNamed = func() map[string]art.Piece {
	m := make(map[string]art.Piece, art.PieceCount)
	for p := range art.PieceCount {
		m[p.Name()] = p
	}
	return m
}()

// paintPiece draws f, a fixture of catalog entry e, by e's art and traits: its
// painter, or else its sprite (f.Piece where e names none) at the frame its
// traits pick, pinned by f.Pivot and flipped where f.Flipped, then its steam.
func paintPiece(ctx *Context, buf *pix.Buffer, e *art.Furniture, f *layout.Fixture) {
	if e.Painter != "" {
		painters[e.Painter](ctx, buf, f)
		return
	}
	p := f.Piece
	if e.Sprite != "" {
		named, ok := pieceNamed[e.Sprite]
		if !ok {
			panic("paint: " + e.Name + "'s sprite " + e.Sprite + " is no piece")
		}
		p = named
	}
	s, beat := ctx.Pack.Piece(p), ctx.Timing.Beat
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
