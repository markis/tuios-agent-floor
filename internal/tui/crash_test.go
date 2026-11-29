package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/internal/panics"

	"github.com/gdamore/tcell/v3"
)

// What becomes of a panic: the terminal is restored, whichever goroutine it was in, and the
// report says what it was and where, and not a word of what it was with.

// marker is what a panic must not say.
const marker = "Qz7Said"

// patience bounds every wait for something that a goroutine of the terminal's does: a hang
// guard, never a verdict.
const patience = 30 * time.Second

//go:noinline
func throwText(text string) { panic(text) }

// crashFile is a crash file's path in a state directory that is not there yet.
func crashFile(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "state", "tuios-agent-floor", "crash.log")
}

// crashText is what a crash file holds.
func crashText(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(text)
}

// reports is how many reports it holds.
func reports(t *testing.T, path string) int {
	t.Helper()
	return strings.Count(crashText(t, path), "\npanic with a ")
}

// wantReport fails unless the crash file holds one report, of a panic with text in throwText,
// which frames besides name where.
func wantReport(t *testing.T, path, where string) {
	t.Helper()
	text, n := crashText(t, path), reports(t, path)
	const thrown = "panic with a string\n\ttuios-agent-floor/internal/tui.throwText (crash_test.go:"
	if n != 1 || !strings.Contains(text, thrown) || !strings.Contains(text, where) {
		t.Errorf("%d reports, want one of %s: %q", n, where, text)
	}
	if strings.Contains(text, marker) {
		t.Errorf("it says what the panic was with: %q", text)
	}
}

// wantPanic fails unless err is a panic that is to be reported still, with text in throwText.
func wantPanic(t *testing.T, err error) {
	t.Helper()
	if _, ok := errors.AsType[*panics.Error](err); !ok || !strings.Contains(err.Error(), "tui.throwText") {
		t.Fatalf("%v is no panic", err)
	}
	if strings.Contains(err.Error(), marker) {
		t.Errorf("%v", err)
	}
}

// wantReported fails unless err says that there was a panic, which was told of.
func wantReported(t *testing.T, err error) {
	t.Helper()
	const thrown = "panic with a string at tuios-agent-floor/internal/tui.throwText"
	if !errors.Is(err, ErrCrashed) || !strings.Contains(err.Error(), thrown) || strings.Contains(err.Error(), marker) {
		t.Fatalf("%v", err)
	}
	if panics.Is(err) {
		t.Errorf("%v is to be told of once more", err)
	}
}

// sayings is what a crash says.
type sayings struct {
	mu    sync.Mutex
	lines []string
	// held holds up every line until it is closed, where it is there.
	held chan struct{}
}

func (s *sayings) say(line string) {
	if s.held != nil {
		<-s.held
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = append(s.lines, line)
}

func (s *sayings) all() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines)
}

// ---- Guard ----

func TestGuardReportsAPanicWithoutItsValue(t *testing.T) {
	s, path := newCountingScreen(t), crashFile(t)
	wantReported(t, Guard(s, Crash{File: path}, func() error { throwText(marker); return nil }))
	if s.finis != 1 {
		t.Errorf("Fini called %d times, want 1", s.finis)
	}
	wantReport(t, path, "tui.TestGuardReportsAPanicWithoutItsValue")
}

// What the runtime says of an error of its own quotes nothing.
func TestGuardReportsWhatTheRuntimeSays(t *testing.T) {
	path := crashFile(t)
	err := Guard(newCountingScreen(t), Crash{File: path}, func() error { return []error{errPlain}[len(os.Args)+len(marker)] })
	for _, said := range []string{crashText(t, path), err.Error()} {
		if n := reports(t, path); n != 1 || !strings.Contains(said, "index out of range [") || !strings.Contains(said, "] with length 1") {
			t.Errorf("%d reports, %q", n, said)
		}
	}
}

// An error that run returns for a panic of another goroutine is one too. Any other is none.
func TestGuardReportsAPanicThatRunReturns(t *testing.T) {
	s, path := newCountingScreen(t), crashFile(t)
	elsewhere := panics.Catch(func() error { throwText(marker); return nil })
	err := Guard(s, Crash{File: path}, func() error {
		if s.finis != 0 {
			t.Error("finalized before it ran")
		}
		return errors.Join(elsewhere)
	})
	wantReported(t, err)
	wantReport(t, path, "panics.Run")
	if s.finis != 1 {
		t.Errorf("Fini called %d times, want 1", s.finis)
	}
	if err := Guard(s, Crash{File: path}, func() error { return errPlain }); !errors.Is(err, errPlain) {
		t.Errorf("%v", err)
	}
	if n := reports(t, path); n != 1 {
		t.Errorf("%d reports, and one panic", n)
	}
}

