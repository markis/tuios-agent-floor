package tui

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/floor"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The office of live agents: the floor keys, the floor that shows, the desks each floor has
// at the screen's size, and what an hour of frames leaves behind.

// liveOffice is an office of live, still and under a clear sky.
func liveOffice(t *testing.T, live Live) *Office {
	t.Helper()
	return NewOffice(worldtest.Office(), normal, clock.Still, live)
}

// showing is a Live of whatever *at holds as each frame is painted.
func showing(at **agent.Scene) Live {
	return Live{Scene: func() *agent.Scene { return *at }}
}

// footerText is what f's footer reads.
func footerText(f *Frame) string {
	var b strings.Builder
	for _, s := range f.Footer {
		b.WriteString(s.Glyphs())
	}
	return b.String()
}

// steps runs an App whose floor keys tell how far they go, and types each of keys at it with
// sentinel after it: what each pair does is the next len(want) steps, which it returns.
func steps(t *testing.T, sentinel string, keys []string, want []int) [][]int {
	t.Helper()
	s, mt := newTestScreen(t, 20, 10, screenOptions()...)
	a := NewApp(s, (&fakePainter{}).paint, newClock().now)
	went := make(chan int, 64)
	a.OnFloorKey(func(by int) { went <- by })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	out := make([][]int, len(keys))
	for i, k := range keys {
		mt.SendRaw([]byte(k))
		mt.SendRaw([]byte(sentinel))
		for range want {
			select {
			case by := <-went:
				out[i] = append(out[i], by)
			case <-time.After(2 * time.Second):
				t.Fatalf("%q: %v, and no more", k, out[i])
			}
		}
	}
	select {
	case by := <-went:
		t.Errorf("a step of %d after them all", by)
	case <-time.After(100 * time.Millisecond):
	}
	return out
}

// The floor keys go one floor up or down whatever modifiers they are typed with, Ctrl
// included, which tcell tells as keys of their own; no other key does.
func TestFloorKeysStepWhateverTheirModifiers(t *testing.T) {
	up := []string{"\x1b[5~", "\x1b[A", "k", "\x1b[1;2A", "\x1b[1;5A", "\x1b[5;5~", "\x1bk", "\x0b"}
	down := []string{"\x1b[6~", "\x1b[B", "j", "\x1b[1;2B", "\x1b[1;3B", "\x1b[6;2~", "\x1bj", "\x0a"}
	for i, got := range steps(t, "\x1b[6~", up, []int{1, -1}) {
		if !slices.Equal(got, []int{1, -1}) {
			t.Errorf("%q steps %v, want [1] and the sentinel", up[i], got)
		}
	}
	for i, got := range steps(t, "\x1b[5~", down, []int{-1, 1}) {
		if !slices.Equal(got, []int{-1, 1}) {
			t.Errorf("%q steps %v, want [-1] and the sentinel", down[i], got)
		}
	}
	unbound := []string{"\r", "h", "l", "z", "K", "J", "\x1b[C", "\x1b[D", "f", "t", "?", "\t", "m", "+", "-"}
	for i, got := range steps(t, "\x1b[5~", unbound, []int{1}) {
		if !slices.Equal(got, []int{1}) {
			t.Errorf("%q steps %v, want only the sentinel", unbound[i], got)
		}
	}
}

// A building's floor of one, two and three agents.
func building() *agent.Scene {
	return officeOf(idleAt("g0", 0, 0), idleAt("f0", 1, 0), idleAt("f1", 1, 1), idleAt("t0", 2, 0), idleAt("t1", 2, 1), idleAt("t2", 2, 2))
}

