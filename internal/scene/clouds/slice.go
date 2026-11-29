package clouds

import (
	"cmp"
	"math"
	"slices"
	"time"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/skyline"
	"tuios-agent-floor/internal/scene/world"
)

// idleBelow is the busy share under which a slice hangs no cloud.
const idleBelow float32 = 0.03

// load is how far a slice at busy share stands between idleBelow and a full
// load, 0..1; false under idleBelow, where it hangs no cloud, and for a NaN,
// which is no share at all.
func load(share float32) (float32, bool) {
	if !(share >= idleBelow) {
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

// geometryOf is the geometry of a time axis over a glass glassH tall, before
// view's city.
func geometryOf(view *world.View, axis layout.Span, glassH int) geometry {
	return geometry{
		slot:      float32(axis.Len()) / busy.Kept,
		clearRows: float32(skyline.ClearRows(view, glassH)),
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
	// highShare is how far down the clear sky the first mass's base hangs.
	highShare float32 = 0.45
	// lowAbove is how far over the city the last mass's base stays.
	lowAbove float32 = 1.5
	// strayed is how far from its slice's x a mass may stand, in slots.
	strayed float32 = 1.5
	// leastWide and leastTall are the smallest a mass is drawn.
	leastWide, leastTall float32 = 3, 1.5
	// heaps is how many masses a slice hangs at a full load; each takes its
	// third of the load.
	heaps = 3
)

// heap is one of a slice's masses at its full size, each lobe with its turn:
// when it shows as the load grows, its group's place counted from the core out.
// A group is a cumulus lobe and the bumps on it.
type heap struct {
	full   mass
	turns  []int
	groups int
	// least is the fewest groups that cover a cell of the glass: what the heap
	// shows first, so a light load is never a lobe too small to see.
	least int
}

// shown is h's first n groups, at depth d. Its anchor stays the full mass's, so
// its base wavers as the full mass's does and every cell it covers, the full
// mass covers.
func (h *heap) shown(n int, d depth) mass {
	m := h.full
	m.depth = d
	m.lobes = make([]lobe, 0, len(h.full.lobes))
	for i, l := range h.full.lobes {
		if h.turns[i] < n {
			m.lobes = append(m.lobes, l)
		}
	}
	return m
}

// heapOf is a cumulus over base about cx, w wide and h tall, seeded at seed with
// its bumps on, its groups ranked by how near their cumulus lobe sits to the
// middle of its base, across its width and up its height alike: a heap grows
// from a small dome on its base, up into its crown and out to its flanks. Every
// lobe's skirt reaches the base, so each group it shows stands on it.
func heapOf(cx, base, w, h float32, seed uint64) heap {
	core := cumulus(rng.NewStream(seed), cx, base, w, h)
	bumps := cauliflower(core, seed)
	apart := func(i int) float32 {
		dx, dy := (core[i].x-cx)/(w/2), (base-core[i].y)/h
		return dx*dx + dy*dy
	}
	order := make([]int, len(core))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(apart(i), apart(j)) })
	turnOf := make([]int, len(core))
	for turn, group := range order {
		turnOf[group] = turn
	}
	turns := make([]int, len(bumps.lobes))
	for i, p := range bumps.parents {
		turns[i] = turnOf[p]
	}
	hp := heap{full: newMass(far, bumps.lobes, base, seed), turns: turns, groups: len(core), least: len(core)}
	for n := 1; n < len(core); n++ {
		if m := hp.shown(n, far); m.coversGlass() {
			hp.least = n
			break
		}
	}
	return hp
}

// coversGlass is whether m is inside at a cell's center at or below the glass's
// top: whether its raster shows at all, the closing only adding cells.
func (m *mass) coversGlass() bool {
	e := m.extent()
	for y := max(floor32(m.top()), 0); y <= ceil32(m.base+baseWaver); y++ {
		for x := floor32(e.west); x <= ceil32(e.east); x++ {
			if m.inside(x+0.5, y+0.5) {
				return true
			}
		}
	}
	return false
}

// heapsOf is the masses a slice starting at start hangs at a full load, far to
// near down the clear sky: the first's base high, the last's just over the city
// (decision 6's table at a full load, its bases spread from its light load's to
// its full load's). Each is drawn from the slice's seed whatever the load, so it
// never moves as the load changes.
func heapsOf(start time.Time, g geometry) [heaps]heap {
	wFull := max(narrowest, min(slotsWide*g.slot, widest))
	hFull := min(tallShare*wFull, g.clearRows)
	high, low := highShare*g.clearRows, g.clearRows-lowAbove
	r := rng.NewStream(deckSeed ^ uint64(start.Unix())) //nolint:gosec // a seed, which wraps
	var out [heaps]heap
	for k := range out {
		jx := r.Between(-1, 1)
		jw := r.Between(0.85, 1.15)
		jh := r.Between(0.85, 1.15)
		jb := r.Between(-0.5, 0.5)
		seed := r.Draw()
		w := max(leastWide, wFull*jw)
		h := max(leastTall, hFull*jh)
		base := min(high+(low-high)*float32(k)/(heaps-1)+jb, low)
		out[k] = heapOf(strayed*g.slot*jx, base, w, h, seed)
	}
	return out
}

// massesOf is the masses slice s hangs at its load, grown in by grown, about its
// own x: its heaps shown one after another, each over its third of the load
// times grown, from its core out, a group at a time, the first always at least
// its smallest visible dome. A busier slice, or one grown further, so covers
// every cell a lighter one does (the design's "monotonic in it"); its depth is
// far, mid or near by its full load. None for an idle slice.
func massesOf(s busy.Slice, g geometry, grown float32) []mass {
	u, ok := load(s.Busy)
	if !ok {
		return nil
	}
	d := near
	switch {
	case u < 1.0/3:
		d = far
	case u < 2.0/3:
		d = mid
	}
	all := heapsOf(s.Start, g)
	masses := make([]mass, 0, heaps)
	for k := range all {
		share := max(0, min(1, heaps*u*grown-float32(k)))
		if share <= 0 && k > 0 {
			continue
		}
		n := max(int(ceil32(share*float32(all[k].groups))), all[k].least)
		masses = append(masses, all[k].shown(n, d))
	}
	return masses
}

// A new slice grows in over growFor after it closes, in growSteps steps, so its
// clouds never pop in whole (decision 10).
const (
	growFor   = 4 * time.Second
	growSteps = 8
)

// grownOf is how far slice s has grown in at t, 0..1 in growSteps steps: 0 as it
// closes on the axis's beat, 1 growFor after, and 1 at once under still, where a
// slice shows whole.
func grownOf(s busy.Slice, t clock.Timing) float32 {
	if t.Beat.Motion() == clock.Still {
		return 1
	}
	since := max(0, min(axisNow(t).Sub(s.End()), growFor))
	return float32(since*growSteps/growFor) / growSteps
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

// axisOf is the instant the axis's east end stands for in the frame at t that
// draws cpu: axisNow, but under still held at the step before while the slice
// that ended at this step is not yet in cpu. The sampler closes a slice on its
// first sample past the slice's end, a second or so after it; so the sky steps
// once, with the slice that closed (decision 4), and not at the step and again
// as that slice comes in. A history that has stopped growing holds nothing.
func axisOf(cpu []busy.Slice, t clock.Timing) time.Time {
	now := axisNow(t)
	if t.Beat.Motion() != clock.Still {
		return now
	}
	before := now.Add(-busy.SliceSpan)
	var newest time.Time
	for _, s := range cpu {
		if end := s.End(); !end.After(t.Now) && end.After(newest) {
			newest = end
		}
	}
	if newest.Equal(before) {
		return before
	}
	return now
}

// columnOf is the column of moment along axis at now: its east end now, its
// west end busy.Window before. Each instant is rounded on a grid fixed in time,
// not to its column at this frame's now, so the whole sky shifts as one: two
// moments keep the columns between them as long as they are drawn, and a bank
// never wobbles as it drifts.
func columnOf(axis layout.Span, moment, now time.Time) int {
	n := axis.Len()
	// The columns between two drawn moments are a few axes at most, whatever int
	// is; it is their count from the epoch that needs 64 bits.
	return axis.End + int(gridded(n, moment)-gridded(n, now))
}

// gridded is t on the grid of an axis n columns long: its columns from the Unix
// epoch, rounded, at n columns to busy.Window. It is 64 bits whatever int is: an
// axis of some 718 columns is already past 2^31 of them.
func gridded(n int, t time.Time) int64 {
	secs := float64(t.Unix()) + float64(t.Nanosecond())/1e9
	return int64(math.Round(float64(n) * secs / busy.Window.Seconds()))
}

// drawnOf is the slices of cpu the frame at t draws on an axis whose east end
// stands for now, oldest first: each closed by t.Now, and from its moment to now
// no less than 0 and no more than busy.Window and a slice (decision 4). A slice
// newer than the frame's instant, under a pause or a clock stepped back, is not
// drawn.
func drawnOf(cpu []busy.Slice, t clock.Timing, now time.Time) []busy.Slice {
	out := make([]busy.Slice, 0, len(cpu))
	for _, s := range cpu {
		if s.End().After(t.Now) {
			continue
		}
		if age := now.Sub(s.Moment()); age >= 0 && age <= busy.Window+busy.SliceSpan {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b busy.Slice) int { return a.Start.Compare(b.Start) })
	return out
}
