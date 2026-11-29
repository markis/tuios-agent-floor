package clouds

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/skyline"
)

// Review Focus 2: under a pause the frame's instant holds while the history
// grows, and a slice that closed after it is not drawn.
func TestASliceNotClosedByTheFramesInstantIsNotDrawn(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	closed := busy.Slice{Start: now.Now.Add(-busy.SliceSpan), Busy: 1}
	open := busy.Slice{Start: now.Now.Add(time.Second - busy.SliceSpan), Busy: 1}
	var c Cache
	drawn := bySlice(frame(&c, wall, now, []busy.Slice{closed, open}))
	if len(drawn[closed.Start.Unix()]) == 0 {
		t.Error("the slice ending at the frame's instant is not drawn")
	}
	if len(drawn[open.Start.Unix()]) != 0 {
		t.Error("a slice ending a second after the frame's instant is drawn")
	}

	grown := history(now.Now.Add(time.Minute), 1)
	drawn = bySlice(settled(t, &c, wall, now, grown))
	for _, s := range grown {
		if got, want := len(drawn[s.Start.Unix()]) > 0, !s.End().After(now.Now); got != want {
			t.Errorf("paused at noon, the slice ending %s drawn %v, want %v", s.End().Format(time.TimeOnly), got, want)
		}
	}
}

func TestACloudKeepsItsShapeAsItDrifts(t *testing.T) {
	wall := wallAt(t, 140, 84)
	axis := wall.Axis()
	// growFor after the newest slice closed, so it shows whole in both frames
	then, later := at(clock.Full, 12, 0, 4), at(clock.Full, 12, 0, 20)
	cpu := history(instant(12, 0, 0), 1)
	var first, second Cache
	before, after := bySlice(settled(t, &first, wall, then, cpu)), bySlice(settled(t, &second, wall, later, cpu))
	if len(before) != busy.Kept || len(after) != busy.Kept {
		t.Fatalf("%d and %d slices drawn, want %d in both", len(before), len(after), busy.Kept)
	}
	for _, s := range cpu {
		a, b := before[s.Start.Unix()], after[s.Start.Unix()]
		if len(a) != len(b) {
			t.Errorf("slice %s: %d masses, then %d", s.Start.Format(time.TimeOnly), len(a), len(b))
			continue
		}
		west := colOf(axis, then, s.Start) - colOf(axis, later, s.Start)
		for i := range a {
			if !reflect.DeepEqual(a[i].raster, b[i].raster) {
				t.Errorf("slice %s mass %d: its raster changed as it drifted", s.Start.Format(time.TimeOnly), i)
			}
			moved := map[cell]band{}
			for c, bd := range laid(a[i]) {
				moved[cell{c.x - west, c.y}] = bd
			}
			if !maps.Equal(moved, laid(b[i])) {
				t.Errorf("slice %s mass %d: its cells are not the first frame's moved %d west", s.Start.Format(time.TimeOnly), i, west)
			}
		}
	}
}

// Review Focus 2: under still the clouds step once per slice, by the slice's
// own width along the axis.
func TestTheCloudsStepASliceEveryFifteenSecondsUnderStill(t *testing.T) {
	wall := wallAt(t, 140, 84)
	axis := wall.Axis()
	cpu := history(instant(12, 0, 15), 1)
	var c Cache
	first := settled(t, &c, wall, at(clock.Still, 12, 0, 1), cpu)
	held := frame(&c, wall, at(clock.Still, 12, 0, 14), cpu)
	if first == nil || !reflect.DeepEqual(first, held) {
		t.Fatal("under still, the frames at 12:00:01 and 12:00:14 lay their clouds differently")
	}
	stepped := bySlice(frame(&c, wall, at(clock.Still, 12, 0, 15), cpu))
	slot := float64(axis.Len()) / busy.Kept
	for start, was := range bySlice(first) {
		west := colOf(axis, at(clock.Still, 12, 0, 1), time.Unix(start, 0)) - colOf(axis, at(clock.Still, 12, 0, 15), time.Unix(start, 0))
		if lo, hi := int(math.Floor(slot)), int(math.Ceil(slot)); west < lo || west > hi {
			t.Errorf("slice of %d: a step of %d columns, want %d to %d, a slice's %.2f", start, west, lo, hi, slot)
		}
		now := stepped[start]
		if len(now) != len(was) {
			t.Errorf("slice of %d: %d masses, then %d", start, len(was), len(now))
			continue
		}
		for i := range was {
			if now[i].col != was[i].col-west {
				t.Errorf("slice of %d mass %d: at column %d, then %d, want %d", start, i, was[i].col, now[i].col, was[i].col-west)
			}
		}
	}
}

