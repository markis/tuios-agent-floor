package paint

import (
	"fmt"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// Ports of S/pixel_painter/drawable.rs, the painters' halves of what stands on a
// desk: the papers and the screen.

const (
	// stackW is the 1x tower's width, and stackRowsPerTier its rows a tier.
	stackW           = 3
	stackRowsPerTier = 2
	// sheetFallRows is how far over the tower a sheet starts.
	sheetFallRows = 6
)

// propsNow is an instant a sheet can be in the air at.
var propsNow = atMS(1_000_000)

// fallenAt is the first ms of its fall a sheet has fallen that many rows by.
func fallenAt(tb testing.TB, rows int) time.Duration {
	tb.Helper()
	for ms := range 550 {
		if 6*ms*ms/(550*550) == rows {
			return time.Duration(ms) * time.Millisecond
		}
	}
	tb.Fatalf("a sheet never stands %d rows fallen", rows)
	return 0
}

// deskShowing is a context for painting the desk at p, facing f, on a blank
// buffer with no light: its occupant's tokens reach tier, and the sheet of their
// last reading has fallen as far as fallen says, or is in no air for nil. With
// typing, the occupant is at work.
func deskShowing(tb testing.TB, p layout.Point, f art.Facing, tier int, fallen *int, typing bool) (*Context, *layout.Fixture) {
	tb.Helper()
	ctx := alone(tb, normal(), propsNow.UnixMilli(), deskLights(tb, p, f, 0))
	desk := &layout.Scene{HomeDesks: []layout.HomeDesk{{At: p, Facing: f}}, Inner: layout.Bounds{W: 4000, H: 4000}}
	ctx.Scene = desk.WithPack(worldtest.Office().Pack)
	state := agent.IdleActivity()
	if typing {
		state = editing()
	}
	s := sitter("occupant", 0, state, propsNow.Add(-time.Minute))
	s.TokensUsed = tierTokens[tier]
	if fallen != nil {
		s.LastUsage = &agent.UsageObservation{Delta: 1 << 20, SeenAt: propsNow.Add(-fallenAt(tb, *fallen))}
	}
	return withAgents(ctx, s), deskAt(p, f)
}

// paintedDesk is the desk of deskShowing alone on a blank buffer.
func paintedDesk(tb testing.TB, p layout.Point, f art.Facing, tier int, fallen *int, typing bool) *pix.Buffer {
	tb.Helper()
	ctx, desk := deskShowing(tb, p, f, tier, fallen, typing)
	buf := pix.NewBuffer(120, 80, blank)
	paintFixture(ctx, buf, desk)
	return buf
}

func paperPixels(buf *pix.Buffer) int {
	n := 0
	for _, c := range buf.Pix() {
		if c == normal().Furniture.Paper || c == normal().Furniture.PaperShade {
			n++
		}
	}
	return n
}

// towerBase is the west column and the base row of the tower on the south desk
// at p.
func towerBase(tb testing.TB, p layout.Point) layout.Point {
	tb.Helper()
	pack := testPack(tb)
	mark := pack.DeskMark(art.South, "tower")
	return layout.Point{X: p.X + mark.X, Y: pack.DeskArtTop(art.South, p.Y) + mark.Y}
}

var deskP = layout.Point{X: 40, Y: 30}

func TestTierZeroDeskPaintsNoPaper(t *testing.T) {
	if n := paperPixels(paintedDesk(t, deskP, art.South, 0, nil, false)); n != 0 {
		t.Errorf("%d paper pixels", n)
	}
	// nor a sheet in the air: a big early reading can drop one before the tokens
	// reach the first tier
	if n := paperPixels(paintedDesk(t, deskP, art.South, 0, new(2), false)); n != 0 {
		t.Errorf("%d paper pixels with a sheet falling", n)
	}
}

// What stands behind the monitor hides under the desk's front, what stands before
// it stands beside it: its cells paint as the bare desk's at every tier.
func TestNoPropCoversTheMonitorInTheClassic(t *testing.T) {
	pack := testPack(t)
	for _, f := range []art.Facing{art.North, art.South} {
		piece := art.Desk
		if f == art.North {
			piece = art.DeskNorth
		}
		top := pack.DeskArtTop(f, deskP.Y)
		var monitor []layout.Point
		for _, key := range []rune{'M', '3', '4', 'j', 'J'} {
			sentinel := map[rune]art.Pixel{key: {C: pix.RGB{R: 1, G: 2, B: 3}, Opaque: true}}
			own, keyed := pack.Piece(piece).FrameAt(0), pack.Piece(piece).Recolored(0, sentinel)
			for i, px := range keyed.Cells() {
				if px != own.Cells()[i] {
					monitor = append(monitor, layout.Point{X: deskP.X + i%own.W(), Y: top + i/own.W()})
				}
			}
		}
		if len(monitor) == 0 {
			t.Fatalf("%s draws no monitor", piece.Name())
		}
		bare := paintedDesk(t, deskP, f, 0, nil, false)
		for tier := range tierTokens {
			buf := paintedDesk(t, deskP, f, tier, nil, false)
			for _, m := range monitor {
				if buf.At(m.X, m.Y) != bare.At(m.X, m.Y) {
					t.Errorf("%s, tier %d: a prop covers the monitor at %v", piece.Name(), tier, m)
				}
			}
		}
	}
}

// A sheet that would fall from above the canvas's top is not drawn: a desk at
// the top of the buffer paints its tower as it would without one.
func TestASheetAboveTheCanvasIsNotDrawn(t *testing.T) {
	top := layout.Point{X: 40, Y: 1}
	falling, still := paintedDesk(t, top, art.South, 1, new(1), false), paintedDesk(t, top, art.South, 1, nil, false)
	if paperPixels(falling) != paperPixels(still) || paperPixels(still) == 0 {
		t.Errorf("%d paper pixels with the sheet, %d without", paperPixels(falling), paperPixels(still))
	}
}

func TestTokenStackGrowsTwoPxPerTierWithAT3Teeter(t *testing.T) {
	paper, shade := normal().Furniture.Paper, normal().Furniture.PaperShade
	base := towerBase(t, deskP)
	var counts []int
	for tier := 1; tier <= 3; tier++ {
		buf := paintedDesk(t, deskP, art.South, tier, nil, false)
		counts = append(counts, paperPixels(buf))
		for dx := range stackW {
			if got := buf.At(base.X+dx, base.Y); got != paper {
				t.Errorf("tier %d: the base row's column %d is %v", tier, dx, got)
			}
		}
		topY := base.Y - (tier*stackRowsPerTier - 1)
		if above := buf.At(base.X, topY-1); above == paper || above == shade {
			t.Errorf("tier %d must top out at %d", tier, topY)
		}
	}
	if counts[0] >= counts[1] || counts[1] >= counts[2] {
		t.Errorf("paper pixels by tier %v", counts)
	}
	buf := paintedDesk(t, deskP, art.South, 3, nil, false)
	if over := buf.At(base.X+stackW, base.Y-(3*stackRowsPerTier-1)); over != paper && over != shade {
		t.Errorf("the third tier's top sheet must overhang a column east, got %v", over)
	}
}

func TestFallingSheetPaintsAboveTheStackAndLandsSilently(t *testing.T) {
	paper, shade := normal().Furniture.Paper, normal().Furniture.PaperShade
	base := towerBase(t, deskP)
	stackTop := base.Y - (stackRowsPerTier - 1)
	buf := paintedDesk(t, deskP, art.South, 1, new(2), false)
	if got := buf.At(base.X, stackTop-(sheetFallRows-2)); got != paper {
		t.Errorf("the sheet two rows into its fall is %v", got)
	}
	ctx, desk := deskShowing(t, deskP, art.South, 1, nil, false)
	ctx.Agents.Agents[agent.FromParts("claude-code", "occupant")].LastUsage = &agent.UsageObservation{
		Delta: 1 << 20, SeenAt: propsNow.Add(-550 * time.Millisecond),
	}
	landed := pix.NewBuffer(120, 80, blank)
	paintFixture(withAgents(ctx, ctx.Agents.Sorted()...), landed, desk)
	for y := range stackTop {
		for dx := range stackW {
			if c := landed.At(base.X+dx, y); c == paper || c == shade {
				t.Fatalf("a landed sheet lingers at (%d,%d)", dx, y)
			}
		}
	}
}

func TestADeskAndItsCabinetPaintButNoPerDeskBin(t *testing.T) {
	for p := range art.PieceCount {
		if p.Name() == "trash_bin" {
			t.Error("the pack has a per-desk bin")
		}
	}
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(160, 120), nil, 0)
	if !ok {
		t.Fatal("160x120 lays out no office")
	}
	ctx := emptyOffice(t, s, normal(), atHour(10), sky.Clear)
	buf := pix.NewBuffer(s.BufW, s.BufH, blank)
	var cabinet *layout.Fixture
	fixtures := s.Fixtures()
	for i := range fixtures {
		if f := &fixtures[i]; f.Desk == 0 && (f.Kind == layout.FixtureFilingCabinet || f.Kind == layout.FixtureDesk) {
			paintFixture(ctx, buf, f)
			if f.Kind == layout.FixtureFilingCabinet {
				cabinet = f
			}
		}
	}
	if cabinet == nil {
		t.Fatal("desk 0 stands no cabinet")
	}
	if _, ok := paintedBox(cropped(buf, cabinet.Visual), blank); !ok {
		t.Error("the filing cabinet paints nothing west of the desk")
	}
	// the removed bin's chrome gray
	binGray := pix.RGB{R: 0xa8, G: 0xa8, B: 0xb0}
	desk := s.HomeDesks[0].At
	for dy := range 4 {
		for dx := range 3 {
			if buf.At(desk.X+officeRoom().DeskW+dx, desk.Y+4+dy) == binGray {
				t.Errorf("a bin's pixel at the old east-edge cell (%d,%d)", dx, dy)
			}
		}
	}
}

