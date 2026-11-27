package clouds

import (
	"slices"
	"time"

	"tuios-office/internal/busy"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/rng"
	"tuios-office/internal/scene/skyline"
)

// idleBelow is the busy share under which a slice hangs no cloud.
const idleBelow float32 = 0.03

// load is how far a slice at busy share stands between idleBelow and a full
// load, 0..1; false under idleBelow, where it hangs no cloud.
func load(share float32) (float32, bool) {
	if share < idleBelow {
		return 0, false
	}
	return max(0, min(1, (share-idleBelow)/(1-idleBelow))), true
}

// deckSeed seeds a slice's draws, with its start (clouds.rs:411 DECK_SEED).
const deckSeed uint64 = 0x0c10_0d5e

// geometry is what a slice's masses are sized by: the axis's columns per slice
// and the glass rows over the city.
type geometry struct {
	slot, clearRows float32
}

// geometryOf is the geometry of a time axis over a glass glassH tall.
func geometryOf(axis layout.Span, glassH int) geometry {
	return geometry{
		slot:      float32(axis.Len()) / busy.Kept,
		clearRows: float32(skyline.ClearRows(glassH)),
	}
}

// The CPU-to-cloud table's shape (decision 6).
const (
	// slotsWide is a full mass's width, in slots.
	slotsWide float32 = 4
	// widest and narrowest bound a full mass's width.
	narrowest, widest float32 = 6, 16
	// tallShare is a full mass's height as a share of its width.
	tallShare float32 = 0.45
	// highShare is how far down the clear sky a light load's base hangs.
	highShare float32 = 0.45
	// lowAbove is how far over the city a full load's lowest base stays.
	lowAbove float32 = 1.5
	// strayed is how far from its slice's x a mass may stand, in slots.
	strayed float32 = 1.5
	// leastWide and leastTall are the smallest a mass is drawn.
	leastWide, leastTall float32 = 3, 1.5
)

// massesOf is the masses slice s hangs, about its own x: one to three, bigger,
// nearer and lower the busier it was, each seeded by its start so a mass keeps
// its shape (decision 6). None for an idle slice.
func massesOf(s busy.Slice, g geometry) []mass {
	u, ok := load(s.Busy)
	if !ok {
		return nil
	}
	n := 1 + min(int(3*u), 2)
	d := near
	switch {
	case u < 1.0/3:
		d = far
	case u < 2.0/3:
		d = mid
	}
	wFull := max(narrowest, min(slotsWide*g.slot, widest))
	hFull := min(tallShare*wFull, g.clearRows)
	high, low := highShare*g.clearRows, g.clearRows-lowAbove
	reach := high + (low-high)*u
	r := rng.NewStream(deckSeed ^ uint64(s.Start.Unix())) //nolint:gosec // a seed, which wraps
	masses := make([]mass, 0, n)
	// always three draws, so a mass's shape keeps as the load changes
	for k := range 3 {
		jx := r.Between(-1, 1)
		jw := r.Between(0.85, 1.15)
		jh := r.Between(0.85, 1.15)
		jb := r.Between(-0.5, 0.5)
		seed := r.Draw()
		if k >= n {
			continue
		}
		w := max(leastWide, (0.3+0.7*u)*wFull*jw)
		h := max(leastTall, (0.35+0.65*u)*hFull*jh)
		base := min(high+(reach-high)*float32(k+1)/float32(n)+jb, low)
		cx := strayed * g.slot * jx
		masses = append(masses, newMass(d, cauliflower(cumulus(rng.NewStream(seed), cx, base, w, h), seed), base, seed))
	}
	return masses
}

// axisNow is the instant the axis's east end stands for at t: t.Now on the
// beat's tick, so the clouds drift on the tier's beat, and step once a slice
// under still (decision 4).
func axisNow(t clock.Timing) time.Time {
	tick := busy.SliceSpan
	switch t.Beat.Motion() {
	case clock.Full:
		tick = clock.FullTick
	case clock.Calm:
		tick = clock.CalmTick
	case clock.Still:
	}
	return t.Now.Truncate(tick)
}

// axisX is the column of a moment age old along axis: its east end now, its
// west end busy.Window ago.
func axisX(axis layout.Span, age time.Duration) float32 {
	share := float32(float64(age) / float64(busy.Window))
	return float32(axis.Start) + float32(axis.Len())*(1-share)
}

// aged is a slice the frame draws, and its moment's age on the axis.
type aged struct {
	slice busy.Slice
	age   time.Duration
}

// drawnOf is the slices of cpu the frame at t draws, oldest first: each closed
// by t.Now, and from its moment to the axis's now no less than 0 and no more
// than busy.Window and a slice (decision 4). A slice newer than the frame's
// instant, under a pause or a clock stepped back, is not drawn.
func drawnOf(cpu []busy.Slice, t clock.Timing) []aged {
	now := axisNow(t)
	out := make([]aged, 0, len(cpu))
	for _, s := range cpu {
		if s.End().After(t.Now) {
			continue
		}
		if age := now.Sub(s.Moment()); age >= 0 && age <= busy.Window+busy.SliceSpan {
			out = append(out, aged{slice: s, age: age})
		}
	}
	slices.SortStableFunc(out, func(a, b aged) int { return a.slice.Start.Compare(b.slice.Start) })
	return out
}