// Under still the sky steps with the slice that closed, in one frame: the
// sampler closes a slice on its first sample past the slice's end, up to a
// second after the step, and until then the sky keeps the step before's
// columns. A history that has stopped growing holds nothing back.
func TestUnderStillTheCloudsStepWithTheSliceThatClosed(t *testing.T) {
	wall := wallAt(t, 140, 84)
	axis := wall.Axis()
	open := history(instant(12, 0, 0), 1) // the slice ending at 12:00:15 is not closed yet
	var c Cache
	last := settled(t, &c, wall, at(clock.Still, 12, 0, 14), open) // the shape budget spread over frames, not a step
	if waiting := frame(&c, wall, at(clock.Still, 12, 0, 15), open); last == nil || !reflect.DeepEqual(last, waiting) {
		t.Fatal("under still, the sky stepped at 12:00:15 before the slice ending then closed")
	}
	closed := history(instant(12, 0, 15), 1)
	stepped := bySlice(frame(&c, wall, clock.Still.Timing(instant(12, 0, 15).Add(600*time.Millisecond)), closed))
	if len(stepped[instant(12, 0, 0).Unix()]) == 0 {
		t.Error("the slice that closed at 12:00:15.6 is not drawn")
	}
	for start, ms := range stepped {
		if want := colOf(axis, at(clock.Still, 12, 0, 15), time.Unix(start, 0)); ms[0].col != want {
			t.Errorf("once it closed, the slice of %d is at column %d, want the step's %d", start, ms[0].col, want)
		}
	}
	stopped := history(instant(11, 59, 45), 1)
	for start, ms := range bySlice(frame(&c, wall, at(clock.Still, 12, 0, 15), stopped)) {
		if want := colOf(axis, at(clock.Still, 12, 0, 15), time.Unix(start, 0)); ms[0].col != want {
			t.Errorf("a history that stopped: the slice of %d is at column %d, want the step's %d", start, ms[0].col, want)
		}
	}
}

// Review Focus 4: a stretch of the history with no slices leaves its stretch of
// the axis without masses of its own: no mass the layer lays stands at a column
// the gap's slices' moments would.
func TestAGapLeavesItsSkyClear(t *testing.T) {
	wall := wallAt(t, 140, 84)
	axis := wall.Axis()
	now := at(clock.Full, 12, 30, 0)
	from, to := now.Now.Add(-5*time.Minute), now.Now.Add(-3*time.Minute)
	var cpu, gone []busy.Slice
	for _, s := range history(now.Now, 1) {
		if !s.Start.Before(from) && s.Start.Before(to) {
			gone = append(gone, s)
			continue
		}
		cpu = append(cpu, s)
	}
	var c Cache
	l := settled(t, &c, wall, now, cpu)
	if drawn := bySlice(l); len(drawn) != len(cpu) || len(gone) != 8 {
		t.Fatalf("%d slices drawn of %d, %d gone; want %d drawn, 8 gone", len(drawn), len(cpu), len(gone), busy.Kept-8)
	}
	west, east := colOf(axis, now, gone[0].Start), colOf(axis, now, gone[len(gone)-1].Start)
	var westOf, eastOf int
	for i := range l.masses {
		p := &l.masses[i]
		switch {
		case p.col >= west && p.col <= east:
			t.Errorf("the slice of %s is laid at column %d, on the gap's stretch %d..%d", p.start.Format(time.TimeOnly), p.col, west, east)
		case p.col < west:
			westOf++
		default:
			eastOf++
		}
	}
	if westOf == 0 || eastOf == 0 {
		t.Errorf("%d masses laid west of the gap and %d east, want some on each side", westOf, eastOf)
	}
	if middle := (west + east) / 2; unclouded(l, wall, middle-1, middle+1) == 0 {
		t.Errorf("every clear-sky cell of columns %d..%d, the gap's middle, shows a cloud", middle-1, middle+1)
	}
}

