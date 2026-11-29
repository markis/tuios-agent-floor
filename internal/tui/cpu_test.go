package tui

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func TestPaintAsksForTheCPUOnceAFrame(t *testing.T) {
	calls := 0
	o := liveOffice(t, Live{CPU: func() []busy.Slice { calls++; return nil }})
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	for i := range 3 {
		o.Paint(140, 43, now.Add(time.Duration(i)*time.Second))
	}
	if calls != 3 {
		t.Errorf("the CPU was asked for %d times in three frames", calls)
	}
	if f := liveOffice(t, Live{}).Paint(140, 43, now); !f.OK {
		t.Error("an office with no CPU does not paint")
	}
}

// fullLoadAt is forty closed slices at full load, the last ending at end.
func fullLoadAt(end time.Time) []busy.Slice {
	last := end.Truncate(busy.SliceSpan)
	out := make([]busy.Slice, 40)
	for i := range out {
		out[i] = busy.Slice{Start: last.Add(time.Duration(i-40) * busy.SliceSpan), Busy: 1}
	}
	return out
}

func TestTheOfficeShowsTheCPUInItsWindows(t *testing.T) {
	start := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	const cols, rows = 140, 43
	load := fullLoadAt(start)
	with := liveOffice(t, Live{CPU: func() []busy.Slice { return load }}).Paint(cols, rows, start)
	without := liveOffice(t, Live{}).Paint(cols, rows, start)
	if !with.OK || !without.OK {
		t.Fatal("the office does not paint")
	}
	s, ok := blueprint.Scene(worldtest.Office().Pack, "", layout.Full(cols, rows*2), 0, nil)
	if !ok {
		t.Fatal("no layout")
	}
	wall := outside.WallOf(s)
	glass := func(x, y int) bool {
		for _, b := range wall.Bays {
			g := b.GlassBox(wall.Rows())
			if x >= g.X && x < g.Right() && y >= g.Y && y < g.Bottom() {
				return true
			}
		}
		return false
	}
	inside := false
	for y := range with.Pixels.H() {
		for x := range with.Pixels.W() {
			if with.Pixels.At(x, y) == without.Pixels.At(x, y) {
				continue
			}
			if !glass(x, y) {
				t.Fatalf("(%d,%d) outside the glass differs", x, y)
			}
			inside = true
		}
	}
	if !inside {
		t.Error("the CPU draws nothing in the windows")
	}
}

// The design's "a pause (p) freezes the clouds": while the frame's instant is held, the
// sampler goes on, and each slice it closes pushes the oldest out of the newest forty. A
// frame at the held instant keeps the history its first frame read. The clouds of that
// history fill in a few masses a frame, so the paints first catch up, then hold.
func TestAPauseHoldsTheClouds(t *testing.T) {
	held := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	calls := 0
	o := liveOffice(t, Live{CPU: func() []busy.Slice {
		calls++
		// Five minutes more of the sampler's for each call: the newest forty, as Recorder keeps them.
		return fullLoadAt(held.Add(time.Duration(calls-1) * 5 * time.Minute))
	}})
	first := o.Paint(140, 43, held)
	if !first.OK {
		t.Fatal("the office does not paint")
	}
	// paint until two paints in a row show the same clouds: the sky is whole
	for fills := 1; ; fills++ {
		if fills > 30 {
			t.Fatal("after 30 paints at the held instant, the clouds still fill in")
		}
		next := o.Paint(140, 43, held)
		if slices.Equal(next.Pixels.Pix(), first.Pixels.Pix()) {
			break
		}
		first = next
	}
	for i := range 3 {
		if f := o.Paint(140, 43, held); !slices.Equal(f.Pixels.Pix(), first.Pixels.Pix()) {
			t.Fatalf("paint %d at the held instant, once the sky is whole, shows other clouds", i+1)
		}
	}
	if calls != 1 {
		t.Errorf("the CPU was asked for %d times at one instant, want once", calls)
	}
	o.Paint(140, 43, held.Add(time.Second))
	if calls != 2 {
		t.Errorf("the CPU was asked for %d times once the instant moved, want twice", calls)
	}
}
