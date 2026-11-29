package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"tuios-agent-floor/internal/logfile"
	"tuios-agent-floor/internal/panics"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
	"golang.org/x/term"
)

const (
	// drainIdle and drainCap bound the wait for pending input to go quiet. tcell's
	// Fini and Suspend can deadlock while its parser still has events queued
	// that nobody receives, so the queue is emptied first.
	drainIdle = 20 * time.Millisecond
	drainCap  = 500 * time.Millisecond
	// finiWait and suspendWait bound the calls that can still hang.
	finiWait    = time.Second
	suspendWait = time.Second
	// initWait bounds the wait for Init once the run has ended. tcell itself
	// waits at most a second for the terminal's answers there.
	initWait = 1500 * time.Millisecond
	// handBackWait is how long Restore leaves a Fini, Suspend or Resume under way
	// to finish by itself, and a frame.
	handBackWait = 200 * time.Millisecond
	// undoWait bounds writing the undo sequences to a stalled terminal.
	undoWait = 500 * time.Millisecond
	// sayWait bounds what a crash says to a stalled terminal.
	sayWait = 500 * time.Millisecond
	// reportWait bounds the write of a crash's report to a disk that hangs: past the second for
	// which the lock of its file may be tried for, once for all that it reports.
	reportWait = 2 * time.Second
	// crashStatus is what a process exits with that a panic ends.
	crashStatus = 1
)

// ErrCrashed is a run that a panic ended, all of which is told by then.
var ErrCrashed = errors.New("crashed")

var (
	errRestored = errors.New("the terminal was already restored")
	errLate     = errors.New("it was not done in time")
)

// undoSequences reverse every mode tcell v3.6.0's engageLocked can turn on
// with our options, in the order its own teardown (disengageStart and
// disengageFinish) uses. The constants there are unexported, so the bytes are
// spelled out and checked against them in term_test.go.
//
//	?2026l      end synchronized output (Show may leave it on)
//	?2048l      in-band resize reports (negotiated)
//	?25h        show cursor
//	?1l ESC>    exitKeypad: normal cursor keys and keypad
//	ESC[m       sgr0
//	?7h         autowrap back on
//	?9001l      win32 input mode (negotiated)
//	ESC[=0u     disableKittyKbd (kitty keyboard, negotiated)
//	ESC[>4;0m   disableXTermKbd (modifyOtherKeys, negotiated)
//	ESC[H ESC[J clear, then ?1049l leave the alternate screen
//	?1000l ?1002l ?1003l ?1006l ?1016l   mouse off
//	?2004l      bracketed paste off
//	?1004l      focus reports off
//
// Left out because we never enable them: cursor style and color (set only
// through the Screen API), the window title (no title is set), the ESC(B ESC)0
// alternate character set (tcell itself does not undo it), and the legacy
// keyboard protocol (nothing to undo).
var undoSequences = vt.PmSyncOutput.Disable() +
	vt.PmResizeReports.Disable() +
	vt.PmShowCursor.Enable() +
	"\x1b[?1l\x1b>" +
	"\x1b[m" +
	vt.PmAutoMargin.Enable() +
	vt.PmWin32Input.Disable() +
	"\x1b[=0u" +
	"\x1b[>4;0m" +
	"\x1b[H\x1b[J" + vt.PmAltScreen.Disable() +
	vt.PmMouseButton.Disable() + vt.PmMouseDrag.Disable() + vt.PmMouseMotion.Disable() +
	vt.PmMouseSgr.Disable() + vt.PmMouseSgrPixel.Disable() +
	vt.PmBracketedPaste.Disable() +
	vt.PmFocusReports.Disable()

// restorer is implemented by screens that can undo their terminal setup
// without tcell's help, for when Fini does not return, and end the process by a
// panic in a call of theirs that nobody waits for any more.
type restorer interface {
	restoreTerminal() error
	lost(err error)
}

// Terminal is the controlling terminal: Open takes it over, the screen's Fini
// hands it back, and Restore hands it back by hand when that is not enough. The
// zero Terminal has not been taken over.
type Terminal struct {
	mu   sync.Mutex
	undo func() error // undoes by hand what Open set up
	// taken is whether the terminal is set up for the office, forced whether
	// Restore has undone that, after which the screen must leave it alone.
	taken, forced bool
	undone        chan struct{} // where it is forced: closed when that is done
	turning       chan struct{} // closed when the latest Fini, Suspend or Resume has returned, nil then
	painting      chan struct{} // closed when the latest frame was written

	// How the process ends by a panic in a goroutine of the terminal's own: told of by crash,
	// and by exit, os.Exit where it is nil.
	crash Crash
	exit  func(code int)
}