// unclouded is how many clear-sky cells of columns west..east l leaves without a
// cloud.
func unclouded(l *Layer, wall outside.Wall, west, east int) int {
	plain := pix.RGB{R: 1, G: 2, B: 3}
	clouded := changed(painted(l, wall, plain, never), plain)
	n := 0
	for x := west; x <= east; x++ {
		for y := range skyline.ClearRows(officeView(), wall.GlassH()) {
			if _, ok := clouded[cell{x, y}]; !ok {
				n++
			}
		}
	}
	return n
}

// The clouds keep to their axis: no cell west of it, where the sign hangs, shows
// one, though the oldest slices' masses reach past its west end.
func TestTheCloudsKeepToTheirAxis(t *testing.T) {
	for _, size := range [][2]int{{80, 60}, {140, 84}, {168, 116}} {
		wall := wallAt(t, size[0], size[1])
		axis := wall.Axis()
		now := at(clock.Full, 12, 0, 0)
		var c Cache
		l := settled(t, &c, wall, now, history(now.Now, 1))
		reach := 0
		for i := range l.masses {
			p := &l.masses[i]
			reach = min(reach, p.col+p.raster.x0-axis.Start)
		}
		if reach >= 0 {
			t.Fatalf("%dx%d premise: no mass reaches west of the axis's start %d", size[0], size[1], axis.Start)
		}
		plain := pix.RGB{R: 1, G: 2, B: 3}
		clouded := changed(painted(l, wall, plain, never), plain)
		if len(clouded) == 0 {
			t.Fatalf("%dx%d: a full history paints no cell", size[0], size[1])
		}
		for p := range clouded {
			if p.x < axis.Start {
				t.Errorf("%dx%d: (%d,%d) shows a cloud, west of the axis's start %d", size[0], size[1], p.x, p.y, axis.Start)
				break
			}
		}
	}
}

// The sky shifts as one: over consecutive Full frames the columns between any
// two slices drawn never change, so a bank keeps its shape as it drifts.
func TestNeighboursKeepTheirSpacing(t *testing.T) {
	for _, size := range [][2]int{{80, 60}, {140, 84}, {168, 116}} {
		wall := wallAt(t, size[0], size[1])
		start := instant(12, 0, 0)
		cpu := history(start, 1)
		var c Cache
		settled(t, &c, wall, clock.Full.Timing(start), cpu)
		var was map[int64]int
		drift := 0
		for f := range 480 { // a minute of Full frames
			cols := map[int64]int{}
			for s, ps := range bySlice(frame(&c, wall, clock.Full.Timing(start.Add(time.Duration(f)*clock.FullTick)), cpu)) {
				cols[s] = ps[0].col
			}
			shift := 0
			for a, ca := range cols {
				wa, okA := was[a]
				if !okA {
					continue
				}
				shift = ca - wa
				for b, cb := range cols {
					if wb, okB := was[b]; okB && ca-cb != wa-wb {
						t.Fatalf("%dx%d frame %d: slices %d and %d are %d columns apart, %d the frame before",
							size[0], size[1], f, a, b, ca-cb, wa-wb)
					}
				}
			}
			drift += shift
			was = cols
		}
		// A minute is a tenth of the axis.
		if want := float64(wall.Axis().Len()) / 10; math.Abs(float64(-drift)-want) > 1 {
			t.Errorf("%dx%d: the sky drifted %d columns in a minute, want %.1f west", size[0], size[1], drift, want)
		}
	}
}

