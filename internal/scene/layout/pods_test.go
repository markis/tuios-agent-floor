package layout

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/world/worldtest"
)

// bareGrid is a pod grid on band, cols by rows pods big, no couch above it.
func bareGrid(band Bounds, cols, rows int) podGrid {
	return podGrid{
		band:    band,
		cols:    cols,
		rows:    rows,
		strideX: PodSide*DeskW + (PodSide-1)*IntraPodGapX + InterPodAisleX,
		strideY: PodSide*DeskH + (PodSide-1)*IntraPodGapY + InterPodAisleY,
	}
}

// deskBandMinW and deskBandMinH must be where computePodDesks ITSELF stops
// fitting a desk: the floors derive from them, so a formula that merely looks
// right would advertise a minimum the placer disagrees with.
func TestMinBandWIsThePlacersOwnFirstDeskBoundary(t *testing.T) {
	for _, c := range []struct {
		w, h  int
		seats bool
	}{
		{deskBandMinW(worldtest.Office().Pack), 200, true},
		{deskBandMinW(worldtest.Office().Pack) - 1, 200, false},
		{200, deskBandMinH(worldtest.Office().Pack), true},
		{200, deskBandMinH(worldtest.Office().Pack) - 1, false},
	} {
		// The forced single pod of a narrow band (both counts floor at 1).
		desks := computePodDesks(worldtest.Office().Pack, nil, bareGrid(Bounds{5, 5, c.w, c.h}, 1, 1))
		if got := len(desks) > 0; got != c.seats {
			t.Errorf("a %dx%d band: expected seats=%v, placed %d desk(s)", c.w, c.h, c.seats, len(desks))
		}
	}
}

// Cross-checked against computePodDesks' own positions, not the band formula a
// test could only copy.
func TestNoInterPodBandRowIsGroundADeskBlocks(t *testing.T) {
	grid := bareGrid(Bounds{0, 0, 400, 400}, 2, 3)
	desks := computePodDesks(worldtest.Office().Pack, nil, grid)
	if len(desks) == 0 {
		t.Fatal("the fixture grid must place desks")
	}
	bands := grid.interPodYBands(worldtest.Office().Pack)
	if len(bands) == 0 {
		t.Fatal("a 3-row grid has bands between its rows")
	}
	for _, b := range bands {
		for _, d := range desks {
			g0, g1 := d.At.Y, d.At.Y+DeskGroundH(worldtest.Office().Pack)
			if b.Start < g1 && b.End > g0 {
				t.Errorf("band %v overlaps desk %v's ground rows %d..%d", b, d, g0, g1)
			}
		}
	}
}

// A slot slides its piece to the nearest spot clear of the desk art, and an
// aisle narrower than the piece drops the slot without skipping the next slot's
// kind.
func TestAPodSlotSlidesClearOfTheDeskArtOrDrops(t *testing.T) {
	strides := bareGrid(Bounds{}, 1, 1)
	grid := func(cols int) podGrid {
		return bareGrid(Bounds{0, 0, cols * strides.strideX, strides.strideY}, cols, 1)
	}
	wall := func(x, east int) Rect {
		return Rect{Point{x, 0}, Size{east - x, strides.strideY}}
	}
	reach := InterPodAisleX / 2

	// Art covering the centered piece's west n columns: it lands exactly n east.
	free := computePodDecor(worldtest.Office().Pack, grid(2), 0, nil)
	w := Def(worldtest.Office().Pack, free[0].Kind.Kind()).Visual.W
	n := reach / 2
	artWest := free[0].Pos.X - w/2
	slid := computePodDecor(worldtest.Office().Pack, grid(2), 0, []Rect{wall(0, artWest+n)})
	if want := (Point{free[0].Pos.X + n, free[0].Pos.Y}); slid[0].Pos != want {
		t.Errorf("slid to %v, want %v", slid[0].Pos, want)
	}

	// A gap one column narrower than slot 0's piece over its whole reach: slot 0
	// drops, and slot 1 still deals its own kind.
	free = computePodDecor(worldtest.Office().Pack, grid(3), 0, nil)
	w = Def(worldtest.Office().Pack, free[0].Kind.Kind()).Visual.W
	artWest = free[0].Pos.X - w/2
	narrow := []Rect{wall(0, artWest), wall(artWest+w-1, free[0].Pos.X+reach+w)}
	if got := computePodDecor(worldtest.Office().Pack, grid(3), 0, narrow); !slices.Equal(got, free[1:]) {
		t.Errorf("got %v, want %v", got, free[1:])
	}
}

// The bag tests of the reference's layout/placement_sweep.rs, over the floors a
// running app lays out.
const maxFloors = 10

// Each PASS of the decor bag is a permutation: a floor sees every kind before
// any repeats.
func TestEachPassOfTheDecorBagIsAPermutationOfTheRoster(t *testing.T) {
	n := len(PodDecors)
	passAt := func(seed uint64, pass int) []PodDecor {
		out := make([]PodDecor, 0, n)
		for i := range n {
			out = append(out, decorForSlot(seed, pass*n+i))
		}
		return out
	}
	sawTwoOrders := false
	for f := range maxFloors {
		seed := FloorSeed(f)
		for pass := range 4 {
			got := passAt(seed, pass)
			sorted := slices.Clone(got)
			slices.Sort(sorted)
			if !slices.Equal(sorted, PodDecors) {
				t.Errorf("floor %d pass %d: not every kind exactly once: %v", f, pass, got)
			}
			sawTwoOrders = sawTwoOrders || !slices.Equal(got, passAt(seed, 0))
		}
	}
	if !sawTwoOrders {
		t.Error("every pass has the SAME order: that is a rotation, not a bag")
	}
}

// A one-slot floor renders only whatever the bag deals first, so a kind that
// never leads never appears there.
func TestEveryPodDecorKindCanOpenAFloor(t *testing.T) {
	var seen []PodDecor
	for f := range maxFloors {
		seen = append(seen, decorForSlot(FloorSeed(f), 0))
	}
	slices.Sort(seen)
	if seen = slices.Compact(seen); !slices.Equal(seen, PodDecors) {
		t.Errorf("only %v ever open a floor", seen)
	}
}

// A fresh permutation may open on the kind the last one closed with, and two
// identical pieces in neighboring aisles is the failure a user sees first.
func TestNoTwoAdjacentAisleSlotsShareAKind(t *testing.T) {
	for f := range maxFloors {
		// Enough passes that the pass BOUNDARY is exercised, not just one bag.
		for i := 1; i < len(PodDecors)*4; i++ {
			if a, b := decorForSlot(FloorSeed(f), i-1), decorForSlot(FloorSeed(f), i); a == b {
				t.Errorf("floor %d: slots %d and %d are both %d", f, i-1, i, a)
			}
		}
	}
}

// A sub-grid, because capacity re-computes the whole layout per n.
func TestDeskCapacityObeysTheRequestLaw(t *testing.T) {
	for _, size := range []Size{{50, 80}, {96, 100}, {120, 96}, {192, 158}, {320, 180}} {
		for seed := range uint64(4) {
			full, ok := Compute(worldtest.Office().Pack, Full(size.W, size.H), nil, seed)
			if !ok {
				continue
			}
			capacity := len(full.HomeDesks)
			for _, n := range []int{1, max(capacity-1, 1), capacity, capacity + 5} {
				if got, want := len(mustCompute(t, Full(size.W, size.H), new(n), seed).HomeDesks), min(n, capacity); got != want {
					t.Errorf("%v seed %d: a cap of %d must yield %d desks, got %d", size, seed, n, want, got)
				}
			}
		}
	}
}