// The terminal is restored before anything is written: a disk may hang.
func TestGuardRestoresBeforeItReports(t *testing.T) {
	path, finis := crashFile(t), 0
	inner := &scriptedScreen{fini: func() {
		finis++
		if reports(t, path) != 0 {
			t.Error("reported before the terminal was restored")
		}
	}}
	_, scr, _ := started(t, inner)
	wantReported(t, Guard(scr, Crash{File: path}, func() error { throwText(marker); return nil }))
	if finis != 1 {
		t.Errorf("Fini called %d times, want 1", finis)
	}
}

// With nowhere to write, or no right to, it is an error all the same.
func TestGuardReportsWithNowhereToWrite(t *testing.T) {
	wantReported(t, Guard(newCountingScreen(t), Crash{}, func() error { throwText(marker); return nil }))

	path, victim := crashFile(t), filepath.Join(t.TempDir(), "victim")
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(victim, nil, 0o600), os.Symlink(victim, path)); err != nil {
		t.Fatal(err)
	}
	says := &sayings{}
	crash := Crash{File: path, Say: says.say}
	wantReported(t, Guard(newCountingScreen(t), crash, func() error { throwText(marker); return nil }))
	lines := says.all()
	if len(lines) != 2 || !strings.HasPrefix(lines[1], "report not written: ") || !strings.Contains(lines[1], "the crash report") {
		t.Errorf("it says %q", lines)
	}
	if text := crashText(t, victim); text != "" {
		t.Errorf("the link was followed: %q", text)
	}
}

// Fini runs in a goroutine of its own: a panic there is Guard's, and the terminal is undone by
// hand in its place.
func TestAPanicInFiniIsGuards(t *testing.T) {
	path := crashFile(t)
	_, scr, log := started(t, &scriptedScreen{fini: func() { throwText(marker) }})
	wantReported(t, Guard(scr, Crash{File: path}, func() error { return nil }))
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
	wantReport(t, path, "tui.(*openedScreen).Fini")
}

// ---- before Guard ----

// Contain is Guard's for what comes before there is a screen: what is set up by then is undone
// by hand.
func TestContainRestoresWhatWasSetUp(t *testing.T) {
	path := crashFile(t)
	var term Terminal
	wantReported(t, term.Contain(Crash{File: path}, func() error { throwText(marker); return nil }))
	wantReport(t, path, "tui.TestContainRestoresWhatWasSetUp")

	path = crashFile(t)
	log := &restoreLog{}
	wantReported(t, term.Contain(Crash{File: path}, func() error {
		if _, err := term.start(context.Background(), &scriptedScreen{}, log.undo); err != nil {
			return err
		}
		throwText(marker)
		return nil
	}))
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
	wantReport(t, path, "tui.TestContainRestoresWhatWasSetUp")
}

// What Guard has told of is told of once, and the terminal is left as Guard left it.
func TestContainLeavesToGuardWhatIsGuards(t *testing.T) {
	path := crashFile(t)
	var term Terminal
	log, inner := &restoreLog{}, &scriptedScreen{}
	wantReported(t, term.Contain(Crash{File: path}, func() error {
		scr, err := term.start(context.Background(), inner, log.undo)
		if err != nil {
			return err
		}
		return Guard(scr, Crash{File: path}, func() error { throwText(marker); return nil })
	}))
	wantReport(t, path, "tui.TestContainLeavesToGuardWhatIsGuards")
	if log.count() != 0 || inner.finis.Load() != 1 {
		t.Errorf("undone by hand %d times, and finalized %d times", log.count(), inner.finis.Load())
	}
	if err := term.Contain(Crash{File: path}, func() error { return errPlain }); !errors.Is(err, errPlain) || err.Error() != errPlain.Error() {
		t.Errorf("%v", err)
	}
	if err := term.Contain(Crash{File: path}, func() error { return nil }); err != nil {
		t.Error(err)
	}
}

// ---- goroutines that are waited for ----

