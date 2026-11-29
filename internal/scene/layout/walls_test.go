package layout

import (
	"slices"
	"sync"
	"testing"

	"tuios-agent-floor/internal/scene/world/worldtest"
)

// censusSizes spans the layout's sizes: the least one, a spread of window-grid
// widths and a few that place a lounge and an island (layout/roster/tests.rs).
// A function, so the least size is solved from the pack when a test asks, not
// as the test binary starts.
var censusSizes = sync.OnceValue(func() []Size {
	return []Size{
		{minLayoutW(worldtest.Office().Pack), minLayoutH(worldtest.Office().Pack)},
		{minLayoutW(worldtest.Office().Pack), 80},
		{96, 60},
		{120, 72},
		{140, 80},
		{160, 96},
		{192, 108},
		{200, 120},
		{240, 135},
		{240, 144},
		{320, 180},
		{160, 192},
		{176, 99},
		{208, 176},
		{231, 130},
	}
})

func horizontal(y, x0, x1 int) WallSegment { return WallSegment{Horizontal, y, x0, x1} }
func vertical(x, y0, y1 int) WallSegment   { return WallSegment{Vertical, x, y0, y1} }

func TestStitchVerticalWallConnectsEachJoint(t *testing.T) {
	topMargin := 48
	topWallH := topMargin - 4
	hY := 90
	hRows := []int{hY}

	if top := stitchVerticalWall(topMargin, 70, topMargin, topWallH, hRows).Start; top != topWallH {
		t.Errorf("top segment should connect up to the window band: %d", top)
	}
	if bot := stitchVerticalWall(60, hY, topMargin, topWallH, hRows).End; bot != hY+(WallThickH-1) {
		t.Errorf("bottom should fill the corner: %d", bot)
	}
	if top := stitchVerticalWall(hY+6, 120, topMargin, topWallH, hRows).Start; top != hY {
		t.Errorf("lower segment should bridge up to the cross wall: %d", top)
	}
	if run := stitchVerticalWall(hY+20, 130, topMargin, topWallH, hRows); run != (Span{hY + 20, 130}) {
		t.Errorf("distant segment must not bridge: %d..%d", run.Start, run.End)
	}
	if run := stitchVerticalWall(60, 80, topMargin, topWallH, nil); run != (Span{60, 80}) {
		t.Errorf("no joints, unchanged: %d..%d", run.Start, run.End)
	}
}

func TestVerticalWallTopRaiseLandsOnTheBandRow(t *testing.T) {
	topMargin := 48
	topWallH := topMargin - WallBandToTopMargin
	if raise := stitchVerticalWall(topMargin, 90, topMargin, topWallH, nil).Start; raise != WallBandH(officeRoom(), topMargin) {
		t.Errorf("the stitch must raise a band-rooted vertical wall top to the band row: %d", raise)
	}
}

// besideTopMargin is the top margin footprintBeside's walls stand under.
const besideTopMargin = 20

// footprintBeside is seg's mask footprint beside others, the walls it can
// stitch to.
func footprintBeside(seg WallSegment, others []WallSegment) Rect {
	pieces := wallPieces(officeRoom(), append(slices.Clone(others), seg), nil, besideTopMargin)
	return pieces[len(pieces)-1].footprint()
}

func TestVerticalWallFreeTerminusReservesANorthWalkBehindCap(t *testing.T) {
	got := footprintBeside(vertical(56, 60, 100), nil)
	want := Rect{Point{56, 60 + wallTopOverhangPx}, Size{WallThickV, 100 - 60 + 1 - wallTopOverhangPx}}
	if got != want {
		t.Errorf("got %v, want %v: north cap trimmed, south-anchored, no west bleed", got, want)
	}
}

func TestVerticalWallOnTheWindowBandIsFullHeightAndPlugged(t *testing.T) {
	topMargin := besideTopMargin
	got := footprintBeside(vertical(56, topMargin, 80), nil)
	band := topMargin - WallBandToTopMargin
	if want := (Rect{Point{56, band}, Size{WallThickV, 80 - band + 1}}); got != want {
		t.Errorf("got %v, want %v: plugged up to the band, no north trim", got, want)
	}
}

func TestVerticalWallBelowACrossingWallDropsItsNorthCap(t *testing.T) {
	hwall := horizontal(50, 40, 56)
	// Trimmed lower segment: starts WallThickH below the H wall's row.
	vseg := vertical(56, 50+WallThickH, 100)
	if got := footprintBeside(vseg, []WallSegment{hwall}).TL.Y; got != 50 {
		t.Errorf("north end abuts the H wall: no cap, blocked top bridged onto its row, got %d", got)
	}
	if got, want := footprintBeside(vseg, nil).TL.Y, 50+WallThickH+wallTopOverhangPx; got != want {
		t.Errorf("a free north terminus still reserves the walk-behind cap: %d, want %d", got, want)
	}
}

