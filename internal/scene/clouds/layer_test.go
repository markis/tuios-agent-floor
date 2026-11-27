package clouds

import (
	"maps"
	"math"
	"reflect"
	"testing"
	"time"

	"tuios-office/internal/busy"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/outside"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/skyline"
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
	drawn = bySlice(frame(&c, wall, now, grown))
	for _, s := range grown {
		if got, want := len(drawn[s.Start.Unix()]) > 0, !s.End().After(now.Now); got != want {
			t.Errorf("paused at noon, the slice ending %s drawn %v, want %v", s.End().Format(time.TimeOnly), got, want)
		}
	}
}

func TestACloudKeepsItsShapeAsItDrifts(t *testing.T) {
	wall := wallAt(t, 140, 84)
	axis := wall.Axis()
	then := at(clock.Full, 12, 0, 0)
	later := clock.Full.Timing(then.Now.Add(20 * time.Second))
	cpu := history(then.Now, 1)
	var first, second Cache
	before, after := bySlice(frame(&first, wall, then, cpu)), bySlice(frame(&second, wall, later, cpu))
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
	first := frame(&c, wall, at(clock.Still, 12, 0, 1), cpu)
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
	l := frame(&c, wall, now, cpu)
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
		for y := range skyline.ClearRows(wall.GlassH()) {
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
		l := frame(&c, wall, now, history(now.Now, 1))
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

// carrying is how many of c's entries were drawn under key.
func carrying(c *Cache, key lightKey) int {
	n := 0
	for _, e := range c.entries {
		if e.light == key {
			n++
		}
	}
	return n
}

// Decision 7: a light step redraws redrawBudget slices a frame, newest first; a
// new slice is drawn in its frame whatever the budget.
func TestALightStepRedrawsAtMostFourSlicesAFrame(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	dawn, morning := sky.At(at(clock.Full, 6, 0, 0), sky.Clear), sky.At(at(clock.Full, 7, 0, 0), sky.Clear)
	before, after := keyOf(dawn), keyOf(morning)
	if before == after {
		t.Fatalf("premise: the light keys of 06:00 and 07:00 are both %+v", before)
	}
	under := func(s sky.Sky, cpu []busy.Slice) *Input {
		return &Input{Moment: momentOf(s, now, 0), Wall: wall, CPU: cpu}
	}
	cpu := history(now.Now, 1)
	var c Cache
	c.Layer(under(dawn, cpu))
	if n := carrying(&c, before); n != busy.Kept {
		t.Fatalf("the first frame draws %d slices under its light, want %d", n, busy.Kept)
	}
	for f := 2; f <= 11; f++ {
		c.Layer(under(morning, cpu))
		if n, want := carrying(&c, after), min((f-1)*redrawBudget, busy.Kept); n != want {
			t.Errorf("after frame %d, %d entries carry the new light, want %d", f, n, want)
		}
		if f == 2 {
			for _, s := range cpu[busy.Kept-redrawBudget:] {
				if e := c.entries[s.Start.UnixNano()]; e == nil || e.light != after {
					t.Errorf("after frame 2, the slice of %s waits; the newest go first", s.Start.Format(time.TimeOnly))
				}
			}
		}
	}

	var d Cache
	d.Layer(under(dawn, cpu[:busy.Kept-1]))
	d.Layer(under(morning, cpu))
	if e := d.entries[cpu[busy.Kept-1].Start.UnixNano()]; e == nil || e.light != after {
		t.Error("a slice new in a light step's frame is not drawn under the new light")
	}
	if n := carrying(&d, after); n != 1+redrawBudget {
		t.Errorf("%d entries carry the new light, want the new slice and %d more", n, redrawBudget)
	}
}

// The design's "every floor's windows show the same sky".
func TestEveryFloorShowsTheSameClouds(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	s := sky.At(now, sky.Clear)
	cpu := history(now.Now, 0.6)
	var ground, top Cache
	a := ground.Layer(&Input{Moment: momentOf(s, now, 0), Wall: wall, CPU: cpu})
	b := top.Layer(&Input{Moment: momentOf(s, now, 1), Wall: wall, CPU: cpu})
	if a == nil || !reflect.DeepEqual(a, b) {
		t.Error("the ground floor and the top floor show different clouds")
	}
}

// never is a front where nothing stands.
func never(_, _ int) bool { return false }

// painted is what wall's windows show of l, their glass all c behind it.
func painted(l *Layer, wall outside.Wall, c pix.RGB, front func(x, gy int) bool) []outside.View {
	views := outside.Plain(wall, c)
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
	l := frame(&c, wall, now, history(now.Now, 1))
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
	nilLayer.Paint(&outside.Plain(wall, plain)[0], never)
}

func TestNoonCloudsWearTheDaysTones(t *testing.T) {
	wall := wallAt(t, 140, 84)
	now := at(clock.Full, 12, 0, 0)
	if key := keyOf(sky.At(now, sky.Clear)); key != (lightKey{}) {
		t.Fatalf("premise: noon's light key is %+v, want night 0, sunset 0", key)
	}
	var c Cache
	l := frame(&c, wall, now, history(now.Now, 1))
	tones := mixed(1, 0, 0).tones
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
