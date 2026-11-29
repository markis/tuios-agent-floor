package tui

import (
	"context"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/pix"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

type paintCall struct {
	cols, rows int
	now        time.Time
}

// fakePainter records its calls and returns a one-color buffer, or a "too
// small" verdict when tooSmall is set.
type fakePainter struct {
	mu       sync.Mutex
	calls    []paintCall
	tooSmall bool
	color    pix.RGB
}

func (f *fakePainter) paint(cols, rows int, now time.Time) Frame {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, paintCall{cols, rows, now})
	if f.tooSmall {
		return Frame{Need: image.Pt(120, 30)}
	}
	return Frame{Pixels: pix.NewBuffer(cols, rows*2, f.color), OK: true}
}

func (f *fakePainter) snapshot() []paintCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]paintCall(nil), f.calls...)
}

// fakeClock advances only when told to.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func newClock() *fakeClock { return &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)} }

// harness runs an App on its own goroutine and reports Run's result.
type harness struct {
	t      *testing.T
	s      tcell.Screen
	mt     vt.MockTerm
	app    *App
	paint  *fakePainter
	clock  *fakeClock
	cancel context.CancelFunc
	// end ends Run's context with a cause.
	end  context.CancelCauseFunc
	done chan error
}

func startApp(t *testing.T, cols, rows int, wrap func(tcell.Screen) tcell.Screen) *harness {
	t.Helper()
	mt := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(cols), Y: vt.Row(rows)}, vt.MockOptColors(1<<24))
	s, err := tcell.NewTerminfoScreenFromTty(mt, screenOptions()...)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	scr := s
	if wrap != nil {
		scr = wrap(s)
	}
	h := &harness{t: t, s: s, mt: mt, paint: &fakePainter{color: pix.RGB{R: 9, G: 8, B: 7}}, clock: newClock()}
	h.app = NewApp(scr, h.paint.paint, h.clock.now)
	ctx, end := context.WithCancelCause(context.Background())
	cancel := func() { end(nil) }
	h.cancel, h.end = cancel, end
	t.Cleanup(cancel)
	h.done = make(chan error, 1)
	exited := make(chan struct{})
	go func() { h.done <- h.app.Run(ctx); close(exited) }()
	// Cleanups run last-in first-out: stop Run and wait for it before Fini.
	t.Cleanup(func() { cancel(); <-exited })
	return h
}

func (h *harness) waitDone() error {
	h.t.Helper()
	select {
	case err := <-h.done:
		return err
	case <-time.After(2 * time.Second):
		h.t.Fatal("Run did not return")
		return nil
	}
}