func TestTheCacheKeepsOnlyTheSlicesDrawn(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	cpu := history(now.Now, 0.5)
	var c Cache
	frame(&c, wall, now, cpu)
	if len(c.entries) != busy.Kept {
		t.Fatalf("the cache holds %d entries after a frame of %d slices", len(c.entries), busy.Kept)
	}
	frame(&c, wall, now, cpu[5:])
	if len(c.entries) != busy.Kept-5 {
		t.Errorf("the cache holds %d entries after the history lost its oldest 5, want %d", len(c.entries), busy.Kept-5)
	}
}

// carrying is how many of c's rasters were drawn under key.
func carrying(c *Cache, key lightKey) int {
	n := 0
	for _, e := range c.entries {
		for k, r := range e.rasters {
			if r != nil && e.lights[k] == key {
				n++
			}
		}
	}
	return n
}

// rastersOf is each raster c holds, with its slice's start in Unix nanoseconds.
func rastersOf(c *Cache) map[*raster]int64 {
	out := map[*raster]int64{}
	for id, e := range c.entries {
		for _, r := range e.rasters {
			if r != nil {
				out[r] = id
			}
		}
	}
	return out
}

// drewSince is how many of c's rasters each slice, by start in Unix nanoseconds,
// has that before did not: those drawn since.
func drewSince(c *Cache, before map[*raster]int64) map[int64]int {
	out := map[int64]int{}
	for r, id := range rastersOf(c) {
		if _, ok := before[r]; !ok {
			out[id]++
		}
	}
	return out
}

// massRef is one mass of c: its slice's start in Unix nanoseconds and its index.
type massRef struct {
	id int64
	k  int
}

// newestFirst is the masses c holds for cpu, the newest slice's first and each
// slice's in order.
func newestFirst(c *Cache, cpu []busy.Slice) []massRef {
	var out []massRef
	for _, s := range slices.Backward(cpu) {
		if e := c.entries[s.Start.UnixNano()]; e != nil {
			for k := range e.masses {
				out = append(out, massRef{s.Start.UnixNano(), k})
			}
		}
	}
	return out
}

// A light step redraws lightDraws masses a frame, newest first; a slice new in
// its frame is drawn whole under the new light whatever the budget.
func TestALightStepRedrawsTwoMassesAFrame(t *testing.T) {
	wall := wallAt(t, 140, 84)
	// growFor after the newest slice closed, so it shows whole
	now := at(clock.Full, 12, 0, 4)
	dawn, morning := sky.At(at(clock.Full, 6, 0, 0), sky.Clear), sky.At(at(clock.Full, 7, 0, 0), sky.Clear)
	before, after := keyOf(dawn), keyOf(morning)
	if before == after {
		t.Fatalf("premise: the light keys of 06:00 and 07:00 are both %+v", before)
	}
	under := func(s sky.Sky, cpu []busy.Slice) *Input {
		return &Input{Moment: momentOf(s, now, 0), Wall: wall, CPU: cpu, View: officeView()}
	}
	cpu := history(instant(12, 0, 0), 1)
	const all = busy.Kept * heaps
	var c Cache
	settledUnder(t, &c, under(dawn, cpu))
	if n := carrying(&c, before); n != all {
		t.Fatalf("the settled frames draw %d masses under their light, want %d", n, all)
	}
	order := newestFirst(&c, cpu)
	for f := 2; f <= 62; f++ {
		c.Layer(under(morning, cpu))
		want := min(lightDraws*(f-1), all)
		if n := carrying(&c, after); n != want {
			t.Errorf("after frame %d, %d rasters carry the new light, want %d", f, n, want)
		}
		for i, m := range order {
			if got := c.entries[m.id].lights[m.k] == after; got != (i < want) {
				t.Errorf("after frame %d, the %d-th newest mass carries the new light %v, want %v: the newest go first", f, i, got, i < want)
				break
			}
		}
	}

	var d Cache
	settledUnder(t, &d, under(dawn, cpu[:busy.Kept-1]))
	d.Layer(under(morning, cpu))
	e := d.entries[cpu[busy.Kept-1].Start.UnixNano()]
	if e == nil {
		t.Fatal("a slice new in a light step's frame has no entry")
	}
	for k, r := range e.rasters {
		if r == nil || e.lights[k] != after {
			t.Errorf("a slice new in a light step's frame: mass %d is not drawn under the new light", k)
		}
	}
	if n := carrying(&d, after); n != len(e.masses)+lightDraws {
		t.Errorf("%d rasters carry the new light, want the new slice's %d and %d more", n, len(e.masses), lightDraws)
	}
}