// cropped is box of buf.
func cropped(buf *pix.Buffer, box layout.Bounds) *pix.Buffer {
	out := pix.NewBuffer(box.W, box.H, blank)
	for y := range box.H {
		for x := range box.W {
			out.Put(x, y, buf.At(box.X+x, box.Y+y))
		}
	}
	return out
}

// The screen of a back-turned desk lights in the work's hue as the reference
// draws it: its casing and chin a tinted lit frame, the glass's upper row
// brighter than its lower, and a scanline over both, all over its standby tint.
func TestALitScreenIsDrawnAsTheReferencesIs(t *testing.T) {
	th := normal()
	tint := th.ToolGlow.Edit
	frameLit, bright, line := th.Effects.MonitorFrameLit.Mix(tint, 0.35), tint.Mix(white, 0.4), tint.Mix(white, 0.7)
	for scan := range 6 {
		ctx, desk := deskShowing(t, deskP, art.North, 0, nil, true)
		ctx.Desks[0].Scanline = scan
		ctx.Lights = *deskLights(t, deskP, art.North, 1)
		buf := pix.NewBuffer(120, 80, blank)
		paintFixture(ctx, buf, desk)
		top := testPack(t).DeskArtTop(art.North, deskP.Y)
		for dy := range 5 {
			for dx := 3; dx <= 10; dx++ {
				var want pix.RGB
				switch {
				case dy <= 1:
					want = frameLit
				case dx < 4 || dx > 9:
					continue
				case dy == 4:
					want = frameLit
				case dx == 4+scan:
					want = line
				case dy == 2:
					want = bright
				default:
					want = tint
				}
				if got := buf.At(deskP.X+dx, top+dy); got != want {
					t.Errorf("scanline %d: (%d,%d) is %v, want %v", scan, dx, dy, got, want)
				}
			}
		}
	}
}