// The floor keys move between floors and stay put at the ends; the floor shown is drawn,
// footer and all. A floor that empties falls back to the top one that is left.
func TestTheFloorShownStaysInTheBuilding(t *testing.T) {
	office := building()
	o := liveOffice(t, showing(&office))
	shown := func(what, floor string, badges int) {
		t.Helper()
		f := o.Paint(140, 43, t0)
		if !f.OK || !strings.Contains(footerText(&f), floor) || len(f.Text.Badges) != badges {
			t.Errorf("%s: the footer reads %q, %d badges; want %q and %d", what, footerText(&f), len(f.Text.Badges), floor, badges)
		}
	}
	shown("at first", " F1/3 [↑↓]", 1)
	for _, step := range []struct {
		by     int
		floor  string
		badges int
	}{{-1, " F1/3 ", 1}, {1, " F2/3 ", 2}, {1, " F3/3 ", 3}, {1, " F3/3 ", 3}, {-1, " F2/3 ", 2}, {1, " F3/3 ", 3}} {
		o.Step(step.by)
		shown(fmt.Sprintf("a step of %d", step.by), step.floor, step.badges)
	}
	office = officeOf(idleAt("g0", 0, 0), idleAt("f0", 1, 0), idleAt("f1", 1, 1))
	shown("the top floor empties", " F2/2 ", 2)
	o.Step(1)
	shown("over the top", " F2/2 ", 2)
	office = officeOf(idleAt("g0", 0, 0))
	if f := o.Paint(140, 43, t0); strings.Contains(footerText(&f), "F1") || len(f.Text.Badges) != 1 {
		t.Errorf("a building of one floor: %q, %d badges", footerText(&f), len(f.Text.Badges))
	}
	o.Step(1)
	if f := o.Paint(140, 43, t0); len(f.Text.Badges) != 1 {
		t.Errorf("a building of one floor goes up to %d badges", len(f.Text.Badges))
	}
}

// Typed at a running App, a floor key changes the floor that it paints.
func TestAFloorKeyReachesTheOffice(t *testing.T) {
	office := building()
	s, mt := newTestScreen(t, 140, 44, screenOptions()...)
	o := liveOffice(t, showing(&office))
	a := NewApp(s, o.Paint, newClock().now)
	a.OnFloorKey(o.Step)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	defer func() { cancel(); <-done }()
	eventually(t, "the ground floor", func() bool { return strings.Contains(cellText(mt, 43, 140), " F1/3 ") })
	mt.SendRaw([]byte("k"))
	eventually(t, "the floor above", func() bool { return strings.Contains(cellText(mt, 43, 140), " F2/3 ") })
}

// Paused, time stands still and the agents do not: each frame takes the newest scene.
func TestAPausedOfficeStillTakesTheNewestScene(t *testing.T) {
	office := officeOf(idleAt("g0", 0, 0))
	s, mt := newTestScreen(t, 140, 44, screenOptions()...)
	clk := &fakeClock{t: t0}
	var seen []time.Time
	o := liveOffice(t, showing(&office))
	a := NewApp(s, func(cols, rows int, now time.Time) Frame {
		seen = append(seen, now)
		return o.Paint(cols, rows, now)
	}, clk.now)
	a.paint()
	a.paused, a.frozenAt = true, clk.now()
	clk.advance(time.Minute)
	office = officeOf(idleAt("g0", 0, 0), idleAt("g1", 0, 1))
	a.paint()
	if got := cellText(mt, 43, 140); !strings.HasPrefix(got, " 2 · ○2 I ") || !seen[1].Equal(t0) {
		t.Errorf("paused, the footer reads %q at %v", got, seen[1])
	}
}

// The source's warning takes the footer, over an office or under the notice.
func TestTheFooterShowsTheSourcesWarning(t *testing.T) {
	o := liveOffice(t, Live{Warning: func() string { return "tuios went away — retrying" }})
	const whole = " ⚠ tuios went away — retrying "
	for _, tc := range []struct {
		cols, rows int
		ok         bool
		begins     string
	}{{140, 43, true, whole}, {40, 11, false, whole}} {
		f := o.Paint(tc.cols, tc.rows, t0)
		if got := footerText(&f); f.OK != tc.ok || !strings.HasPrefix(got, tc.begins) || !strings.HasSuffix(got, FooterAlertKeys) {
			t.Errorf("%dx%d: drawn %v, the footer reads %q", tc.cols, tc.rows, f.OK, got)
		}
	}
}

// No warning, or none yet, is no warning tier.
func TestNoWarningLeavesTheFooterToTheCounts(t *testing.T) {
	for name, live := range map[string]Live{
		"no function": {},
		"empty":       {Warning: func() string { return "" }},
	} {
		f := liveOffice(t, live).Paint(140, 43, t0)
		if got := footerText(&f); strings.Contains(got, "⚠") {
			t.Errorf("%s: the footer reads %q", name, got)
		}
	}
}

// told is a Live's Seats that keeps what it is told.
type told struct{ caps [][agent.MaxFloors]int }

