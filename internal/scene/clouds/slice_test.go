package clouds

import (
	"math"
	"reflect"
	"testing"
	"time"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/skyline"
)

func TestTheLoadIsLinearAboveTheFloor(t *testing.T) {
	for _, c := range []struct{ busy, want float32 }{{0.03, 0}, {1, 1}} {
		if u, ok := load(c.busy); !ok || u != c.want {
			t.Errorf("load(%v) = %v, %v, want %v, true", c.busy, u, ok, c.want)
		}
	}
	// Halfway up: float32 rounds (0.515 - 0.03) / 0.97 to 0.49999997, an ulp
	// short of 0.5.
	if u, ok := load(0.515); !ok || u < 0.5-1e-6 || u > 0.5+1e-6 {
		t.Errorf("load(0.515) = %v, %v, want 0.5, true", u, ok)
	}
	for _, share := range []float32{0.0299, float32(math.NaN())} {
		if u, ok := load(share); ok || u != 0 {
			t.Errorf("load(%v) = %v, %v, want 0, false: no cloud", share, u, ok)
		}
	}
}

// A NaN share hangs no cloud and leaves nothing in the cache to draw again each
// frame.
func TestANaNSliceHasNoCloud(t *testing.T) {
	wall := wallAt(t, 140, 84)
	noon := at(clock.Full, 12, 0, 0)
	nan := float32(math.NaN())
	g := geometryOf(officeView(), wall.Axis(), wall.GlassH())
	if m := massesOf(busy.Slice{Start: noon.Now.Add(-busy.SliceSpan), Busy: nan}, g, 1); len(m) != 0 {
		t.Errorf("a NaN share: %d masses, want none", len(m))
	}
	var c Cache
	if l := frame(&c, wall, noon, history(noon.Now, nan)); l != nil || len(c.entries) != 0 {
		t.Errorf("a history of NaN shares: layer %v, %d cache entries, want none", l != nil, len(c.entries))
	}
}

func TestAnIdleSliceHasNoCloud(t *testing.T) {
	wall := wallAt(t, 140, 84)
	g := geometryOf(officeView(), wall.Axis(), wall.GlassH())
	noon := at(clock.Full, 12, 0, 0)
	for _, share := range []float32{0, 0.02, 0.0299} {
		if m := massesOf(busy.Slice{Start: noon.Now.Add(-busy.SliceSpan), Busy: share}, g, 1); len(m) != 0 {
			t.Errorf("share %v: %d masses, want none", share, len(m))
		}
		var c Cache
		if l := frame(&c, wall, noon, history(noon.Now, share)); l != nil {
			t.Errorf("share %v: a history of idle slices draws %d masses, want no layer", share, len(l.masses))
		}
	}
}

// starts is eight slice starts from noon.
func starts() []time.Time {
	out := make([]time.Time, 8)
	for k := range out {
		out[k] = instant(12, 0, 0).Add(time.Duration(k) * busy.SliceSpan)
	}
	return out
}

// The design's "monotonic in it" and "a busier slice gives no fewer cloud
// pixels", by construction: at every step of the load a slice covers every cell
// it covered at the step before, from the narrowest axis measured up (80x60, 21
// columns; the pane at Need() has no sky east of the sign and draws none).
func TestABusierSliceHasNoFewerCloudCells(t *testing.T) {
	for _, size := range []layout.Size{{W: 80, H: 60}, {W: 140, H: 84}, {W: 168, H: 116}, {W: 226, H: 148}} {
		wall := wallAt(t, size.W, size.H)
		for k := range busy.Kept {
			start := instant(12, 0, 0).Add(time.Duration(k) * busy.SliceSpan)
			var was map[cell]bool
			for pct := 3; pct <= 100; pct++ {
				share := float32(pct) / 100
				cells := cellsOf(wall, busy.Slice{Start: start, Busy: share})
				if pct == 5 && len(cells) == 0 {
					t.Errorf("%dx%d %s at 0.05: no cloud cells", size.W, size.H, start.Format(time.TimeOnly))
				}
				for c := range was {
					if !cells[c] {
						t.Errorf("%dx%d %s: (%d,%d) covered at %.2f, not at %.2f", size.W, size.H, start.Format(time.TimeOnly),
							c.x, c.y, float32(pct-1)/100, share)
						break
					}
				}
				was = cells
			}
		}
	}
}

