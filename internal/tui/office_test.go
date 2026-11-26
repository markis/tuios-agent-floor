package tui

import (
	"image"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"tuios-office/internal/scene"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
)

var bundled = sync.OnceValues(art.LoadBundled)

func testPainter(t *testing.T, th *theme.Theme, m clock.Motion, w sky.Policy) Painter {
	t.Helper()
	p, err := bundled()
	if err != nil {
		t.Fatal(err)
	}
	return NewOffice(scene.NewEngine(p), th, m, w, Live{}).Paint
}

func TestPainterAsksForTwoPixelRowsPerCell(t *testing.T) {
	paint := testPainter(t, theme.ByName("normal"), clock.Full, sky.ByClock())
	f := paint(168, 58, time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC))
	if !f.OK || f.Pixels.W() != 168 || f.Pixels.H() != 116 {
		t.Fatalf("ok %v, buffer %dx%d, want 168x116", f.OK, f.Pixels.W(), f.Pixels.H())
	}
}

func TestPainterTooSmallNamesTheSizeItNeeds(t *testing.T) {
	paint := testPainter(t, theme.ByName("normal"), clock.Full, sky.ByClock())
	need := Need()
	for _, size := range []image.Point{{60, 20}, {need.X - 1, 200}, {300, need.Y - FooterRows - 1}} {
		f := paint(size.X, size.Y, time.Time{})
		if f.OK || f.Pixels != nil || f.Need != need || f.NoticeInk != theme.ByName("normal").UI.TooltipDim {
			t.Errorf("%v: ok %v, need %v, notice in %v, want not ok and %v in tooltip_dim", size, f.OK, f.Need, f.NoticeInk, need)
		}
	}
	if f := paint(need.X, need.Y-FooterRows, time.Time{}); !f.OK {
		t.Errorf("exactly %v is too small", need)
	}
}

func TestAppShowsTheOfficeAtExactlyNeedAndTheNoticeBelow(t *testing.T) {
	need := Need()
	for _, tc := range []struct {
		cols, rows int
		office     bool
	}{{need.X, need.Y, true}, {need.X - 1, need.Y, false}, {need.X, need.Y - 1, false}} {
		s, mt := newTestScreen(t, tc.cols, tc.rows, screenOptions()...)
		paint := testPainter(t, theme.ByName("normal"), clock.Still, sky.ByClock())
		a := NewApp(s, paint, time.Now)
		a.paint()
		notice := false
		for y := range tc.rows {
			if strings.Contains(cellText(mt, y, tc.cols), "small") {
				notice = true
			}
		}
		if notice == tc.office {
			t.Errorf("%dx%d: notice shown %v, office wanted %v", tc.cols, tc.rows, notice, tc.office)
		}
	}
}

func TestPainterFollowsNow(t *testing.T) {
	paint := testPainter(t, theme.ByName("normal"), clock.Full, sky.ByClock())
	at := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	a := paint(168, 58, at).Pixels
	b := paint(168, 58, at).Pixels
	if !slices.Equal(a.Pix(), b.Pix()) {
		t.Fatal("the same instant painted two different offices")
	}
	c := paint(168, 58, at.Add(3*time.Hour+7*time.Second)).Pixels
	if slices.Equal(a.Pix(), c.Pix()) {
		t.Fatal("three hours later looks the same: the painter ignores now")
	}
}

// The office is live: an empty one is lit as it opens and dims once nobody has been
// in it for 5 s.
func TestPainterDimsAnOfficeLeftEmpty(t *testing.T) {
	paint := testPainter(t, theme.ByName("normal"), clock.Still, sky.Forced(sky.Clear))
	at := time.Date(2026, 1, 2, 23, 0, 0, 0, time.UTC)
	first := paint(168, 58, at).Pixels
	held := paint(168, 58, at.Add(4999*time.Millisecond)).Pixels
	dimmed := paint(168, 58, at.Add(12*time.Second)).Pixels
	if !slices.Equal(held.Pix(), first.Pix()) {
		t.Error("the office dims before its 5 s are over")
	}
	if slices.Equal(dimmed.Pix(), first.Pix()) {
		t.Error("the office stays lit with nobody in it")
	}
}

// The office tells the time of the instant's own zone, outside and on the wall
// clock. Twelve hours apart the clock's hands agree and the sky does not; on a
// moonless night four hours apart the sky agrees and the hands do not. So a UTC
// anywhere on the way to either fails one of the two.
func TestOneInstantInTwoZonesPaintsTwoOffices(t *testing.T) {
	paint := testPainter(t, theme.ByName("normal"), clock.Still, sky.Forced(sky.Clear))
	s, ok := layout.Compute(layout.Full(168, 116), nil, layout.FloorSeed(0))
	if !ok {
		t.Fatal("168x116 does not lay out")
	}
	var dial layout.Bounds
	for _, f := range s.Fixtures() {
		if f.Kind == layout.FixtureClock {
			dial = f.Visual
		}
	}
	if dial.W == 0 {
		t.Fatal("no wall clock at 168x116")
	}
	painted := func(at time.Time, hoursEast int) *pix.Buffer {
		f := paint(168, 58, at.In(time.FixedZone("", hoursEast*3600)))
		if !f.OK {
			t.Fatal("too small")
		}
		return f.Pixels
	}

	noon := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	if d := differing(painted(noon, 0), painted(noon, 12), dial); d.elsewhere == 0 {
		t.Error("noon and midnight look the same: the sky ignores the zone")
	}
	// At new moon one hour of deep night looks like another.
	late := time.Date(2026, 1, 18, 22, 0, 0, 0, time.UTC)
	d := differing(painted(late, 0), painted(late, 4), dial)
	if d.onDial == 0 {
		t.Error("the wall clock reads the same in two zones: it ignores the zone")
	}
	if d.elsewhere != 0 {
		t.Errorf("%d pixels off the clock differ between 22:00 and 02:00, so this says nothing about the clock", d.elsewhere)
	}
}

// difference is how many pixels of two frames differ, on the clock's dial and off
// it.
type difference struct{ onDial, elsewhere int }

func differing(a, b *pix.Buffer, dial layout.Bounds) difference {
	var d difference
	for y := range a.H() {
		for x := range a.W() {
			switch {
			case a.At(x, y) == b.At(x, y):
			case x >= dial.X && x < dial.Right() && y >= dial.Y && y < dial.Bottom():
				d.onDial++
			default:
				d.elsewhere++
			}
		}
	}
	return d
}

func TestPausedAppPaintsTheOfficeOfOneInstant(t *testing.T) {
	s, _ := newTestScreen(t, 168, 59, screenOptions()...)
	clk := &fakeClock{t: time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)}
	paint := testPainter(t, theme.ByName("normal"), clock.Full, sky.ByClock())
	var bufs []*pix.Buffer
	a := NewApp(s, func(c, r int, now time.Time) Frame {
		f := paint(c, r, now)
		bufs = append(bufs, f.Pixels)
		return f
	}, clk.now)
	a.paint()
	a.paused, a.frozenAt = true, clk.now()
	clk.advance(3*time.Hour + 7*time.Second)
	a.paint()
	if len(bufs) != 2 || !slices.Equal(bufs[0].Pix(), bufs[1].Pix()) {
		t.Fatal("the office moved while paused")
	}
	a.paused = false
	a.paint()
	if slices.Equal(bufs[0].Pix(), bufs[2].Pix()) {
		t.Fatal("the office stayed put after resuming")
	}
}
