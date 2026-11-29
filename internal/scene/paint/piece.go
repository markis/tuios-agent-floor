package paint

import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// painter draws a painter-backed piece.
type painter func(ctx *Context, buf *pix.Buffer, f *layout.Fixture)

// painters is every built-in painter, by its catalog name: today's code-drawn
// pieces, each from its box or its anchor.
var painters = map[string]painter{
	"area_rug": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintAreaRug(buf, f.Visual, ctx.Theme) },
	"doormat":  func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { paintDoormat(buf, f.Visual, ctx.Theme) },
	"runner": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintRunner(buf, f.Visual, ctx.Theme, ctx.Parts.Furniture.Recolour)
	},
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
		paintMeetingChair(buf, f.Visual, f.Facing == art.East, ctx.Theme, ctx.Parts.Furniture.Recolour)
	},
	"water_cooler": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintWaterCooler(buf, f.Visual, ctx.Timing.Beat, ctx.Theme, ctx.Parts.Furniture.Recolour)
	},
	"trash_bin": func(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
		paintTrashBin(buf, f.Visual, ctx.Parts.Furniture.Recolour)
	},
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
		over := applianceOverrides(&ctx.Parts.Furniture.Recolour.ApplianceKeys, &ctx.Theme.Appliance)
		frame = s.Recolored(applianceFrame(s, busy, beat), over)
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
		paintSteam(buf, steamSpout(f), beat, ctx.Theme.Effects.CoffeeSteam, ctx.Parts.Furniture.Recolour)
	}
}

// applianceOverrides are the pack keys a corridor appliance's art is drawn in,
// keys's, each with the color of a it takes: the art owns the form, the variant
// the palette. The pack's ramps of these keys are the shading, re-derived by the
// recolor.
func applianceOverrides(keys *world.ApplianceKeys, a *theme.ApplianceColors) map[rune]art.Pixel {
	d, k := a.VendingDrinks, keys.VendingDrinks
	return map[rune]art.Pixel{
		keys.VendingBody:  opaque(a.VendingBody),
		keys.VendingPanel: opaque(a.VendingPanel),
		k[0]:              opaque(d[0]),
		k[1]:              opaque(d[1]),
		k[2]:              opaque(d[2]),
		k[3]:              opaque(d[3]),
		keys.VendingTrim:  opaque(a.VendingTrim),
		keys.VendingDark:  opaque(a.VendingDark),
		keys.PrinterBody:  opaque(a.PrinterBody),
		keys.PrinterTop:   opaque(a.PrinterTop),
		keys.PrinterGlass: opaque(a.PrinterGlass),
		keys.PrinterPaper: opaque(a.PrinterPaper),
		keys.PrinterTray:  opaque(a.PrinterTray),
	}
}

// opaque is c, drawn whole over what is under it.
func opaque(c pix.RGB) art.Pixel { return art.Pixel{C: c, Opaque: true} }