func (s *told) seats(caps *[agent.MaxFloors]int) { s.caps = append(s.caps, *caps) }

// What a terminal of a size seats as the office starts is Capacities' of it, of the area that an
// App paints and at most the most desks a floor; where no office fits, those of the smallest
// terminal that holds one, which the notice names, so that whoever comes is seated and counted.
// The source starts with them, so the first frame at that size tells them to nobody again: only a
// frame of another size does, and then one of that size again.
func TestTheBootCapacitiesAreNotToldAgain(t *testing.T) {
	need := Need(worldtest.Office().Pack, "")
	for _, tc := range []struct {
		cols, rows, most int
		fits             bool
	}{{226, 75, 0, true}, {168, 60, 0, true}, {168, 60, 3, true}, {need.X, need.Y, 0, true}, {40, 12, 0, false}, {40, 10, 3, false}} {
		var seats told
		o := liveOffice(t, Live{Seats: seats.seats, MostDesks: tc.most})
		boot := o.Boot(tc.cols, tc.rows)
		first := Capacities(worldtest.Office().Pack, tc.cols, tc.rows, tc.most, "")
		if !tc.fits {
			first = Capacities(worldtest.Office().Pack, need.X, need.Y, tc.most, "")
		}
		if boot != first {
			t.Errorf("%+v: it boots with %v, want %v", tc, boot, first)
		}
		f := o.Paint(tc.cols, tc.rows-FooterRows, t0)
		if len(seats.caps) != 0 || f.OK != tc.fits {
			t.Errorf("%+v: it boots with %v, and the first frame, drawn %v, tells %v", tc, boot, f.OK, seats.caps)
		}
		for _, n := range boot {
			if tc.most > 0 && n > tc.most || n == 0 {
				t.Errorf("%+v: %v", tc, boot)
			}
		}
		other := Capacities(worldtest.Office().Pack, 120, 40, tc.most, "")
		o.Paint(120, 39, t0)
		o.Paint(tc.cols, tc.rows-FooterRows, t0)
		want := [][agent.MaxFloors]int{other, boot}
		if !f.OK {
			want = want[:1]
		}
		if !slices.Equal(seats.caps, want) {
			t.Errorf("%+v: another size, then the first, tell %v, want %v", tc, seats.caps, want)
		}
	}
	// A terminal past what an App paints is seated as the most it paints.
	most := floor.Capacities(worldtest.Office().Pack, layout.Full(maxCols, (maxRows-FooterRows)*2), 0, "")
	if huge := Capacities(worldtest.Office().Pack, 5000, 3000, 0, ""); huge != most || huge[0] == 0 {
		t.Errorf("a huge terminal seats %v, the largest an App paints %v", huge, most)
	}
}

// The desks are told after a frame of an office at a size that the last one told was not of;
// a terminal too small for one tells none.
func TestAResizeTellsTheDesksOnceAnOfficeFits(t *testing.T) {
	var seats told
	o := liveOffice(t, Live{Seats: seats.seats})
	big, small := Capacities(worldtest.Office().Pack, 226, 75, 0, ""), Capacities(worldtest.Office().Pack, 168, 60, 0, "")
	for i, tc := range []struct {
		cols, rows int
		want       [][agent.MaxFloors]int
	}{
		{226, 74, [][agent.MaxFloors]int{big}},
		{226, 74, [][agent.MaxFloors]int{big}},
		{30, 10, [][agent.MaxFloors]int{big}},
		{168, 59, [][agent.MaxFloors]int{big, small}},
		{30, 10, [][agent.MaxFloors]int{big, small}},
		{168, 59, [][agent.MaxFloors]int{big, small}},
		{226, 74, [][agent.MaxFloors]int{big, small, big}},
	} {
		o.Paint(tc.cols, tc.rows, t0.Add(time.Duration(i)*FrameInterval))
		if !slices.Equal(seats.caps, tc.want) {
			t.Fatalf("frame %d at %dx%d: told %v, want %v", i, tc.cols, tc.rows, seats.caps, tc.want)
		}
	}
}

// reseating is a source that takes the desks it is told of at once.
type reseating struct {
	scene *agent.Scene
	shown []*agent.Scene
}

func (r *reseating) newest() *agent.Scene {
	r.shown = append(r.shown, r.scene)
	return r.scene
}

