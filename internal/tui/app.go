package tui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"tuios-agent-floor/internal/ending"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/text"

	"github.com/gdamore/tcell/v3"
)

const (
	// FooterRows is the number of terminal rows below the office.
	FooterRows = 1
	// FrameInterval is the time between repaints.
	FrameInterval = time.Second / 30

	// maxCols and maxRows bound the painted part of the terminal, footer
	// included: a terminal can report any size, and a frame costs its area.
	maxCols = 1000
	maxRows = 400

	// contWait bounds the wait for SIGCONT after SIGTSTP: in an orphaned
	// process group the kernel ignores SIGTSTP, so SIGCONT never comes.
	contWait = 100 * time.Millisecond
	// resumeGrace lets an ending signal that woke the process reach ctx before Resume.
	resumeGrace = 50 * time.Millisecond
	// hookWait is how long a stop waits for what OnSuspend was given.
	hookWait = 300 * time.Millisecond
)

var (
	errInputClosed    = errors.New("terminal input closed")
	errSuspendTimeout = errors.New("terminal suspend timed out")
)

// Frame is what a Painter hands the App for one frame.
type Frame struct {
	// Pixels is the office, two pixel rows a cell row.
	Pixels *pix.Buffer
	// Text is set over the pixels.
	Text text.Layer
	// Footer is the footer row's spans, from its first cell.
	Footer []text.Span
	// OK is false when the area is too small for an office; Need is then the
	// smallest terminal that holds one, and NoticeInk the ink the App says so in,
	// the theme's tooltip_dim.
	OK        bool
	Need      image.Point
	NoticeInk pix.RGB
}

// sameAs reports whether f shows what o does: the same pixels, text and footer.
func (f *Frame) sameAs(o *Frame) bool {
	return f.Pixels.W() == o.Pixels.W() && f.Pixels.H() == o.Pixels.H() && slices.Equal(f.Pixels.Pix(), o.Pixels.Pix()) &&
		f.Text.Equal(&o.Text) && slices.Equal(f.Footer, o.Footer)
}

// held is a copy of f that shares nothing with it, which a painter that reuses its
// buffer and slices cannot change.
func (f *Frame) held() *Frame {
	c := *f
	c.Pixels, c.Text, c.Footer = f.Pixels.Clone(), f.Text.Clone(), slices.Clone(f.Footer)
	return &c
}

// Painter draws the office for a cols x rows cell area (rows excludes the footer)
// at now.
type Painter func(cols, rows int, now time.Time) Frame

// FooterKeys, FooterShortKeys and FooterAlertKeys are the key hints a footer ends
// with: after its counts, then where FooterKeys leaves no room for them, and after a
// warning or in a row too narrow for either. They name the App's pick, go, pause and
// quit keys.
const (
	FooterKeys      = " [tab]pick [enter]go [p]ause [q]uit "
	FooterShortKeys = " [p]ause [q]uit "
	FooterAlertKeys = " [q]uit "
)

// PickKey is a key that picks an agent.
type PickKey int

// The pick keys: Tab, Shift+Tab, Enter and Esc.
const (
	PickNext PickKey = iota
	PickPrev
	PickGo
	PickClear
)

// App owns the screen: it paints on a timer and handles keys and resizes, all
// on the goroutine that calls Run.
type App struct {
	s   tcell.Screen
	p   Painter
	now func() time.Time

	// stop stops the process until it is continued; tests replace it.
	stop func()
	// before and after are what is done around that, nil for nothing.
	before, after func()

	paused   bool
	frozenAt time.Time

	// floor is what a floor key calls, nil for nothing.
	floor func(by int)
	// pick and point are what the pick keys and the mouse call, nil for nothing.
	pick  func(PickKey)
	point func(col, row int, press bool)
	// down is whether button 1 was down at the last mouse event.
	down bool

	failed <-chan error // ends the run with what it gives

	last   *Frame       // what is on screen, nil when the cells need a full redraw
	notice *shownNotice // the too-small frame on screen, nil when none
}

// NewApp returns an App drawing with p onto s. now is the clock handed to p.
func NewApp(s tcell.Screen, p Painter, now func() time.Time) *App {
	return &App{s: s, p: p, now: now, stop: stopProcess}
}

// FailOn has Run end with the error that failed gives, as soon as it does. One that
// closes without gives none.
func (a *App) FailOn(failed <-chan error) { a.failed = failed }