// Restore undoes by hand whatever is set up, without tcell's help and whatever
// the screen is doing. It is safe from any goroutine and does nothing once the
// terminal is handed back. Nobody who hands it back, takes it over or restores
// it meanwhile returns ahead of it, whichever of the two began first: the
// process may end then. Its error is a panic, as much undone as could be.
func (t *Terminal) Restore() error {
	t.mu.Lock()
	t.leaveTurning()
	if !t.taken {
		undone := t.undone
		t.mu.Unlock()
		leaveUndoing(undone)
		return nil
	}
	// In one go with the look at what is under way: no Fini begins between.
	undone := make(chan struct{})
	t.taken, t.forced, t.undone = false, true, undone
	painting, undo := t.painting, t.undo
	t.mu.Unlock()
	defer close(undone) // a panic's as well

	if painting != nil {
		select {
		case <-painting:
		case <-time.After(handBackWait):
		}
	}
	return undo()
}

// leaveTurning returns once no Fini, Suspend or Resume is under way, or
// handBackWait has passed. It is called with mu held, which it lets go of
// meanwhile alone.
func (t *Terminal) leaveTurning() {
	if t.turning == nil {
		return
	}
	late := time.NewTimer(handBackWait)
	defer late.Stop()
	for t.turning != nil {
		turning, hung := t.turning, false
		t.mu.Unlock()
		select {
		case <-turning:
		case <-late.C:
			hung = true
		}
		t.mu.Lock()
		if hung {
			return
		}
	}
}

// leaveUndoing returns once everything is undone; nil is nothing to undo.
func leaveUndoing(undone <-chan struct{}) {
	if undone != nil {
		<-undone
	}
}

// handBack runs f, tcell's own way of handing the terminal back, which reports
// whether it did, unless Restore was there first: tcell's teardown would then
// clear the shell's screen.
func (t *Terminal) handBack(f func() bool) { t.turn(false, f) }

// takeOver runs f, tcell's own way of setting the terminal up again, which marks
// it as set up before it is; false when Restore has already given it up.
func (t *Terminal) takeOver(f func()) bool {
	return t.turn(true, func() bool { f(); return false })
}

// turn runs f, which reports whether the terminal is handed back by then, and
// may set it up first; false when Restore has already given it up. One that took
// longer than Restore leaves it returns once that is done.
func (t *Terminal) turn(taking bool, f func() bool) bool {
	done, handed := make(chan struct{}), false
	t.mu.Lock()
	if t.forced {
		undone := t.undone
		t.mu.Unlock()
		leaveUndoing(undone)
		return false
	}
	t.taken, t.turning = t.taken || taking, done
	t.mu.Unlock()
	defer func() { // a panic's as well
		t.mu.Lock()
		if handed {
			t.taken = false
		}
		if t.turning == done {
			t.turning = nil
		}
		undone := t.undone
		t.mu.Unlock()
		close(done)
		leaveUndoing(undone)
	}()
	handed = f()
	return true
}

// paint runs f, which writes a frame, unless Restore was there first: the
// shell has the terminal, and nothing would undo what the frame leaves, such as
// a hidden cursor.
func (t *Terminal) paint(f func()) {
	done := make(chan struct{})
	t.mu.Lock()
	forced := t.forced
	if !forced {
		t.painting = done
	}
	t.mu.Unlock()
	if forced {
		return
	}
	defer close(done) // a panic's as well
	f()
}

// openedScreen is the screen Open returns: it tells its Terminal when the
// terminal is set up and handed back, and paints nothing once that was restored
// by hand.
type openedScreen struct {
	tcell.Screen
	term *Terminal
}

func (o *openedScreen) Fini() {
	o.term.handBack(func() bool { o.Screen.Fini(); return true })
}

func (o *openedScreen) Suspend() error {
	var err error
	o.term.handBack(func() bool { err = o.Screen.Suspend(); return err == nil })
	if err != nil {
		return fmt.Errorf("suspending the screen: %w", err)
	}
	return nil
}

func (o *openedScreen) Resume() error {
	var err error
	if !o.term.takeOver(func() { err = o.Screen.Resume() }) {
		return errRestored
	}
	if err != nil {
		return fmt.Errorf("resuming the screen: %w", err)
	}
	return nil
}