// The design's "full load stays above the city", from the narrowest axis measured
// up.
func TestAFullSliceStaysAboveTheCity(t *testing.T) {
	for _, size := range []layout.Size{{W: 80, H: 60}, {W: 140, H: 84}, {W: 168, H: 116}, {W: 226, H: 148}} {
		wall := wallAt(t, size.W, size.H)
		rows := skyline.ClearRows(officeView(), wall.GlassH())
		for k := range 20 {
			s := busy.Slice{Start: instant(12, 0, 0).Add(time.Duration(k) * busy.SliceSpan), Busy: 1}
			cells := cellsOf(wall, s)
			if len(cells) == 0 {
				t.Errorf("%dx%d slice %d: no cloud cells at a full load", size.W, size.H, k)
			}
			for c := range cells {
				if c.y >= rows {
					t.Errorf("%dx%d slice %d: a cell in row %d, at or below the city's %d", size.W, size.H, k, c.y, rows)
				}
			}
		}
	}
}

// lowest is the lowest row of cells, -1 for none.
func lowest(cells map[cell]bool) int {
	low := -1
	for c := range cells {
		low = max(low, c.y)
	}
	return low
}

func TestALightSliceIsOneWispHighUp(t *testing.T) {
	wall := wallAt(t, 140, 84)
	g := geometryOf(officeView(), wall.Axis(), wall.GlassH())
	for _, start := range starts() {
		s := busy.Slice{Start: start, Busy: 0.05}
		if m := massesOf(s, g, 1); len(m) != 1 || m[0].depth != far {
			t.Errorf("%s: %d masses, want one far", start.Format(time.TimeOnly), len(m))
		}
		if low := lowest(cellsOf(wall, s)); low > 3 {
			t.Errorf("%s: the wisp reaches row %d, want at most 3", start.Format(time.TimeOnly), low)
		}
	}
}

func TestAFullSliceCrowdsItsStretch(t *testing.T) {
	wall := wallAt(t, 140, 84)
	g := geometryOf(officeView(), wall.Axis(), wall.GlassH())
	for _, start := range starts() {
		s := busy.Slice{Start: start, Busy: 1}
		masses := massesOf(s, g, 1)
		if len(masses) != 3 {
			t.Errorf("%s: %d masses, want 3", start.Format(time.TimeOnly), len(masses))
		}
		for i := range masses {
			if masses[i].depth != near {
				t.Errorf("%s: mass %d is depth %d, want near", start.Format(time.TimeOnly), i, masses[i].depth)
			}
		}
		cells := cellsOf(wall, s)
		top := false
		for c := range cells {
			top = top || c.y == 0
		}
		if !top || lowest(cells) < 3 {
			t.Errorf("%s: row 0 covered %v, lowest row %d; want row 0 and row 3 or below", start.Format(time.TimeOnly), top, lowest(cells))
		}
	}
}

// A moment's column is its age along the axis: the east end now, the quarters,
// the west end ten minutes ago, each within the one column its rounding on the
// fixed grid may take, whatever the instant.
func TestAMomentsColumnIsItsAgeAlongTheAxis(t *testing.T) {
	axis := layout.Span{Start: 4, End: 112}
	for step := range 64 {
		now := instant(12, 0, 0).Add(time.Duration(step) * 1300 * time.Millisecond)
		for age, want := range map[time.Duration]int{0: 112, 150 * time.Second: 85, 300 * time.Second: 58, 600 * time.Second: 4} {
			if got := columnOf(axis, now.Add(-age), now); got < want-1 || got > want+1 {
				t.Errorf("at %s, columnOf(%v) of a moment %v old = %d, want %d within one", now.Format(time.StampMilli), axis, age, got, want)
			}
		}
	}
	if got := columnOf(axis, instant(12, 0, 0), instant(12, 0, 0)); got != 112 {
		t.Errorf("the frame's own instant is at column %d, want the east end's 112", got)
	}
}

