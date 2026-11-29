package paint

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// Every painter the catalog names is built in, and every built-in painter is
// some entry's.
func TestEveryPainterTheCatalogNamesIsBuiltIn(t *testing.T) {
	pack := testPack(t)
	named := map[string]bool{}
	for _, name := range pack.FurnitureNames() {
		e, _ := pack.Furniture(name)
		if e.Painter == "" {
			continue
		}
		named[e.Painter] = true
		if painters[e.Painter] == nil {
			t.Errorf("%s: no built-in painter %q", name, e.Painter)
		}
	}
	for name := range painters {
		if !named[name] {
			t.Errorf("no catalog entry names the painter %q", name)
		}
	}
}

// The painters a pack's catalog may name, which art checks each entry's
// against as the pack loads, are the painters built in here: a theme file
// cannot name one this package lacks.
func TestThePacksListOfPaintersIsThePaintersOwn(t *testing.T) {
	listed := slices.Sorted(slices.Values(art.BuiltinPainters))
	if got := slices.Compact(slices.Clone(listed)); len(got) != len(listed) {
		t.Errorf("art.BuiltinPainters names a painter twice: %v", listed)
	}
	own := slices.Sorted(maps.Keys(painters))
	if !slices.Equal(listed, own) {
		t.Errorf("art.BuiltinPainters is %v; the built-in painters are %v", listed, own)
	}
}

// An entry naming a painter that is not built in panics, naming both.
func TestAPainterNotBuiltInPanicsNamingIt(t *testing.T) {
	defer func() {
		msg := fmt.Sprint(recover())
		for _, want := range []string{"easel", "chalk"} {
			if !strings.Contains(msg, want) {
				t.Errorf("panic %q lacks %q", msg, want)
			}
		}
	}()
	paintPiece(nil, nil, &art.Furniture{Name: "easel", Painter: "chalk"}, &layout.Fixture{})
}

// A fixture names its catalog entry unless the engine owns it: the door, the
// neon sign and the clock.
func TestEveryFixtureButTheEnginesNamesItsPiece(t *testing.T) {
	pack := testPack(t)
	for floor := range 5 {
		s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(226, 150), nil, layout.FloorSeed(floor))
		if !ok {
			t.Fatalf("floor %d must lay out", floor)
		}
		for _, f := range s.Fixtures() {
			engines := f.Kind == layout.FixtureDoor || f.Kind == layout.FixtureNeonSign || f.Kind == layout.FixtureClock
			if engines != (f.Furniture == "") {
				t.Errorf("floor %d: kind %d names the entry %q", floor, f.Kind, f.Furniture)
			}
			if _, ok := pack.Furniture(f.Furniture); f.Furniture != "" && !ok {
				t.Errorf("floor %d: kind %d names %q, which the catalog lacks", floor, f.Kind, f.Furniture)
			}
		}
	}
}

// Every fixture paints as paintFixture painted its kind before the catalog
// drew it, busy appliances and idle ones alike.
func TestAPieceIsDrawnAsItsKindWasDrawn(t *testing.T) {
	met := map[layout.FixtureKind]bool{}
	for _, wh := range [][2]int{{226, 150}, {100, 80}} {
		for floor := range 5 {
			s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(wh[0], wh[1]), nil, layout.FloorSeed(floor))
			if !ok {
				t.Fatalf("%dx%d floor %d must lay out", wh[0], wh[1], floor)
			}
			for _, busy := range []bool{true, false} {
				now := atHour(21).Add(1234 * time.Millisecond)
				if busy {
					now = atHour(9).Add(5678 * time.Millisecond)
				}
				ctx := emptyOffice(t, s, normal(), now, sky.Clear)
				if busy {
					ctx.Busy = slices.Repeat([]bool{true}, len(s.Waypoints))
				}
				for _, f := range s.Fixtures() {
					met[f.Kind] = true
					want := pix.NewBuffer(s.BufW, s.BufH, blank)
					legacyPaintFixture(ctx, want, &f)
					got := pix.NewBuffer(s.BufW, s.BufH, blank)
					paintFixture(ctx, got, &f)
					expectEqual(t, fmt.Sprintf("%dx%d floor %d busy %v kind %d", wh[0], wh[1], floor, busy, f.Kind), got, want)
				}
			}
		}
	}
	for k := layout.FixtureDesk; k <= layout.FixtureClock; k++ {
		if !met[k] {
			t.Errorf("no office places fixture kind %d", k)
		}
	}
}