// A new slice grows in: it shows in the frame it closes, each frame after covers
// every cell the one before did, and growFor on it shows whole.
func TestANewSliceGrowsIn(t *testing.T) {
	wall := wallAt(t, 140, 84)
	axis, glassH := wall.Axis(), wall.GlassH()
	end := instant(12, 0, 0)
	s := busy.Slice{Start: end.Add(-busy.SliceSpan), Busy: 1}
	full := cellsOf(wall, s)
	var c Cache
	var was map[cell]bool
	for _, after := range []time.Duration{0, time.Second, 2 * time.Second, growFor} {
		// the cells it covers in its own frame, and those on the axis's glass
		own, onGlass := map[cell]bool{}, map[cell]bool{}
		for _, p := range bySlice(frame(&c, wall, clock.Full.Timing(end.Add(after)), []busy.Slice{s}))[s.Start.Unix()] {
			for at := range laid(p) {
				if at.y < 0 || at.y >= glassH {
					continue
				}
				own[cell{at.x - p.col, at.y}] = true
				if at.x >= axis.Start && at.x < axis.End {
					onGlass[at] = true
				}
			}
		}
		if after == 0 && (len(onGlass) == 0 || len(own) >= len(full)) {
			t.Errorf("in the frame it closes, the slice lays %d glass cells and covers %d; want some, and fewer than its full load's %d",
				len(onGlass), len(own), len(full))
		}
		for at := range was {
			if !own[at] {
				t.Errorf("%v after it closed, the slice no longer covers (%d,%d)", after, at.x, at.y)
				break
			}
		}
		was = own
	}
	if !maps.Equal(was, full) {
		t.Errorf("%v after it closed, the slice covers %d cells, not its full load's %d", growFor, len(was), len(full))
	}
}

// Review Focus 5: a resize of the largest pane under a full load draws the newest
// slice whole and at most shapeDraws other masses a frame, newest first, and lays
// no raster drawn for the old wall.
func TestAResizeFillsInNewestFirst(t *testing.T) {
	small, large := wallAt(t, 140, 84), wallAt(t, 226, 148)
	// growFor after the newest slice closed, so it shows whole
	now := at(clock.Full, 12, 0, 4)
	cpu := history(instant(12, 0, 0), 1)
	newest := cpu[len(cpu)-1].Start.UnixNano()
	var c Cache
	settled(t, &c, small, now, cpu)
	old := rastersOf(&c)
	var l *Layer
	for f := 1; f <= 11; f++ {
		before := rastersOf(&c)
		l = frame(&c, large, now, cpu)
		drew := drewSince(&c, before)
		others := 0
		for id, n := range drew {
			if f > 1 || id != newest {
				others += n
			}
		}
		if f == 1 && drew[newest] != heaps {
			t.Errorf("frame 1 draws %d of the newest slice's %d masses, want it whole", drew[newest], heaps)
		}
		if others > shapeDraws {
			t.Errorf("frame %d draws %d masses beyond the newest slice's, want at most %d", f, others, shapeDraws)
		}
		checkLaidFor(t, f, &c, l, large, old)
		checkNewestDrawn(t, f, &c, cpu)
	}
	if n := missing(&c); n != 0 || l == nil || len(l.masses) != busy.Kept*heaps {
		t.Errorf("after frame 11, %d rasters are missing; want all %d laid", n, busy.Kept*heaps)
	}
}