func (o *openedScreen) Show() { o.term.paint(o.Screen.Show) }

func (o *openedScreen) Sync() { o.term.paint(o.Screen.Sync) }

func (o *openedScreen) restoreTerminal() error { return o.term.Restore() }

func (o *openedScreen) lost(err error) { o.term.lost(err) }

// undoTerminal writes undoSequences to w, then restores the saved mode if
// restore is set. A w that stalls does not hold up the mode, nor does one that
// panics, which is the error: lost is given a panic that comes after that.
func undoTerminal(w io.Writer, restore func() error, lost func(error)) error {
	err := within(undoWait, func() error { fmt.Fprint(w, undoSequences); return nil }, lost)
	if restore != nil && restore() != nil {
		return err // nothing is left to try
	}
	if errors.Is(err, errLate) {
		return nil
	}
	return err
}

// drainEvents discards queued events until the queue has been quiet for
// drainIdle, or drainCap has passed.
func drainEvents(s tcell.Screen) {
	q := s.EventQ()
	limit := time.NewTimer(drainCap)
	defer limit.Stop()
	idle := time.NewTimer(drainIdle)
	defer idle.Stop()
	for {
		select {
		case _, ok := <-q:
			if !ok {
				return
			}
			idle.Reset(drainIdle)
		case <-idle.C:
			return
		case <-limit.C:
			return
		}
	}
}

// call is a function that runs in a goroutine of its own.
type call struct {
	done chan error    // what came of it, for who waits
	left chan struct{} // to be closed by who does no more
}

// begin runs f. A panic in it is what came of it, or given to lost where nobody waits for
// that any more.
func begin(f func() error, lost func(error)) call {
	c := call{make(chan error), make(chan struct{})}
	go panics.Run(f, func(err error) {
		select {
		case c.done <- err:
		case <-c.left:
			if panics.Is(err) {
				lost(err)
			}
		}
	})
	return c
}

// within runs f and returns what came of it, or errLate if it did not return inside d. A hung
// f is left behind: lost is given a panic that it ends with.
func within(d time.Duration, f func() error, lost func(error)) error {
	c := begin(f, lost)
	select {
	case err := <-c.done:
		return err
	case <-time.After(d):
		close(c.left)
		return errLate
	}
}

// lostBy is who is given a panic in a call of s that nobody waits for any more.
func lostBy(s tcell.Screen) func(error) {
	if r, ok := s.(restorer); ok {
		return r.lost
	}
	return func(err error) { panic(err) } // no Terminal's: nothing is known to restore
}

// lost ends the process by a panic that is nobody's to return, with the terminal restored by
// hand and the panic told of.
func (t *Terminal) lost(err error) {
	t.tell(errors.Join(err, panics.Catch(t.Restore)))
	t.mu.Lock()
	exit := t.exit
	t.mu.Unlock()
	if exit == nil {
		exit = os.Exit
	}
	exit(crashStatus)
}

// tell tells of the panics that err holds, if there are any, which nobody returns.
func (t *Terminal) tell(err error) {
	t.mu.Lock()
	crash := t.crash
	t.mu.Unlock()
	if panics.Is(err) {
		crash.tell(err)
	}
}

// Crash is how a crash is told of, once the terminal is restored.
type Crash struct {
	// File is the crash file. Where it is empty there is no report.
	File string
	// Say tells whoever is at the terminal, a line at a time; nil for nobody.
	Say func(line string)

	// write adds a report to the file: a test's, or logfile.AppendCrash.
	write func(path, report string) error
}

// told is err, or where that holds a panic, an ErrCrashed, once it is told of.
func (c Crash) told(err error) error {
	if !panics.Is(err) {
		return err
	}
	c.tell(err)
	return fmt.Errorf("%w: %s", ErrCrashed, inLine(err))
}

// tell says what the panics of err were, and where their reports are, and then adds those to
// the file, one after the other and in one write: the file's lock may have to be waited for. It
// waits for neither the terminal nor the disk past its bound: the process is to end.
func (c Crash) tell(err error) {
	what := "crashed: " + inLine(err)
	if c.File == "" {
		c.say(what)
		return
	}
	c.say(what + " (its report: " + c.File + ")")
	found, write := panics.All(err), c.write
	if write == nil {
		write = logfile.AppendCrash
	}
	reports := make([]string, len(found))
	for i, p := range found {
		reports[i] = p.Report()
	}
	failed := within(reportWait, func() error { return write(c.File, strings.Join(reports, "\n")) }, forgotten)
	if failed != nil {
		c.say("report not written: " + inLine(failed))
	}
}