// The painters' half of a_desk_screen_glows_only_for_a_seated_tool_user_facing_north:
// the screen we see lights for its typist, and one that shows us its back is the
// same whatever its occupant does.
func TestADeskScreenGlowsOnlyForASeatedToolUserFacingNorth(t *testing.T) {
	for _, f := range []art.Facing{art.North, art.South} {
		at, rest := paintedDesk(t, deskP, f, 0, nil, true), paintedDesk(t, deskP, f, 0, nil, false)
		differ := 0
		for i, c := range at.Pix() {
			if c != rest.Pix()[i] {
				differ++
			}
		}
		if want := f == art.North; (differ > 0) != want {
			t.Errorf("facing %d: %d pixels differ for a typist", f, differ)
		}
	}
}

// Every desk of an office shows its own occupant's papers and screen.
func TestEveryDeskPaintsItsOwnProps(t *testing.T) {
	s := office(t, 168, 116)
	ctx := busyOffice(t, s, normal(), atHour(23))
	fixtures := s.Fixtures()
	shown := 0
	for i := range fixtures {
		f := &fixtures[i]
		if f.Kind != layout.FixtureDesk {
			continue
		}
		with := pix.NewBuffer(s.BufW, s.BufH, blank)
		paintFixture(ctx, with, f)
		alone := *ctx
		alone.Desks, alone.Lights.Desks = ctx.Desks[f.Desk:f.Desk+1], ctx.Lights.Desks[f.Desk:f.Desk+1]
		only := *f
		only.Desk = 0
		want := pix.NewBuffer(s.BufW, s.BufH, blank)
		paintFixture(&alone, want, &only)
		expectEqual(t, fmt.Sprintf("desk %d", f.Desk), with, want)
		if d := ctx.Desks[f.Desk]; len(d.Papers) > 0 || d.Screen != nil {
			shown++
		}
	}
	if shown < 4 {
		t.Errorf("%d desks show anything", shown)
	}
}