// legacyPaintFixture is paintFixture as it stood before it drew a piece by its
// catalog entry: a case per kind. Frozen, the oracle the catalog painter is held
// to.
func legacyPaintFixture(ctx *Context, buf *pix.Buffer, f *layout.Fixture) { //nolint:gocyclo // a case per kind, as paintFixture had
	th, beat := ctx.Theme, ctx.Timing.Beat
	first := func(p art.Piece) *art.Frame { return ctx.Pack.Piece(p).FrameAt(0) }
	switch f.Kind { //nolint:exhaustive // frozen before a built floor's FixturePiece, which no roster it draws holds
	case layout.FixtureDesk:
		paintDesk(ctx, buf, f)
	case layout.FixtureFilingCabinet, layout.FixtureDeskChair, layout.FixtureWall:
		art.Blit(first(f.Piece), f.TopLeft().X, f.TopLeft().Y, buf)
	case layout.FixtureDoor:
		// The elevator shows the frame its walkers have it at: 0 is shut.
		art.Blit(ctx.Pack.Piece(f.Piece).FrameAt(ctx.Door), f.TopLeft().X, f.TopLeft().Y, buf)
	case layout.FixtureStation:
		legacyPaintStation(ctx, buf, f)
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
		paintMeetingChair(buf, chairBoxAt(f.At), f.Facing == art.East, th, officeFurniture())
	case layout.FixtureCoatRack:
		paintCoatRack(buf, f.At, th)
	case layout.FixtureDoormat:
		paintDoormat(buf, f.Visual, th)
	case layout.FixtureNoticeBoard:
		paintNoticeBoard(buf, f.Visual, th)
	case layout.FixtureSideTable:
		paintSideTable(buf, f.At, layout.Def(worldtest.Office().Pack, layout.LoungeSideTable).Visual, th)
	case layout.FixtureFishTank:
		paintFishTank(buf, f.At, layout.Def(worldtest.Office().Pack, layout.FishTank).Visual, beat, th)
	case layout.FixtureKitchenIsland:
		paintKitchenIsland(buf, f.At, layout.Def(worldtest.Office().Pack, layout.KitchenIsland).Visual, th)
	case layout.FixtureWaterCooler:
		paintWaterCooler(buf, f.Visual, beat, th, officeFurniture())
	case layout.FixtureTrashBin:
		paintTrashBin(buf, f.Visual, officeFurniture())
	case layout.FixtureRunner:
		paintRunner(buf, f.Visual, th, officeFurniture())
	case layout.FixtureNeonSign:
		paintNeonPanel(buf, f.Visual, ctx.Scene.Room().NeonPanelBorder, neonLookOf(ctx.Lights.NeonLevels, th, officeParts().Sign.Neon))
	case layout.FixtureClock:
		paintClock(buf, f.TopLeft(), ctx.Timing.Now, th, officeParts().Clock.Dial)
	default:
		panic("paint: unknown fixture kind")
	}
}

// legacyPaintStation is paintStation as legacyPaintFixture called it: an
// appliance playing its busy loop while someone rests at it.
func legacyPaintStation(ctx *Context, buf *pix.Buffer, f *layout.Fixture) {
	s := ctx.Pack.Piece(f.Piece)
	switch f.Station {
	case layout.StationPantryCounter:
		blitCentred(s.FrameAt(0), f.At, buf)
		// The coffee machine always steams, from the spout as the frozen
		// steamSpout put it: off At, the counter's center.
		dx := 1
		if f.Piece == art.Pantry {
			dx = -2
		}
		spout := layout.Point{X: max(f.At.X+dx, 0), Y: max(f.At.Y-2, 0)}
		paintSteam(buf, spout, ctx.Timing.Beat, ctx.Theme.Effects.CoffeeSteam, officeFurniture())
	case layout.StationVendingMachine, layout.StationPrinter:
		busy := f.Waypoint >= 0 && f.Waypoint < len(ctx.Busy) && ctx.Busy[f.Waypoint]
		frame := applianceFrame(s, busy, ctx.Timing.Beat)
		blitCentred(s.Recolored(frame, applianceOverrides(&officeFurniture().ApplianceKeys, &ctx.Theme.Appliance)), f.At, buf)
	case layout.StationSnackShelf:
		blitCentred(s.FrameAt(0), f.At, buf)
	default:
		panic("paint: unknown station")
	}
}

// An entry whose sprite names [sprites] art is drawn from that art, pinned by
// its pivot, at the frame its loop trait picks: the study room's candelabra
// and bookcase.
func TestAnEntryIsDrawnFromItsSpritesArt(t *testing.T) {
	pack := testPack(t)
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(100, 80), nil, layout.FloorSeed(0))
	if !ok {
		t.Fatal("no office at 100x80")
	}
	for _, tc := range []struct {
		name  string
		pivot layout.Pivot
	}{{"study_candelabra", layout.PivotCenter}, {"study_bookcase", layout.PivotTopLeft}} {
		e, ok := pack.Furniture(tc.name)
		if !ok || !e.HasSprite {
			t.Fatalf("%s: %+v; want an entry drawn from [sprites]", tc.name, e)
		}
		art0 := pack.Sprite(e.Sprite)
		shown := map[int]bool{}
		for _, ms := range []int{0, 400, 1234, 2500, 3600, 4700} {
			ctx := emptyOffice(t, s, normal(), atHour(10).Add(time.Duration(ms)*time.Millisecond), sky.Clear)
			at := layout.Point{X: 40, Y: 50}
			size := layout.Size{W: e.Visual.X, H: e.Visual.Y}
			f := layout.Fixture{
				Kind: layout.FixturePiece, At: at, Pivot: tc.pivot, Furniture: e.Name,
				Visual: layout.Bounds{X: at.X, Y: at.Y, W: size.W, H: size.H},
			}
			want := pix.NewBuffer(s.BufW, s.BufH, blank)
			index := 0
			if e.Has(art.TraitLoop) {
				index = loopingFrame(art0, ctx.Timing.Beat)
			}
			shown[index] = true
			frame := art0.FrameAt(index)
			if tc.pivot == layout.PivotCenter {
				blitCentred(frame, at, want)
			} else {
				art.Blit(frame, at.X, at.Y, want)
			}
			got := pix.NewBuffer(s.BufW, s.BufH, blank)
			paintPiece(ctx, got, e, &f)
			expectEqual(t, fmt.Sprintf("%s at %d ms", tc.name, ms), got, want)
		}
		if e.Has(art.TraitLoop) && len(shown) < 2 {
			t.Errorf("%s showed only frames %v: want its loop to turn", tc.name, shown)
		}
	}
}