func (c Crash) say(line string) {
	if c.Say == nil {
		return
	}
	if within(sayWait, func() error { c.Say(line); return nil }, forgotten) != nil {
		return // nothing is left to try
	}
}

// forgotten takes a panic of who was to tell of one.
func forgotten(error) {}

// inLine is what err says, in a line.
func inLine(err error) string { return strings.ReplaceAll(err.Error(), "\n", "; ") }

// finalize drains pending input and finalizes s, falling back to undoing the
// terminal setup by hand if Fini does not return, or panics. Its error is a panic.
func finalize(s tcell.Screen) error {
	drained := panics.Catch(func() error { drainEvents(s); return nil })
	fini := within(finiWait, func() error { s.Fini(); return nil }, lostBy(s))
	var undone error
	if r, ok := s.(restorer); ok && fini != nil {
		undone = r.restoreTerminal()
	}
	if errors.Is(fini, errLate) {
		fini = nil
	}
	return errors.Join(drained, fini, undone)
}

// screenOptions forces 24-bit color: tcell would pick 256 colors under
// TERM=xterm-256color without COLORTERM, which the half-block art cannot use.
func screenOptions() []tcell.TerminfoScreenOption {
	return []tcell.TerminfoScreenOption{tcell.OptColors(1 << 24)}
}

// Open creates and initializes a 24-bit screen with mouse motion events. It
// fails with ctx's error when ctx ends first, the terminal then as it was.
func (t *Terminal) Open(ctx context.Context) (tcell.Screen, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("opening the terminal: %w", err)
	}
	// tcell talks to /dev/tty; keep its original mode in case Fini hangs.
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("opening the terminal: %w", err)
	}
	state, err := term.GetState(int(tty.Fd()))
	if err != nil {
		tty.Close()
		return nil, fmt.Errorf("reading the terminal's mode: %w", err)
	}
	s, err := tcell.NewTerminfoScreen(screenOptions()...)
	if err != nil {
		tty.Close()
		return nil, fmt.Errorf("opening the screen: %w", err)
	}
	return t.start(ctx, s, func() error {
		return undoTerminal(tty, func() error { return term.Restore(int(tty.Fd()), state) }, t.lost)
	})
}

// start initializes s, which undo undoes by hand.
func (t *Terminal) start(ctx context.Context, s tcell.Screen, undo func() error) (tcell.Screen, error) {
	t.mu.Lock()
	t.undo, t.taken = undo, true
	t.mu.Unlock()
	ready := begin(s.Init, t.lost)
	var err error
	select {
	case err = <-ready.done:
	case <-ctx.Done():
		// Undoing modes while Init still sets them would miss some, so it gets
		// the time it needs, unless it is wedged.
		select {
		case err = <-ready.done:
		case <-time.After(initWait):
			close(ready.left)
			return nil, errors.Join(fmt.Errorf("starting the screen: %w", ctx.Err()), t.Restore())
		}
	}
	switch {
	case panics.Is(err): // it may have set up anything
		return nil, errors.Join(fmt.Errorf("starting the screen: %w", err), t.Restore())
	case err != nil:
		t.handBack(func() bool { return true }) // a failed Init has set nothing up
		return nil, err
	}
	s.EnableMouse(tcell.MouseMotionEvents)
	return &openedScreen{Screen: s, term: t}, nil
}

// Contain runs run, which opens t. A panic that it ends with, its own or one that it returns, is
// told of by crash, once what it left of the terminal's setup is undone by hand, and is an
// ErrCrashed; one that Guard has returned was told of already. A panic in a goroutine of t's that
// nobody waits for is told of by crash too, and ends the process.
func (t *Terminal) Contain(crash Crash, run func() error) error {
	t.mu.Lock()
	t.crash = crash
	t.mu.Unlock()
	err := panics.Catch(run)
	if panics.Is(err) {
		err = errors.Join(err, panics.Catch(t.Restore))
	}
	return crash.told(err)
}

// Guard runs run and finalizes s on every path (tcell's Fini is
// idempotent, so a caller's own deferred Fini is harmless). A panic, its own or
// one of another goroutine's that it returns, is turned into an ErrCrashed, told
// of by crash.
func Guard(s tcell.Screen, crash Crash, run func() error) error {
	err := panics.Catch(run)
	if ferr := finalize(s); ferr != nil {
		err = errors.Join(err, ferr)
	}
	return crash.told(err)
}