func TestVerticalWallMeetingAHorizontalAtItsBottomExtendsToFillTheCorner(t *testing.T) {
	vseg := vertical(56, 40, 80)
	south := func(r Rect) int { return r.TL.Y + r.Size.H - 1 }
	// The segment's end (80) sits on the crossing H wall's row: the bottom stitch fires.
	if got, want := south(footprintBeside(vseg, []WallSegment{horizontal(80, 40, 56)})), 80+(WallThickH-1); got != want {
		t.Errorf("south edge %d, want %d to fill the inside corner", got, want)
	}
	if got := south(footprintBeside(vseg, nil)); got != 80 {
		t.Errorf("no crossing wall at the bottom: footprint ends at the segment's end, got %d", got)
	}
}

func TestHorizontalWallRectIsFullFaceUnchanged(t *testing.T) {
	got := footprintBeside(horizontal(50, 20, 60), nil)
	if want := (Rect{Point{20, 50}, Size{60 - 20 + 1, WallThickH}}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func bareRoom(y, w, h int) MeetingRoom { return MeetingRoom{Bounds: Bounds{0, y, w, h}} }

// runsOf is the runs of walls on an axis, as their two ends.
func runsOf(walls []WallSegment, axis Axis) [][2]int {
	var out [][2]int
	for _, w := range walls {
		if w.Axis == axis {
			out = append(out, [2]int{w.Start, w.End})
		}
	}
	return out
}

func TestDenseSharedWallResolvesOnceAndSolid(t *testing.T) {
	walls, _ := deriveRoomWalls([]MeetingRoom{bareRoom(20, 40, 30), bareRoom(50, 40, 30)}, nil)
	h := runsOf(walls, Horizontal)
	if len(h) != 1 || h[0] != [2]int{0, 40} {
		t.Errorf("one horizontal wall, solid across the full span: %v", h)
	}
}

func TestPantryDoorSurvivesAndEveryEnclosedRoomHasADoor(t *testing.T) {
	walls, doorways := deriveRoomWalls([]MeetingRoom{bareRoom(20, 40, 30)}, &Bounds{0, 50, 40, 30})
	h := runsOf(walls, Horizontal)
	if len(h) != 2 {
		t.Fatalf("the 60%% door splits the shared wall: %v", h)
	}
	center := Pct(40, 60)
	if h[0][1] != center-doorGap/2 || h[1][0] != center+doorGap/2 {
		t.Errorf("gap %d..%d about %d", h[0][1], h[1][0], center)
	}
	v := runsOf(walls, Vertical)
	if len(v) != 2 || v[0][1] >= v[1][0] {
		t.Fatalf("east wall split by the centered door, never sealed: %v", v)
	}
	if len(doorways) != 2 {
		t.Fatalf("one doorway per cut opening: %v", doorways)
	}
	for _, d := range doorways {
		if d.Start.X == d.End.X {
			if d.Start.Y != v[0][1] || d.End.Y != v[1][0] {
				t.Errorf("east door %v, gap %v", d, v)
			}
			continue
		}
		if d.Start.Y != d.End.Y || d.Start.X != h[0][1] || d.End.X != h[1][0] {
			t.Errorf("60%% door %v, gap %v", d, h)
		}
	}
}

func TestADoorAsWideAsItsRunLeavesAPostAtEachEndOnItsAxis(t *testing.T) {
	walls, doorways := deriveRoomWalls([]MeetingRoom{bareRoom(20, 22, doorGap-1)}, nil)
	end := 20 + doorGap - 1
	if want := []WallSegment{vertical(22, 20, 20), vertical(22, end, end)}; !slices.Equal(walls, want) {
		t.Errorf("got %v, want %v", walls, want)
	}
	if want := []Doorway{{Point{22, 20}, Point{22, end}}}; !slices.Equal(doorways, want) {
		t.Errorf("got %v, want %v", doorways, want)
	}
}

func TestVerticalRunTrimsBelowCrossingHorizontalWall(t *testing.T) {
	walls, _ := deriveRoomWalls([]MeetingRoom{bareRoom(20, 40, 30), bareRoom(50, 40, 30)}, nil)
	v := runsOf(walls, Vertical)
	if len(v) != 4 {
		t.Fatalf("two runs a room: %v", v)
	}
	// Room 0's pair spans [20, 50]; room 1's pair starts BELOW the wall.
	if v[0][0] != 20 || v[1][1] != 50 {
		t.Errorf("room 0: %v %v", v[0], v[1])
	}
	trimmedTop := 50 + WallThickH
	if v[2][0] != trimmedTop || v[3][1] != 80 {
		t.Errorf("room 1 trimmed below the shared wall: %v %v", v[2], v[3])
	}
	c := trimmedTop + (80-trimmedTop)/2
	if v[2][1] != c-doorGap/2 || v[3][0] != c+doorGap/2 {
		t.Errorf("door centers on the trimmed run: %v %v about %d", v[2], v[3], c)
	}
}

func TestOpenPlanRequestsNothing(t *testing.T) {
	if walls, _ := deriveRoomWalls(nil, nil); len(walls) != 0 {
		t.Errorf("got %v", walls)
	}
	walls, doorways := deriveRoomWalls(nil, &Bounds{0, 20, 40, 60})
	if len(walls) != 0 || len(doorways) != 0 {
		t.Errorf("got %v %v", walls, doorways)
	}
}

func TestAWallsSortBandsTileItsGlassNoneSortingSouthOfItsRawEnd(t *testing.T) {
	met := 0
	for _, size := range censusSizes() {
		for seed := range uint64(12) {
			l := mustCompute(t, Full(size.W, size.H), nil, seed)
			for _, piece := range l.WallPieces {
				met++
				box := piece.Visual()
				next := box.TL.Y
				for _, b := range piece.SortBands() {
					if b.Rows.Start != next {
						t.Errorf("%v seed %d: %+v %v: must tile from %d", size, seed, piece, b, next)
					}
					if b.Rows.Empty() || b.Depth >= b.Rows.End {
						t.Errorf("%v seed %d: %+v %v", size, seed, piece, b)
					}
					if piece.Axis == Horizontal {
						if b.Rows.Len() != box.Size.H || b.Depth != piece.Line+WallThickH-1 {
							t.Errorf("%v seed %d: %+v %v: whole, on its face's last row", size, seed, piece, b)
						}
					} else if b.Rows.Len() > sortBandRows || b.Depth > piece.South {
						t.Errorf("%v seed %d: %+v %v: at most %d rows, none past %d", size, seed, piece, b, sortBandRows, piece.South)
					}
					next = b.Rows.End
				}
				if next != box.TL.Y+box.Size.H {
					t.Errorf("%v seed %d: %+v not covered", size, seed, piece)
				}
			}
		}
	}
	if met == 0 {
		t.Error("the sweep met no wall")
	}
}

func TestAStitchedWallsBandsBelowItsRawEndSortOnIt(t *testing.T) {
	piece := WallPiece{Axis: Vertical, Line: 0, Start: 0, End: 15, North: 0, South: 10}
	want := []SortBand{{Span{0, 4}, 3}, {Span{4, 8}, 7}, {Span{8, 12}, 10}, {Span{12, 16}, 10}}
	if got := piece.SortBands(); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// The glass a wall shows clear of the walls it joins, and the posts its
// doorways cut (no reference test reads them in this package).
func TestAWallPiecesClearRunAndJambs(t *testing.T) {
	h := WallPiece{Axis: Horizontal, Line: 50, Start: 20, End: 60, JambEnd: true}
	if got := h.ClearRun(); got != (Span{0, 41}) {
		t.Errorf("a horizontal wall's whole run is clear: %v", got)
	}
	if got, want := h.Jambs(), []Rect{{Point{59, 44}, Size{2, 12}}}; !slices.Equal(got, want) {
		t.Errorf("east jamb: got %v, want %v", got, want)
	}
	v := WallPiece{Axis: Vertical, Line: 30, Start: 16, End: 55, North: 20, South: 50, JambStart: true, JambEnd: true}
	// Its stitched south end runs into the crossing wall at row 50, whose cap rises 6 rows.
	if got := v.ClearRun(); got != (Span{4, 44 - 16}) {
		t.Errorf("clear of both joints: %v", got)
	}
	if got, want := v.Jambs(), []Rect{{Point{30, 16}, Size{4, 2}}, {Point{30, 54}, Size{4, 2}}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	post := WallPiece{Axis: Horizontal, Line: 50, Start: 20, End: 20, JambStart: true}
	if got, want := post.Jambs(), []Rect{{Point{20, 44}, Size{1, 12}}}; !slices.Equal(got, want) {
		t.Errorf("no jamb is wider than its wall: got %v, want %v", got, want)
	}
}