func (r *reseating) seats(caps *[agent.MaxFloors]int) {
	if *caps == r.scene.Caps {
		return // as the source's: the same layout changes nothing
	}
	next := r.scene.Clone()
	next.SetCapacities(caps, t0)
	r.scene = next
}

// After a resize, the first frame at the new size is of the scene before it, and tells the new
// desks; the second has every agent at a desk the new layout has, and draws each of the floor's.
func TestAgentsTakeTheNewLayoutsDesksWithinTwoFrames(t *testing.T) {
	caps := Capacities(worldtest.Office().Pack, 226, 75, 0, "")
	feed := &reseating{scene: agent.NewScene(&caps)}
	for i := range 40 {
		s := idleAt(fmt.Sprintf("a%02d", i), 0, 0)
		s.Desk = nil
		feed.scene.Agents[s.ID] = s
	}
	feed.scene.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return nil })
	o := liveOffice(t, Live{Scene: feed.newest, Seats: feed.seats})
	o.Paint(226, 74, t0)
	smaller := Capacities(worldtest.Office().Pack, 120, 40, 0, "")
	if smaller[0] >= caps[0] {
		t.Fatalf("premise: %v seats no fewer than %v", smaller, caps)
	}
	first := o.Paint(120, 39, t0.Add(FrameInterval))
	second := o.Paint(120, 39, t0.Add(2*FrameInterval))
	if len(feed.shown) != 3 || feed.shown[1] != feed.shown[0] {
		t.Fatalf("premise: the first frame at the new size is of the scene before it")
	}
	newest := feed.shown[2]
	onFloor := 0
	for _, s := range newest.Agents {
		if s.Desk == nil || s.Desk.Index >= smaller[s.Desk.Floor] {
			t.Errorf("%s sits at %+v, of %v", s.ID, s.Desk, smaller)
		} else if s.Desk.Floor == 0 {
			onFloor++
		}
	}
	if len(first.Text.Badges) != smaller[0] || len(second.Text.Badges) != onFloor || onFloor != smaller[0] {
		t.Errorf("%d and %d badges, of %d agents at the ground floor's %d desks",
			len(first.Text.Badges), len(second.Text.Badges), onFloor, smaller[0])
	}
	if want := fmt.Sprintf(" F1/%d ", floor.Count(newest)); !strings.Contains(footerText(&second), want) {
		t.Errorf("the footer reads %q, want %q", footerText(&second), want)
	}
}

// An hour of frames at a frame every six seconds, in two windows of half an hour, with agents
// coming and going and the floor changing: what the App and its office keep is no more after the
// second than after the first, give or take 2 MiB. A frame of 226x148 pixels is about 100 KB, so a
// leak of a frame each is 30 MB a window, and one of 16 KB each is 4.8 MB.
func TestAnHourOfFramesKeepsNoMore(t *testing.T) {
	s, _ := newTestScreen(t, 226, 75, screenOptions()...)
	clk := &fakeClock{t: t0}
	office := agent.UniformScene(20)
	born := 0
	arrive := func() {
		sl := idleAt(fmt.Sprintf("n%05d", born), 0, 0)
		sl.Desk = nil
		office.Agents[sl.ID] = sl
		born++
	}
	for range 60 {
		arrive()
	}
	o := liveOffice(t, showing(&office))
	a := NewApp(s, o.Paint, clk.now)
	frame := func(i int) {
		if i%10 == 0 {
			next := office.Clone()
			for _, sl := range next.Sorted()[:6] {
				delete(next.Agents, sl.ID)
			}
			office = next
			for range 6 {
				arrive()
			}
			office.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return nil })
		}
		if i%50 == 0 {
			o.Step(1 - 2*(i/50%2))
		}
		a.paint()
		clk.advance(6 * time.Second)
	}
	const window = int(30 * time.Minute / (6 * time.Second))
	for i := range 60 {
		frame(i)
	}
	var kept [2]uint64
	for w := range kept {
		for i := range window {
			frame(i)
		}
		kept[w] = heap()
	}
	t.Logf("the heap holds %d bytes after the first half hour, %d after the second", kept[0], kept[1])
	if kept[1] > kept[0]+2<<20 {
		t.Errorf("the heap grew from %d to %d bytes in half an hour of frames", kept[0], kept[1])
	}
}

// heap is what the heap holds after a collection.
func heap() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}
