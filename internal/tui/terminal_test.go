package tui

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"tuios-agent-floor/internal/panics"

	"github.com/gdamore/tcell/v3"
)

// scriptedScreen replaces the parts of a screen's life a Terminal watches.
type scriptedScreen struct {
	tcell.Screen
	init                   func() error
	fini                   func()
	failure                error // what Suspend and Resume return
	show, resume, suspend  func()
	finis, suspends, inits atomic.Int32
	frames                 atomic.Int32 // Show's and Sync's
}

func (s *scriptedScreen) Init() error {
	s.inits.Add(1)
	if s.init != nil {
		return s.init()
	}
	return nil
}

func (s *scriptedScreen) Fini() {
	s.finis.Add(1)
	if s.fini != nil {
		s.fini()
	}
}

func (s *scriptedScreen) Show() {
	s.frames.Add(1)
	if s.show != nil {
		s.show()
	}
}

func (s *scriptedScreen) Sync() { s.Show() }
func (s *scriptedScreen) Suspend() error {
	s.suspends.Add(1)
	if s.suspend != nil {
		s.suspend()
	}
	return s.failure
}

func (s *scriptedScreen) Resume() error {
	if s.resume != nil {
		s.resume()
	}
	return s.failure
}

func (s *scriptedScreen) EnableMouse(...tcell.MouseFlags) {}
func (s *scriptedScreen) EventQ() chan tcell.Event        { return nil }
func started(t *testing.T, s *scriptedScreen) (*Terminal, tcell.Screen, *restoreLog) {
	t.Helper()
	var term Terminal
	log := &restoreLog{}
	scr, err := term.start(context.Background(), s, log.undo)
	if err != nil {
		t.Fatal(err)
	}
	return &term, scr, log
}

func TestRestoreBeforeOpenLeavesTheTerminalAlone(t *testing.T) {
	var term Terminal
	if err := term.Restore(); err != nil { // nothing was set up, so nothing may be written
		t.Error(err)
	}
}

func TestRestoreUndoesARunningScreenOnce(t *testing.T) {
	inner := &scriptedScreen{}
	term, scr, log := started(t, inner)
	term.Restore()
	term.Restore()
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
	// tcell's own teardown after that would clear the shell's screen.
	scr.Fini()
	if n := inner.finis.Load(); n != 0 {
		t.Errorf("Fini reached the screen %d times after the terminal was restored by hand", n)
	}
}

func TestRestoreAfterFiniLeavesTheTerminalAlone(t *testing.T) {
	inner := &scriptedScreen{}
	term, scr, log := started(t, inner)
	scr.Fini()
	term.Restore()
	if n := log.count(); n != 0 {
		t.Errorf("undone %d times after Fini, want 0: the shell has the terminal", n)
	}
	if n := inner.finis.Load(); n != 1 {
		t.Errorf("Fini reached the screen %d times, want 1", n)
	}
}

func TestRestoreFollowsSuspendAndResume(t *testing.T) {
	term, scr, log := started(t, &scriptedScreen{})
	if err := scr.Suspend(); err != nil {
		t.Fatal(err)
	}
	term.Restore()
	if n := log.count(); n != 0 {
		t.Fatalf("undone %d times while suspended, want 0: the shell has the terminal", n)
	}
	if err := scr.Resume(); err != nil {
		t.Fatal(err)
	}
	term.Restore()
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times after resuming, want 1", n)
	}
	if err := scr.Resume(); err == nil {
		t.Error("resumed a terminal that was restored by hand")
	}
}

func TestRestoreWaitsForAFiniUnderWay(t *testing.T) {
	began := make(chan struct{})
	inner := &scriptedScreen{fini: func() { close(began); time.Sleep(50 * time.Millisecond) }}
	term, scr, log := started(t, inner)
	go scr.Fini()
	<-began
	term.Restore()
	if n := log.count(); n != 0 {
		t.Errorf("undone %d times over a Fini that finished, want 0", n)
	}
}

// One that is over is waited for no more, however it ended.
func TestNothingIsUnderWayOnceItIsOver(t *testing.T) {
	boom := false
	throws := func() {
		if boom {
			throwText(marker)
		}
	}
	term, scr, _ := started(t, &scriptedScreen{suspend: throws, resume: throws, fini: throws})
	for range 2 {
		for name, turn := range map[string]func(){
			"Suspend": func() { _ = scr.Suspend() }, "Resume": func() { _ = scr.Resume() }, "Fini": scr.Fini,
		} {
			if err := panics.Catch(func() error { turn(); return nil }); (err != nil) != boom || term.turning != nil {
				t.Errorf("%s, panics %v: %v, and it is under way: %v", name, boom, err, term.turning != nil)
			}
		}
		boom = true
	}
}