// The axis of a pane near the widest a frame paints still lays a moment by its
// age, whatever int's size: counted from the epoch its columns pass 2^31 from
// some 718 on, which a 32-bit int (GOARCH=386 or arm) would fold onto one column.
func TestAWideAxisLaysAMomentByItsAge(t *testing.T) {
	axis := layout.Span{Start: 31, End: 971}
	now := instant(12, 0, 0)
	for _, age := range []time.Duration{0, 150 * time.Second, 300 * time.Second, 600 * time.Second} {
		want := axis.End - int(math.Round(float64(axis.Len())*age.Seconds()/busy.Window.Seconds()))
		if got := columnOf(axis, now.Add(-age), now); got < want-1 || got > want+1 {
			t.Errorf("columnOf(%v) of a moment %v old = %d, want %d within one", axis, age, got, want)
		}
	}
}

func TestTheAxisKeepsTheMotionsBeat(t *testing.T) {
	noon := instant(12, 0, 0)
	for _, c := range []struct {
		m        clock.Motion
		at, want time.Duration
	}{
		{clock.Full, 130 * time.Millisecond, 125 * time.Millisecond},
		{clock.Calm, 730 * time.Millisecond, 500 * time.Millisecond},
		{clock.Still, 14900 * time.Millisecond, 0},
		{clock.Still, 15 * time.Second, 15 * time.Second},
	} {
		if got := axisNow(c.m.Timing(noon.Add(c.at))); !got.Equal(noon.Add(c.want)) {
			t.Errorf("%v at noon+%v: axisNow = %s, want noon+%v", c.m, c.at, got.Format(time.StampMilli), c.want)
		}
	}
}

// A new slice grows in over growFor after it closes, in growSteps steps on the
// axis's beat, and shows whole at once under still.
func TestGrowthKeepsToItsSteps(t *testing.T) {
	end := instant(12, 0, 0)
	s := busy.Slice{Start: end.Add(-busy.SliceSpan), Busy: 1}
	for _, c := range []struct {
		after time.Duration
		want  float32
	}{
		{0, 0},
		{499 * time.Millisecond, 0},
		{500 * time.Millisecond, 0.125},
		{3999 * time.Millisecond, 0.875},
		{4 * time.Second, 1},
		{10 * time.Second, 1},
	} {
		if got := grownOf(s, clock.Full.Timing(end.Add(c.after))); got != c.want {
			t.Errorf("on Full, %v after the slice closed: grownOf = %v, want %v", c.after, got, c.want)
		}
	}
	if got := grownOf(s, clock.Still.Timing(end)); got != 1 {
		t.Errorf("under still, as the slice closes: grownOf = %v, want 1", got)
	}
}

// A slice that has not grown yet shows its first heap's smallest visible dome,
// at the depth of its full load.
func TestAGrowingSliceKeepsItsDepth(t *testing.T) {
	wall := wallAt(t, 140, 84)
	g := geometryOf(officeView(), wall.Axis(), wall.GlassH())
	for _, start := range starts() {
		s := busy.Slice{Start: start, Busy: 1}
		masses := massesOf(s, g, 0)
		if len(masses) != 1 || masses[0].depth != near {
			t.Errorf("%s: %d masses, want one near", start.Format(time.TimeOnly), len(masses))
			continue
		}
		first := heapsOf(start, g)[0]
		if want := first.shown(first.least, near); !reflect.DeepEqual(masses[0], want) {
			t.Errorf("%s: the mass is not its first heap's %d least groups", start.Format(time.TimeOnly), first.least)
		}
	}
}