func (h *harness) stillRunning(d time.Duration) bool {
	select {
	case <-h.done:
		return false
	case <-time.After(d):
		return true
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func (h *harness) key(raw string) { h.mt.SendRaw([]byte(raw)) }

func TestQuitKeys(t *testing.T) {
	for name, raw := range map[string]string{"q": "q", "ctrl-c": "\x03"} {
		t.Run(name, func(t *testing.T) {
			h := startApp(t, 20, 10, nil)
			eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
			h.key(raw)
			if err := h.waitDone(); err != nil {
				t.Fatalf("Run = %v, want nil", err)
			}
		})
	}
}

func TestEscapeDoesNotQuit(t *testing.T) {
	h := startApp(t, 20, 10, nil)
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.key("\x1b")
	if !h.stillRunning(400 * time.Millisecond) {
		t.Fatal("Esc ended Run")
	}
}

func TestPauseFreezesClock(t *testing.T) {
	h := startApp(t, 20, 10, nil)
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.key("p")
	time.Sleep(5 * FrameInterval) // the key is handled well within this
	frozenAt := h.clock.now()
	h.clock.advance(10 * time.Second)
	n := len(h.paint.snapshot())
	eventually(t, "frames while paused", func() bool { return len(h.paint.snapshot()) >= n+3 })
	for _, c := range h.paint.snapshot()[n:] {
		if !c.now.Equal(frozenAt) {
			t.Fatalf("painter saw %v while paused, want %v", c.now, frozenAt)
		}
	}
	h.key("p")
	eventually(t, "resume", func() bool {
		c := h.paint.snapshot()
		return c[len(c)-1].now.Equal(h.clock.now())
	})
}

func TestCtrlLSyncs(t *testing.T) {
	var rs *recordingScreen
	h := startApp(t, 20, 10, func(s tcell.Screen) tcell.Screen { rs = &recordingScreen{Screen: s}; return rs })
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	before := rs.count("Sync")
	h.key("\x0c")
	eventually(t, "Sync", func() bool { return rs.count("Sync") > before })
}

func TestResizeReachesPainter(t *testing.T) {
	h := startApp(t, 40, 20, nil)
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.mt.SetSize(vt.Coord{X: 50, Y: 30})
	eventually(t, "resized paint", func() bool {
		c := h.paint.snapshot()
		last := c[len(c)-1]
		return last.cols == 50 && last.rows == 29
	})
}

func TestTinySizesDoNotPanic(t *testing.T) {
	for _, sz := range []image.Point{{1, 1}, {20, 12}, {226, 75}, {400, 120}} {
		for _, tooSmall := range []bool{false, true} {
			h := startApp(t, 40, 20, nil)
			h.paint.mu.Lock()
			h.paint.tooSmall = tooSmall
			h.paint.mu.Unlock()
			h.mt.SetSize(vt.Coord{X: vt.Col(sz.X), Y: vt.Row(sz.Y)})
			eventually(t, "paint at size", func() bool {
				c := h.paint.snapshot()
				return len(c) > 0 && c[len(c)-1].cols == sz.X
			})
			h.cancel()
			if err := h.waitDone(); err != nil {
				t.Fatalf("size %v: Run = %v", sz, err)
			}
		}
	}
}

func cellText(mt vt.MockTerm, row, cols int) string {
	var b strings.Builder
	for x := range cols {
		c := mt.GetCell(vt.Coord{X: vt.Col(x), Y: vt.Row(row)}).C
		if c == "" {
			c = " "
		}
		b.WriteString(c)
	}
	return b.String()
}

func TestNoticeIsCentred(t *testing.T) {
	h := startApp(t, 60, 20, nil)
	h.paint.mu.Lock()
	h.paint.tooSmall = true
	h.paint.mu.Unlock()
	h.mt.SetSize(vt.Coord{X: 60, Y: 21}) // force a redraw with the verdict set
	// Lines are 18 and 27 wide on a 60x21 screen: rows 10 and 11, columns 21 and 16.
	eventually(t, "notice", func() bool {
		return strings.HasPrefix(cellText(h.mt, 10, 60), strings.Repeat(" ", 21)+"terminal too small") &&
			strings.HasPrefix(cellText(h.mt, 11, 60), strings.Repeat(" ", 16)+"needs 120x30, this is 60x21")
	})
}

func TestInputEndStopsRun(t *testing.T) {
	h := startApp(t, 20, 10, nil)
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.mt.Close()
	select {
	case err := <-h.done:
		if err == nil {
			t.Fatal("Run = nil, want an error")
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not end after input closed")
	}
}

func TestClosedEventQueueStopsRun(t *testing.T) {
	h := startApp(t, 20, 10, nil)
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.s.Fini()
	select {
	case err := <-h.done:
		if err == nil {
			t.Fatal("Run = nil, want an error")
		}
	case <-time.After(time.Second):
		t.Fatal("Run did not end after the event queue closed")
	}
}

func TestCancelledContextEndsRun(t *testing.T) {
	h := startApp(t, 20, 10, nil)
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.cancel()
	if err := h.waitDone(); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
}

func TestUnchangedBufferIsNotFlushedAgain(t *testing.T) {
	var rs *recordingScreen
	h := startApp(t, 20, 10, func(s tcell.Screen) tcell.Screen { rs = &recordingScreen{Screen: s}; return rs })
	eventually(t, "first flush", func() bool { return rs.count("Put") > 0 })
	eventually(t, "several frames", func() bool { return len(h.paint.snapshot()) >= 4 })
	puts := rs.count("Put")
	n := len(h.paint.snapshot())
	eventually(t, "more frames", func() bool { return len(h.paint.snapshot()) >= n+3 })
	if got := rs.count("Put"); got != puts {
		t.Fatalf("Put calls grew from %d to %d for an unchanged buffer", puts, got)
	}
	h.paint.mu.Lock()
	h.paint.color = pix.RGB{R: 1}
	h.paint.mu.Unlock()
	eventually(t, "changed buffer flushed", func() bool { return rs.count("Put") > puts })
}

func TestCtrlZSuspendsInOrder(t *testing.T) {
	var rs *recordingScreen
	h := startApp(t, 20, 10, func(s tcell.Screen) tcell.Screen { rs = &recordingScreen{Screen: s}; return rs })
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.app.stop = func() { rs.record("stop") }
	h.key("\x1a")
	eventually(t, "resumed and synced", func() bool { return rs.count("Resume") > 0 && rs.count("Sync") > 0 })
	var seq []string
	log := rs.log()
	for _, c := range log[slices.Index(log, "Suspend"):] {
		if c == "Suspend" || c == "stop" || c == "Resume" || c == "Sync" {
			seq = append(seq, c)
		}
	}
	if got, want := strings.Join(seq, ","), "Suspend,stop,Resume,Sync"; got != want {
		t.Fatalf("order = %s, want %s", got, want)
	}
}

// recordingScreen logs the calls tests care about.
type recordingScreen struct {
	tcell.Screen
	mu    sync.Mutex
	calls []string
	at    []time.Time // when each was
}

func (r *recordingScreen) record(c string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls, r.at = append(r.calls, c), append(r.at, time.Now())
}

func (r *recordingScreen) log() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.calls...)
}

func (r *recordingScreen) count(name string) int {
	n := 0
	for _, c := range r.log() {
		if c == name {
			n++
		}
	}
	return n
}

// Suspend and Resume only record: tcell's mock terminal races between its old
// reader and the restarted one, which -race reports as a failure of the test.
func (r *recordingScreen) Suspend() error { r.record("Suspend"); return nil }
func (r *recordingScreen) Resume() error  { r.record("Resume"); return nil }
func (r *recordingScreen) Sync()          { r.record("Sync"); r.Screen.Sync() }
func (r *recordingScreen) Put(x, y int, str string, st tcell.Style) (string, int) { //nolint:gocritic // tcell.Screen's signature
	r.record("Put")
	return r.Screen.Put(x, y, str, st)
}

// guardedRun starts an App on a fresh mock screen with raw already typed, runs
// it under Guard and returns how long Guard took and Run's result.
func guardedRun(
	t *testing.T, raw string, wrap func(tcell.Screen) tcell.Screen, setup func(*App, context.CancelFunc),
) (time.Duration, error) {
	t.Helper()
	mt := vt.NewMockTerm(vt.MockOptSize{X: 20, Y: 10}, vt.MockOptColors(1<<24))
	s, err := tcell.NewTerminfoScreenFromTty(mt, screenOptions()...)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	scr := s
	if wrap != nil {
		scr = wrap(s)
	}
	p := &fakePainter{color: pix.RGB{R: 1}}
	app := NewApp(scr, p.paint, newClock().now)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if setup != nil {
		setup(app, cancel)
	}
	var runErr error
	start := time.Now()
	done := make(chan error, 1)
	go mt.SendRaw([]byte(raw)) // blocks until tcell has read it all
	go func() {
		done <- Guard(scr, Crash{File: crashFile(t)}, func() error { runErr = app.Run(ctx); return runErr })
	}()
	select {
	case err := <-done:
		return time.Since(start), err
	case <-time.After(3 * time.Second):
		t.Fatal("Guard did not return within 3s")
		return 0, nil
	}
}

// A paste queued behind q or Ctrl+Z used to wedge tcell's Fini and Suspend.
func TestQuitWithPendingInput(t *testing.T) {
	for i := range 20 {
		took, err := guardedRun(t, "q"+strings.Repeat("x", 4000), nil, nil)
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
		if took > 900*time.Millisecond {
			t.Fatalf("run %d: shutdown took %v, Fini was not given a drained queue", i, took)
		}
	}
}

func TestCtrlZWithPendingInput(t *testing.T) {
	for i := range 20 {
		took, err := guardedRun(t, "\x1a"+strings.Repeat("x", 4000), nil, func(a *App, cancel context.CancelFunc) {
			a.stop = cancel // the process "stopped" and was then told to terminate
		})
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
		if took > 900*time.Millisecond {
			t.Fatalf("run %d: suspend and shutdown took %v", i, took)
		}
	}
}

type hungSuspendScreen struct {
	tcell.Screen
	release chan struct{}
}

func (h *hungSuspendScreen) Suspend() error { <-h.release; return nil }

func TestHungSuspendEndsRunWithError(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	_, err := guardedRun(t, "\x1a", func(s tcell.Screen) tcell.Screen {
		return &hungSuspendScreen{Screen: s, release: release}
	}, nil)
	if err == nil {
		t.Fatal("Run = nil, want an error when Suspend never returns")
	}
}

func TestCancelWhileStoppedDoesNotResume(t *testing.T) {
	var rs *recordingScreen
	_, err := guardedRun(t, "\x1a", func(s tcell.Screen) tcell.Screen { rs = &recordingScreen{Screen: s}; return rs },
		func(a *App, cancel context.CancelFunc) { a.stop = cancel })
	if err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	if n := rs.count("Resume"); n != 0 {
		t.Fatalf("Resume called %d times after the context ended while stopped", n)
	}
}

func TestShrinkLeavesFooterBlank(t *testing.T) {
	h := startApp(t, 40, 20, nil)
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.mt.SetSize(vt.Coord{X: 40, Y: 10})
	eventually(t, "shrunk paint", func() bool {
		c := h.paint.snapshot()
		return c[len(c)-1].rows == 9
	})
	time.Sleep(5 * FrameInterval)
	if got := strings.TrimSpace(cellText(h.mt, 9, 40)); got != "" {
		t.Fatalf("footer row holds %q, want blank", got)
	}
	if got := cellText(h.mt, 8, 40); !strings.Contains(got, "▀") {
		t.Fatalf("last office row = %q, want half blocks", got)
	}
}

// zeroScreen reports a 0x0 size once collapsed is set, and closes sawZero the
// first time it does, so a test can wait for the app to see the collapse.
type zeroScreen struct {
	tcell.Screen
	collapsed chan struct{}
	sawZero   chan struct{}
	once      sync.Once
}

func (z *zeroScreen) Size() (int, int) { //nolint:gocritic // tcell.Screen's signature
	select {
	case <-z.collapsed:
		z.once.Do(func() { close(z.sawZero) })
		return 0, 0
	default:
		return z.Screen.Size()
	}
}

func TestZeroSizeScreenIsNotPainted(t *testing.T) {
	z := &zeroScreen{collapsed: make(chan struct{}), sawZero: make(chan struct{})}
	h := startApp(t, 40, 20, func(s tcell.Screen) tcell.Screen { z.Screen = s; return z })
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	close(z.collapsed)
	// The Run loop paints one frame at a time: once it has read 0x0, any paint
	// that read the old size has returned, so n is a stable baseline.
	select {
	case <-z.sawZero:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the app to see the zero size")
	}
	n := len(h.paint.snapshot())
	h.s.EventQ() <- tcell.NewEventResize(0, 0)
	time.Sleep(5 * FrameInterval)
	h.cancel()
	if err := h.waitDone(); err != nil {
		t.Fatal(err)
	}
	for _, c := range h.paint.snapshot()[n:] {
		t.Fatalf("painter called with %dx%d on a 0x0 screen", c.cols, c.rows)
	}
}

// The office is painted in the clock's own zone, paused or not.
func TestThePainterGetsTheClocksOwnZone(t *testing.T) {
	s, _ := newTestScreen(t, 20, 10)
	zone := time.FixedZone("", -6*3600)
	at := time.Date(2026, 1, 2, 10, 0, 0, 0, zone)
	p := &fakePainter{}
	a := NewApp(s, p.paint, func() time.Time { return at })
	a.paint()
	if _, err := a.handleKey(context.Background(), tcell.NewEventKey(tcell.KeyRune, "p", tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	a.paint()
	if calls := p.snapshot(); len(calls) != 2 || calls[0].now.Location() != zone || calls[1].now.Location() != zone {
		t.Fatalf("painter called with %+v, want twice in %v", calls, zone)
	}
}

// A terminal can report any size; what is painted every frame stays bounded.
func TestHugeSizesPaintABoundedArea(t *testing.T) {
	inner, _ := newTestScreen(t, 20, 10, screenOptions()...)
	s := &cellRecorder{Screen: inner, cols: 2000, rows: 500}
	p := &fakePainter{color: pix.RGB{R: 1}}
	a := NewApp(s, p.paint, newClock().now)
	a.paint()

	calls := p.snapshot()
	if len(calls) != 1 || calls[0].cols != 1000 || calls[0].rows != 400-FooterRows {
		t.Fatalf("painter called with %+v, want once with 1000x%d", calls, 400-FooterRows)
	}
	if s.maxX != 999 || s.maxY != 399 {
		t.Errorf("cells written out to column %d, row %d, want 999 and 399", s.maxX, s.maxY)
	}
}

func TestSizesUpToTheLimitArePaintedWhole(t *testing.T) {
	inner, _ := newTestScreen(t, 20, 10, screenOptions()...)
	s := &cellRecorder{Screen: inner, cols: 1000, rows: 400}
	p := &fakePainter{color: pix.RGB{R: 1}}
	a := NewApp(s, p.paint, newClock().now)
	a.paint()
	if calls := p.snapshot(); len(calls) != 1 || calls[0].cols != 1000 || calls[0].rows != 400-FooterRows {
		t.Fatalf("painter called with %+v, want once with 1000x%d", calls, 400-FooterRows)
	}
	if s.maxX != 999 || s.maxY != 399 {
		t.Errorf("cells written out to column %d, row %d, want 999 and 399", s.maxX, s.maxY)
	}
}

// The notice names the terminal's own size, however large.
func TestTheNoticeNamesTheRealSize(t *testing.T) {
	inner, _ := newTestScreen(t, 20, 10, screenOptions()...)
	s := &cellRecorder{Screen: inner, cols: 2000, rows: 5}
	a := NewApp(s, (&fakePainter{tooSmall: true}).paint, newClock().now)
	a.paint()
	if a.notice == nil || !slices.Contains(a.notice.lines, "needs 120x30, this is 2000x5") {
		t.Errorf("notice %+v does not name 2000x5", a.notice)
	}
}

// cellRecorder reports its own size and the farthest cell written.
type cellRecorder struct {
	tcell.Screen
	cols, rows int
	maxX, maxY int
}

func (c *cellRecorder) Size() (int, int) { return c.cols, c.rows } //nolint:gocritic // tcell.Screen's signature

func (c *cellRecorder) Put(x, y int, _ string, _ tcell.Style) (string, int) { //nolint:gocritic // tcell.Screen's signature
	c.maxX, c.maxY = max(c.maxX, x), max(c.maxY, y)
	return "", 1
}

func (c *cellRecorder) Show() {}

// A press is a frame of the mouse where button 1 is down that the one before had up; moving
// with it down, or letting it go, is none.
func TestTheAppReportsPresses(t *testing.T) {
	h := startApp(t, 20, 10, nil)
	got := make(chan [3]int, 8)
	h.app.OnPointer(func(col, row int, press bool) {
		p := 0
		if press {
			p = 1
		}
		got <- [3]int{col, row, p}
	})
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.s.EnableMouse(tcell.MouseMotionEvents)
	time.Sleep(20 * time.Millisecond)
	for _, ev := range []vt.MouseEvent{
		{Position: vt.Coord{X: 3, Y: 4}, Button: vt.Button1, Down: true},
		{Position: vt.Coord{X: 5, Y: 4}, Button: vt.Button1, Down: true, Motion: true},
		{Position: vt.Coord{X: 5, Y: 4}, Button: vt.Button1},
		{Position: vt.Coord{X: 6, Y: 2}, Button: vt.Button1, Down: true},
	} {
		h.mt.MouseEvent(ev)
	}
	for i, want := range [][3]int{{3, 4, 1}, {5, 4, 0}, {5, 4, 0}, {6, 2, 1}} {
		select {
		case g := <-got:
			if g != want {
				t.Errorf("event %d: %v, want %v", i, g, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("event %d did not arrive", i)
		}
	}
}

// The pick keys call what OnPickKey was given.
func TestThePickKeys(t *testing.T) {
	h := startApp(t, 20, 10, nil)
	got := make(chan PickKey, 8)
	h.app.OnPickKey(func(k PickKey) { got <- k })
	for _, raw := range []string{"\t", "\x1b[Z", "\r", "\x1b"} {
		h.key(raw)
	}
	for i, want := range []PickKey{PickNext, PickPrev, PickGo, PickClear} {
		select {
		case g := <-got:
			if g != want {
				t.Errorf("key %d: %v, want %v", i, g, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("key %d did not arrive", i)
		}
	}
}