// OnSuspend has Ctrl+Z call before once the shell has the terminal and ahead of
// the stop, and after once the office has it again, ahead of its next frame,
// whether or not the process could be stopped. Either may be nil. Run does
// nothing else meanwhile, and leaves behind one that takes longer than 300 ms: it
// holds up neither the stop nor the frames after it. A before that was left behind
// does not keep after from being called, and may run on past it. A panic in one
// ends the run, once it was stopped and continued as ever. A run that has ended by
// then is not stopped, and one that ends while it is stopped takes nothing back.
func (a *App) OnSuspend(before, after func()) { a.before, a.after = before, after }

// OnFloorKey has the floor keys call step: PageUp, Up and k with 1, PageDown, Down and
// j with -1, whatever modifiers they have, as the reference's do. Unset, they do
// nothing. step runs on the goroutine that runs Run.
func (a *App) OnFloorKey(step func(by int)) { a.floor = step }

// OnPickKey has Tab call pick with PickNext, Shift+Tab with PickPrev, Enter with PickGo
// and Esc with PickClear. Unset, they do nothing. pick runs on the goroutine that runs Run.
func (a *App) OnPickKey(pick func(PickKey)) { a.pick = pick }

// OnPointer has each mouse event call point with the cell the pointer is over, and press
// whether button 1 is down now and was not at the event before. Each call is followed by a
// frame. point runs on the goroutine that runs Run.
func (a *App) OnPointer(point func(col, row int, press bool)) { a.point = point }

// Run paints and handles input until q or Ctrl+C (nil), ctx is done (nil), the
// input ends (an error, but nil where a hangup ends ctx within ending.AtOnce of
// it), or something fails (its error). The caller finalizes the screen.
func (a *App) Run(ctx context.Context) error {
	ticker := time.NewTicker(FrameInterval)
	defer ticker.Stop()
	a.paint()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err, open := <-a.failed:
			if err != nil {
				return err
			}
			if !open {
				a.failed = nil // ready for good
			}
		case <-ticker.C:
			a.paint()
		case ev, ok := <-a.s.EventQ():
			if !ok {
				return errInputClosed
			}
			switch ev := ev.(type) {
			case *tcell.EventError:
				return inputEnd(ctx, ev)
			case *tcell.EventResize:
				// Clear first: tcell keeps old cells on resize, and a frame writes
				// none past its bounded area, so stale ones would show there.
				a.s.Clear()
				a.s.Sync()
				a.invalidate()
				a.paint()
			case *tcell.EventMouse:
				a.handleMouse(ev)
			case *tcell.EventKey:
				if ended, err := a.keyed(ctx, ev); ended {
					return err
				}
			}
		}
	}
}

// keyed handles ev, and reports whether it ends the run, with the error to end it with.
func (a *App) keyed(ctx context.Context, ev *tcell.EventKey) (bool, error) {
	if quit, err := a.handleKey(ctx, ev); quit || err != nil {
		return true, err
	}
	return ctx.Err() != nil, nil
}

// inputEnd is what an input error ends the run with: nothing where it is the terminal's closing,
// as hungUp tells, and else the error.
func inputEnd(ctx context.Context, err *tcell.EventError) error {
	if hungUp(ctx) {
		return nil
	}
	return err
}

// hungUp reports whether a hangup ends ctx, by now or within ending.AtOnce: an input error that
// comes so near one is the terminal's closing, and the run ends as by the hangup.
func hungUp(ctx context.Context) bool {
	late := time.NewTimer(ending.AtOnce)
	defer late.Stop()
	select {
	case <-ctx.Done():
	case <-late.C:
	}
	return errors.Is(context.Cause(ctx), ending.ErrHangup)
}

// isCtrl reports whether ev is Ctrl+r, which tcell reports either as k, its
// KeyCtrlX, or as the rune plus ModCtrl.
func isCtrl(ev *tcell.EventKey, k tcell.Key, r string) bool {
	return ev.Key() == k || (ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModCtrl != 0 && ev.Str() == r)
}

// isPlain reports whether ev is r, typed without Ctrl.
func isPlain(ev *tcell.EventKey, r string) bool {
	return ev.Key() == tcell.KeyRune && ev.Modifiers()&tcell.ModCtrl == 0 && ev.Str() == r
}

// handleKey acts on ev, and reports whether it ends the run.
func (a *App) handleKey(ctx context.Context, ev *tcell.EventKey) (bool, error) {
	if !ev.Pressed() {
		return false, nil
	}
	switch {
	case isCtrl(ev, tcell.KeyCtrlC, "c"):
		return true, nil
	case isCtrl(ev, tcell.KeyCtrlL, "l"):
		a.s.Sync()
		a.invalidate()
		a.paint()
	case isCtrl(ev, tcell.KeyCtrlZ, "z"):
		if err := a.suspend(ctx); err != nil {
			return false, err
		}
	case isPlain(ev, "q"):
		return true, nil
	case isPlain(ev, "p"):
		a.paused = !a.paused
		if a.paused {
			a.frozenAt = a.now()
		}
	case a.floor != nil && floorStep(ev) != 0:
		a.floor(floorStep(ev))
	default:
		if k, ok := pickKeys[ev.Key()]; ok && a.pick != nil {
			a.pick(k)
			a.paint()
		}
	}
	return false, nil
}