func TestAPanicInInitIsOpens(t *testing.T) {
	path := crashFile(t)
	var term Terminal
	log := &restoreLog{}
	wantReported(t, term.Contain(Crash{File: path}, func() error {
		scr, err := term.start(context.Background(), &scriptedScreen{init: func() error { throwText(marker); return nil }}, log.undo)
		wantPanic(t, err)
		if scr != nil {
			t.Error("there is a screen")
		}
		// It may have set up any of the terminal.
		if n := log.count(); n != 1 {
			t.Errorf("undone %d times, want 1", n)
		}
		return err
	}))
	wantReport(t, path, "tui.(*scriptedScreen).Init")
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
}

// One that panics as the run ends is told as that still.
func TestAPanicInInitAsTheRunEndsIsOpens(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var term Terminal
	log := &restoreLog{}
	_, err := term.start(ctx, &scriptedScreen{init: func() error {
		cancel()
		time.Sleep(50 * time.Millisecond)
		throwText(marker)
		return nil
	}}, log.undo)
	wantPanic(t, err)
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
}

// panickyScreen panics as it is suspended.
type panickyScreen struct{ tcell.Screen }

func (*panickyScreen) Suspend() error { throwText(marker); return nil }

func TestAPanicInSuspendIsRuns(t *testing.T) {
	h := startApp(t, 20, 10, func(s tcell.Screen) tcell.Screen { return &panickyScreen{s} })
	eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
	h.key("\x1a")
	wantPanic(t, h.waitDone())
}

// badWriter panics as it is written to.
type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { throwText(marker); return 0, nil }

// The mode is restored though the sequences could not be written.
func TestAPanicWhileUndoingIsRestores(t *testing.T) {
	restored := 0
	var term Terminal
	if _, err := term.start(context.Background(), &scriptedScreen{}, func() error {
		return undoTerminal(badWriter{}, func() error { restored++; return nil }, term.lost)
	}); err != nil {
		t.Fatal(err)
	}
	wantPanic(t, term.Restore())
	if err := term.Restore(); err != nil || restored != 1 {
		t.Errorf("%v, and the mode was restored %d times", err, restored)
	}
}

// ---- goroutines that nobody waits for any more ----

// leaver records the end of the process, which it stands in for.
type leaver struct {
	mu    sync.Mutex
	codes []int
	left  chan struct{}
	// restored is whether the terminal was by then, and reported how many crashes were.
	restored, reported int
}

// lostTerminal is a terminal that is taken, and who sees its process end.
func lostTerminal(t *testing.T) (*Terminal, *restoreLog, *leaver, string) {
	t.Helper()
	path := crashFile(t)
	term, log, l := &Terminal{}, &restoreLog{}, &leaver{left: make(chan struct{}, 8)}
	term.crash = Crash{File: path}
	term.exit = func(code int) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.codes = append(l.codes, code)
		l.restored = log.count()
		l.reported = reports(t, path)
		l.left <- struct{}{}
	}
	return term, log, l, path
}

// wantLeft fails unless the process was ended, once, as a crash is: with the terminal restored and
// the crash told of by then.
func (l *leaver) wantLeft(t *testing.T) {
	t.Helper()
	select {
	case <-l.left:
	case <-time.After(patience):
		t.Fatal("the process goes on")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.codes) != 1 || l.codes[0] != 1 || l.restored != 1 || l.reported != 1 {
		t.Errorf("exits with %v, the terminal undone %d times and %d reports by then", l.codes, l.restored, l.reported)
	}
}

func TestAPanicInAnInitThatWasGivenUpEndsTheProcess(t *testing.T) {
	term, log, l, path := lostTerminal(t)
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	inner := &scriptedScreen{init: func() error { cancel(); <-release; throwText(marker); return nil }}
	if _, err := term.start(ctx, inner, log.undo); !errors.Is(err, context.Canceled) {
		t.Fatalf("start = %v", err)
	}
	if reports(t, path) != 0 {
		t.Error("reported, and nothing has panicked")
	}
	close(release)
	l.wantLeft(t)
	wantReport(t, path, "tui.(*scriptedScreen).Init")
}

func TestAPanicInAFiniThatWasGivenUpEndsTheProcess(t *testing.T) {
	term, log, l, path := lostTerminal(t)
	release := make(chan struct{})
	scr, err := term.start(context.Background(), &scriptedScreen{fini: func() { <-release; throwText(marker) }}, log.undo)
	if err != nil {
		t.Fatal(err)
	}
	if err := Guard(scr, Crash{File: path}, func() error { return nil }); err != nil {
		t.Errorf("a Fini that hangs is %v", err)
	}
	close(release)
	l.wantLeft(t)
	wantReport(t, path, "tui.(*openedScreen).Fini")
}