// checkLaidFor fails t if l, frame f's, lays a raster of old or one whose entry
// in c is not shaped for wall.
func checkLaidFor(t *testing.T, f int, c *Cache, l *Layer, wall outside.Wall, old map[*raster]int64) {
	t.Helper()
	if l == nil {
		t.Errorf("frame %d lays no mass", f)
		return
	}
	for i := range l.masses {
		p := &l.masses[i]
		e := c.entries[p.start.UnixNano()]
		if _, stale := old[p.raster]; stale || e == nil || e.shape.axisLen != wall.Axis().Len() || e.shape.glassH != wall.GlassH() {
			t.Errorf("frame %d lays a raster of the slice of %s drawn for another wall", f, p.start.Format(time.TimeOnly))
			return
		}
		if !slices.Contains(e.rasters, p.raster) {
			t.Errorf("frame %d lays a raster of the slice of %s that its entry does not hold", f, p.start.Format(time.TimeOnly))
			return
		}
	}
}

// checkNewestDrawn fails t unless the slices of cpu whose masses c has drawn,
// after frame f, are the newest: newest first, every slice drawn whole until at
// most one drawn in part, and none drawn after it.
func checkNewestDrawn(t *testing.T, f int, c *Cache, cpu []busy.Slice) {
	t.Helper()
	whole := true
	for _, s := range slices.Backward(cpu) {
		e := c.entries[s.Start.UnixNano()]
		if e == nil {
			continue
		}
		waiting := 0
		for _, r := range e.rasters {
			if r == nil {
				waiting++
			}
		}
		if !whole && waiting < len(e.rasters) {
			t.Errorf("after frame %d, the slice of %s has masses drawn while a newer one waits", f, s.Start.Format(time.TimeOnly))
			return
		}
		whole = whole && waiting == 0
	}
}

// An unpause after a long pause draws the newest slice whole and at most
// shapeDraws other masses in its first frame.
func TestAnUnpauseFillsInOnTheBudget(t *testing.T) {
	wall := wallAt(t, 140, 84)
	then := at(clock.Full, 12, 0, 0)
	var c Cache
	settled(t, &c, wall, then, history(then.Now, 1))
	before := rastersOf(&c)
	later := clock.Full.Timing(then.Now.Add(5 * time.Minute))
	cpu := history(later.Now, 1)
	frame(&c, wall, later, cpu)
	drew := drewSince(&c, before)
	total := 0
	for _, n := range drew {
		total += n
	}
	if total > heaps+shapeDraws {
		t.Errorf("the first frame after the pause draws %d masses, want at most %d", total, heaps+shapeDraws)
	}
	newest := cpu[len(cpu)-1].Start.UnixNano()
	if e := c.entries[newest]; e == nil || drew[newest] != len(e.masses) {
		t.Errorf("the first frame after the pause draws %d masses of the newest slice, want it whole", drew[newest])
	}
}

// BenchmarkAResizeFrame is the first frame on the 226x148 wall after a settled
// 140x84 one, at a full load: the newest slice and shapeDraws more masses.
func BenchmarkAResizeFrame(b *testing.B) {
	small, large := wallAt(b, 140, 84), wallAt(b, 226, 148)
	now := at(clock.Full, 12, 0, 4)
	cpu := history(instant(12, 0, 0), 1)
	in := &Input{Moment: clearAt(now), Wall: large, CPU: cpu, View: officeView()}
	b.ReportAllocs()
	for range b.N {
		b.StopTimer()
		var c Cache
		settled(b, &c, small, now, cpu)
		b.StartTimer()
		c.Layer(in)
	}
}

// The design's "every floor's windows show the same sky".
func TestEveryFloorShowsTheSameClouds(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	s := sky.At(now, sky.Clear)
	cpu := history(now.Now, 0.6)
	var ground, top Cache
	a := settledUnder(t, &ground, &Input{Moment: momentOf(s, now, 0), Wall: wall, CPU: cpu, View: officeView()})
	b := settledUnder(t, &top, &Input{Moment: momentOf(s, now, 1), Wall: wall, CPU: cpu, View: officeView()})
	if a == nil || !reflect.DeepEqual(a, b) {
		t.Error("the ground floor and the top floor show different clouds")
	}
}

// never is a front where nothing stands.
func never(_, _ int) bool { return false }

// painted is what wall's windows show of l, their glass all c behind it.
func painted(l *Layer, wall outside.Wall, c pix.RGB, front func(x, gy int) bool) []outside.View {
	views := outside.Plain(wall, officeWindow(), c)
	for i := range views {
		l.Paint(&views[i], front)
	}
	return views
}