// handleMouse tells the pointer of ev to what OnPointer was given, then paints.
func (a *App) handleMouse(ev *tcell.EventMouse) {
	down := ev.Buttons()&tcell.Button1 != 0
	press := down && !a.down
	a.down = down
	if a.point == nil {
		return
	}
	col, row := ev.Position()
	a.point(col, row, press)
	a.paint()
}

// pickKeys are the keys that pick: Tab, Shift+Tab, Enter and Esc.
var pickKeys = map[tcell.Key]PickKey{
	tcell.KeyTab: PickNext, tcell.KeyBacktab: PickPrev, tcell.KeyEnter: PickGo, tcell.KeyEscape: PickClear,
}

// floorStep is how many floors up ev goes, if it is a floor key: 1 or -1, else 0. Ctrl
// with k or j is one, which tcell may tell as a control key of its own.
func floorStep(ev *tcell.EventKey) int {
	k, r := ev.Key(), ""
	if k == tcell.KeyRune {
		r = ev.Str()
	}
	switch {
	case k == tcell.KeyPgUp || k == tcell.KeyUp || k == tcell.KeyCtrlK || r == "k":
		return 1
	case k == tcell.KeyPgDn || k == tcell.KeyDown || k == tcell.KeyCtrlJ || r == "j":
		return -1
	}
	return 0
}

// suspend hands the terminal back and stops the process. If ctx ends while
// stopped, the terminal is left suspended: resuming from a background process
// group would stop it again, and the caller is about to finalize anyway. That is
// why after waits for Resume too: a process that bg continues holds nothing.
func (a *App) suspend(ctx context.Context) error {
	drainEvents(a.s)
	switch err := within(suspendWait, a.s.Suspend, lostBy(a.s)); {
	case errors.Is(err, errLate):
		return errSuspendTimeout
	case err != nil:
		return fmt.Errorf("handing the terminal back: %w", err)
	}
	failed := a.call(a.before)
	if ctx.Err() != nil {
		return failed // told to end meanwhile: a process that is stopped would not
	}
	a.stop()
	select {
	case <-ctx.Done():
		return failed
	case <-time.After(resumeGrace):
	}
	if err := a.s.Resume(); err != nil {
		return errors.Join(failed, fmt.Errorf("taking the terminal back: %w", err))
	}
	failed = errors.Join(failed, a.call(a.after))
	a.s.Sync()
	a.invalidate()
	return failed
}

// call calls what OnSuspend was given, if it was. Its error is a panic.
func (a *App) call(hook func()) error {
	if hook == nil {
		return nil
	}
	err := within(hookWait, func() error { hook(); return nil }, lostBy(a.s))
	if errors.Is(err, errLate) {
		return nil
	}
	return err
}

// stopProcess sends SIGTSTP to the whole process group and waits for SIGCONT,
// or contWait if the group is orphaned and the signal is ignored.
func stopProcess() {
	cont := make(chan os.Signal, 1)
	signal.Notify(cont, syscall.SIGCONT)
	defer signal.Stop(cont)
	if err := syscall.Kill(0, syscall.SIGTSTP); err != nil {
		return
	}
	select {
	case <-cont:
	case <-time.After(contWait):
	}
}

func (a *App) invalidate() {
	a.last = nil
	a.notice = nil
}

func (a *App) paint() {
	cols, termRows := a.s.Size()
	if cols <= 0 || termRows <= 0 {
		return
	}
	now := a.now()
	if a.paused {
		now = a.frozenAt
	}
	w, h := min(cols, maxCols), min(termRows, maxRows)
	rows := max(h-FooterRows, 0)
	f := a.p(w, rows, now)
	if !f.OK || f.Pixels == nil {
		a.paintTooSmall(&f, cols, termRows, w, h)
		return
	}
	if a.notice != nil {
		a.s.Clear()
		a.notice = nil
		a.last = nil
	}
	if a.last != nil && f.sameAs(a.last) {
		return
	}
	Flush(a.s, f.Pixels, rows)
	paintText(a.s, &f.Text, f.Pixels, w, rows)
	paintFooter(a.s, f.Footer, w, h)
	a.s.Show()
	a.last = f.held()
}