// hungSuspend suspends no sooner than it is let, and panics then.
type hungSuspend struct {
	tcell.Screen

	release chan struct{}
}

func (h *hungSuspend) Suspend() error { <-h.release; throwText(marker); return nil }

func TestAPanicInASuspendThatWasGivenUpEndsTheProcess(t *testing.T) {
	term, log, l, path := lostTerminal(t)
	release := make(chan struct{})
	inner, _ := newTestScreen(t, 20, 10)
	term.undo, term.taken = log.undo, true
	app := NewApp(&openedScreen{Screen: &hungSuspend{inner, release}, term: term}, (&fakePainter{}).paint, newClock().now)
	if err := app.suspend(context.Background()); !errors.Is(err, errSuspendTimeout) {
		t.Fatalf("suspend = %v", err)
	}
	close(release)
	l.wantLeft(t)
	wantReport(t, path, "tui.(*hungSuspend).Suspend")
}

// slowWriter takes nothing until it is let, and panics then.
type slowWriter struct{ release chan struct{} }

func (s *slowWriter) Write([]byte) (int, error) { <-s.release; throwText(marker); return 0, nil }

func TestAPanicInAnUndoThatWasGivenUpEndsTheProcess(t *testing.T) {
	term, log, l, path := lostTerminal(t)
	w := &slowWriter{make(chan struct{})}
	if _, err := term.start(context.Background(), &scriptedScreen{}, func() error {
		return errors.Join(undoTerminal(w, nil, term.lost), log.undo())
	}); err != nil {
		t.Fatal(err)
	}
	if err := term.Restore(); err != nil {
		t.Errorf("a write that hangs is %v", err)
	}
	close(w.release)
	l.wantLeft(t)
	wantReport(t, path, "tui.(*slowWriter).Write")
}

func TestAPanicInTheSignalsWatchEndsTheProcess(t *testing.T) {
	for name, end := range map[string]func(*Terminal, chan os.Signal){
		"as it ends the run": func(term *Terminal, sigs chan os.Signal) {
			term.endOn(sigs, stepping(), func(os.Signal) { throwText(marker) }, func(int) {})
		},
		"as it ends the process": func(term *Terminal, sigs chan os.Signal) {
			term.endOn(sigs, stepping(), func(os.Signal) {}, func(int) { throwText(marker) })
		},
	} {
		term, log, l, path := lostTerminal(t)
		if _, err := term.start(context.Background(), &scriptedScreen{}, log.undo); err != nil {
			t.Fatal(err)
		}
		sigs := make(chan os.Signal, 2)
		sigs <- os.Interrupt
		sigs <- os.Interrupt
		go end(term, sigs)
		l.wantLeft(t)
		wantReport(t, path, "tui.(*Terminal).endOn")
		if t.Failed() {
			t.Fatal(name)
		}
	}
}

// One while a second signal restores the terminal is told of, and the process ends as the signal
// has it.
func TestAPanicWhileASecondSignalRestoresIsReported(t *testing.T) {
	path := crashFile(t)
	term := &Terminal{taken: true, crash: Crash{File: path}}
	term.undo = func() error { return undoTerminal(badWriter{}, nil, term.lost) }
	sigs, codes := make(chan os.Signal, 2), make(chan int, 8)
	sigs <- syscall.SIGINT
	sigs <- syscall.SIGTERM
	term.endOn(sigs, stepping(), func(os.Signal) {}, func(code int) { codes <- code })
	if len(codes) != 1 || <-codes != 128+int(syscall.SIGTERM) {
		t.Error("the process does not end by its signal")
	}
	wantReport(t, path, "tui.badWriter.Write")
}

// What ends in time, or late and without a panic, ends nothing else.
func TestWithinSaysWhatCameOfACall(t *testing.T) {
	var lost []error
	took := func(err error) { lost = append(lost, err) }
	if err := within(patience, func() error { return nil }, took); err != nil {
		t.Error(err)
	}
	if err := within(patience, func() error { return errPlain }, took); !errors.Is(err, errPlain) {
		t.Error(err)
	}
	wantPanic(t, within(patience, func() error { throwText(marker); return nil }, took))
	release, ended := make(chan struct{}), make(chan struct{})
	if err := within(time.Millisecond, func() error { defer close(ended); <-release; return errPlain }, took); !errors.Is(err, errLate) {
		t.Error(err)
	}
	close(release)
	<-ended
	time.Sleep(20 * time.Millisecond)
	if len(lost) != 0 {
		t.Errorf("%v", lost)
	}
}