// So it does for a Resume: what that sets up is undone with the rest.
func TestRestoreWaitsForAResumeUnderWay(t *testing.T) {
	var order restoreOrder
	began := make(chan struct{})
	inner := &scriptedScreen{resume: func() { close(began); time.Sleep(50 * time.Millisecond); order.note("resumed") }}
	var term Terminal
	scr, err := term.start(context.Background(), inner, func() error { order.note("undone"); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if err := scr.Suspend(); err != nil {
		t.Fatal(err)
	}
	go func() { _ = scr.Resume() }()
	<-began
	if err := term.Restore(); err != nil {
		t.Error(err)
	}
	if got := order.all(); got != "resumed, undone" {
		t.Error(got)
	}
}

func TestRestoreDoesNotWaitForAHungResume(t *testing.T) {
	began, release := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { close(release) })
	term, scr, log := started(t, &scriptedScreen{resume: func() { close(began); <-release }})
	go func() { _ = scr.Resume() }()
	<-began
	start := time.Now()
	term.Restore()
	if took := time.Since(start); took > time.Second || log.count() != 1 {
		t.Errorf("undone %d times, after %v", log.count(), took)
	}
}

func TestRestoreDoesNotWaitForAHungFini(t *testing.T) {
	began, release := make(chan struct{}), make(chan struct{})
	inner := &scriptedScreen{fini: func() { close(began); <-release }}
	t.Cleanup(func() { close(release) })
	term, scr, log := started(t, inner)
	go scr.Fini()
	<-began
	start := time.Now()
	term.Restore()
	if took := time.Since(start); took > time.Second {
		t.Errorf("Restore took %v behind a hung Fini", took)
	}
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
}

func TestGuardRestoresATerminalWhoseFiniHangs(t *testing.T) {
	release := make(chan struct{})
	inner := &scriptedScreen{fini: func() { <-release }}
	t.Cleanup(func() { close(release) })
	_, scr, log := started(t, inner)
	if err := Guard(scr, Crash{File: crashFile(t)}, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
}

func TestOpenAfterTheRunEndedTouchesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var term Terminal
	if _, err := term.Open(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Open = %v, want %v", err, context.Canceled)
	}
}

// tcell's Init waits up to a second for the terminal's answers: a signal in
// that time still ends in a screen, which Guard finalizes as usual.
func TestASignalDuringInitLetsItFinish(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	inner := &scriptedScreen{init: func() error { cancel(); time.Sleep(50 * time.Millisecond); return nil }}
	var term Terminal
	var log restoreLog
	scr, err := term.start(ctx, inner, log.undo)
	if err != nil || scr == nil {
		t.Fatalf("start = %v, %v, want a screen", scr, err)
	}
	if n := log.count(); n != 0 {
		t.Errorf("undone by hand %d times, want 0", n)
	}
}

func TestASignalDuringAWedgedInitRestores(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	inner := &scriptedScreen{init: func() error { cancel(); <-release; return nil }}
	var term Terminal
	var log restoreLog
	startedAt := time.Now()
	if _, err := term.start(ctx, inner, log.undo); !errors.Is(err, context.Canceled) {
		t.Fatalf("start = %v, want %v", err, context.Canceled)
	}
	if took := time.Since(startedAt); took > initWait+time.Second {
		t.Errorf("gave up on Init after %v", took)
	}
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
}

var (
	errNoCharset = errors.New("no charset")
	errNoTTY     = errors.New("no tty")
)

// A terminal whose Suspend failed is still the office's, so Restore undoes it.
func TestAFailedSuspendKeepsTheTerminalAndItsError(t *testing.T) {
	inner := &scriptedScreen{}
	term, scr, log := started(t, inner)
	inner.failure = errNoTTY
	if err := scr.Resume(); !errors.Is(err, errNoTTY) {
		t.Errorf("Resume = %v, want %v", err, errNoTTY)
	}
	if err := scr.Suspend(); !errors.Is(err, errNoTTY) {
		t.Errorf("Suspend = %v, want %v", err, errNoTTY)
	}
	term.Restore()
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
}

func TestAFailedInitLeavesTheTerminalAlone(t *testing.T) {
	inner := &scriptedScreen{init: func() error { return errNoCharset }}
	var term Terminal
	var log restoreLog
	if _, err := term.start(context.Background(), inner, log.undo); err == nil || !strings.Contains(err.Error(), "no charset") {
		t.Fatalf("start = %v, want the Init error", err)
	}
	term.Restore()
	if n := log.count(); n != 0 {
		t.Errorf("undone %d times, want 0: nothing was set up", n)
	}
}