// changed is every cell of views not showing c, by absolute column and glass row.
func changed(views []outside.View, c pix.RGB) map[cell]pix.RGB {
	out := map[cell]pix.RGB{}
	for i := range views {
		views[i].Each(func(x, _, gy int, got pix.RGB) pix.RGB {
			if got != c {
				out[cell{x, gy}] = got
			}
			return got
		})
	}
	return out
}

func TestTheCloudsStandBehindTheCity(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	var c Cache
	l := settled(t, &c, wall, now, history(now.Now, 1))
	plain := pix.RGB{R: 1, G: 2, B: 3}
	clouded := changed(painted(l, wall, plain, never), plain)
	if len(clouded) == 0 {
		t.Fatal("a full history paints no cell")
	}
	column := -1
	for p := range clouded {
		column = max(column, p.x)
	}
	behind := changed(painted(l, wall, plain, func(x, _ int) bool { return x == column }), plain)
	for p := range behind {
		if p.x == column {
			t.Errorf("(%d,%d) under the city shows a cloud", p.x, p.y)
		}
	}
	if len(behind) == 0 {
		t.Error("with the city standing in one column, no cell shows a cloud")
	}
	var nilLayer *Layer
	nilLayer.Paint(&outside.Plain(wall, officeWindow(), plain)[0], never)
}

func TestNoonCloudsWearTheDaysTones(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	if key := keyOf(sky.At(now, sky.Clear)); key != (lightKey{}) {
		t.Fatalf("premise: noon's light key is %+v, want night 0, sunset 0", key)
	}
	var c Cache
	l := settled(t, &c, wall, now, history(now.Now, 1))
	tones := mixed(officeView().TheSky(), 1, 0, 0).tones
	behind := pix.RGB{R: 90, G: 140, B: 220}
	worn := map[pix.RGB]bool{}
	for p, got := range changed(painted(l, wall, behind, never), behind) {
		if got != tones[lit] && got != tones[body] && got != tones[shade] {
			t.Errorf("(%d,%d) shows %v, none of the day's tones %v", p.x, p.y, got, tones)
		}
		worn[got] = true
	}
	if len(worn) < 2 {
		t.Errorf("noon's clouds wear %d of the day's tones, want at least 2", len(worn))
	}
}

// A still image's frame (Input.Whole) draws every drawn slice whole and grown in
// one call, and a light step's every raster, whatever the budgets.
func TestASettledRenderDrawsTheWholeSky(t *testing.T) {
	wall := wallAt(t, 226, 148)
	g := geometryOf(officeView(), wall.Axis(), wall.GlassH())
	// the newest slice closes at the frame's instant: a live frame shows it ungrown
	now := at(clock.Full, 12, 0, 0)
	cpu := history(now.Now, 1)
	still := func(m *sky.Moment) *Input {
		return &Input{Moment: m, Wall: wall, CPU: cpu, Whole: true, View: officeView()}
	}
	var c Cache
	drawn := bySlice(c.Layer(still(clearAt(now))))
	for _, s := range cpu {
		if got, want := len(drawn[s.Start.Unix()]), len(massesOf(s, g, 1)); got != want {
			t.Errorf("the slice of %s: %d masses laid, want all %d of it grown", s.Start.Format(time.TimeOnly), got, want)
		}
	}
	if n := missing(&c); n != 0 {
		t.Errorf("%d rasters missing after a still image's frame, want none", n)
	}
	morning := sky.At(at(clock.Full, 7, 0, 0), sky.Clear)
	if keyOf(morning) == keyOf(sky.At(now, sky.Clear)) {
		t.Fatalf("premise: the light keys of 07:00 and noon are both %+v", keyOf(morning))
	}
	c.Layer(still(momentOf(morning, now, 0)))
	if n := carrying(&c, keyOf(morning)); n != busy.Kept*heaps {
		t.Errorf("after a light step, a still image's frame draws %d rasters under the new light, want all %d", n, busy.Kept*heaps)
	}
}
