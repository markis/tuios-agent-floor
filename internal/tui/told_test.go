package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// How a crash is told of.

// What it was, and where its report is, is said before the report is written, in one line.
func TestACrashIsSaidBeforeItIsReported(t *testing.T) {
	says, path := &sayings{}, "/state/tuios-agent-floor/crash.log"
	written := 0
	crash := Crash{File: path, Say: says.say, write: func(to, report string) error {
		written++
		lines := says.all()
		if len(lines) != 1 || !strings.HasPrefix(lines[0], "crashed: panic with a string at ") || !strings.Contains(lines[0], path) ||
			strings.ContainsAny(lines[0], "\n\t") || strings.Contains(lines[0], marker) {
			t.Errorf("by then it says %q", lines)
		}
		if to != path || !strings.HasPrefix(report, "panic with a string\n\t") {
			t.Errorf("%q is written to %s", report, to)
		}
		return nil
	}}
	wantReported(t, Guard(newCountingScreen(t), crash, func() error { throwText(marker); return nil }))
	if lines := says.all(); written != 1 || len(lines) != 1 {
		t.Errorf("written %d times, and said %q", written, lines)
	}
}

// hung is a crash whose report is never written, and that does not go on until the test ends.
func hung(t *testing.T, says *sayings) Crash {
	t.Helper()
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	return Crash{File: "/state/tuios-agent-floor/crash.log", Say: says.say, write: func(string, string) error { <-release; return nil }}
}

// wantSaidLate fails unless a crash, and that its report was late, is what says says.
func (s *sayings) wantSaidLate(t *testing.T) {
	t.Helper()
	lines := s.all()
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "crashed: panic with a string at ") ||
		!strings.HasPrefix(lines[1], "report not written: ") {
		t.Errorf("it says %q", lines)
	}
}

// A disk that hangs holds up neither what is said nor the end.
func TestAReportThatHangsIsNotWaitedFor(t *testing.T) {
	says := &sayings{}
	crash := hung(t, says)
	ended := make(chan error, 1)
	go func() { ended <- Guard(newCountingScreen(t), crash, func() error { throwText(marker); return nil }) }()
	select {
	case err := <-ended:
		wantReported(t, err)
	case <-time.After(patience):
		t.Fatal("it is waited for")
	}
	says.wantSaidLate(t)
	if reportWait < time.Second || reportWait > 3*time.Second {
		t.Errorf("a report is waited for %v, and the lock on its file a second", reportWait)
	}
}

// Nor does it hold up the end of a process by a goroutine that nobody waits for: the watch of
// the signals, which heeds none any more.
func TestAReportThatHangsHoldsNoEndUp(t *testing.T) {
	term, _, l, _ := lostTerminal(t)
	says := &sayings{}
	term.crash = hung(t, says)
	sigs := make(chan os.Signal, 1)
	sigs <- os.Interrupt
	go term.endOn(sigs, time.Now, func(os.Signal) { throwText(marker) }, func(int) {})
	select {
	case <-l.left:
	case <-time.After(patience):
		t.Fatal("the process goes on")
	}
	says.wantSaidLate(t)
	if l.codes[0] != 1 {
		t.Errorf("exits with %v", l.codes)
	}
}

// A terminal that stalls holds up neither the report nor the end.
func TestACrashThatCannotBeSaidIsReported(t *testing.T) {
	path, says := crashFile(t), &sayings{held: make(chan struct{})}
	defer close(says.held)
	ended := make(chan error, 1)
	go func() {
		ended <- Guard(newCountingScreen(t), Crash{File: path, Say: says.say}, func() error { throwText(marker); return nil })
	}()
	select {
	case err := <-ended:
		wantReported(t, err)
	case <-time.After(patience):
		t.Fatal("it is waited for")
	}
	wantReport(t, path, "tui.TestACrashThatCannotBeSaidIsReported")
}

// A write that panics is a report that is not written.
func TestAReportThatPanicsIsNotWritten(t *testing.T) {
	says := &sayings{}
	crash := Crash{File: "/state/crash.log", Say: says.say, write: func(string, string) error { throwText(marker); return nil }}
	wantReported(t, Guard(newCountingScreen(t), crash, func() error { throwText(marker); return nil }))
	says.wantSaidLate(t)
}

// Two at once are one write: the time that there is for it all goes to one wait for the file's lock.
func TestThePanicsOfARunAreWrittenAtOnce(t *testing.T) {
	var written []string
	crash := Crash{File: "/state/crash.log", write: func(_, report string) error { written = append(written, report); return nil }}
	_, scr, _ := started(t, &scriptedScreen{fini: func() { throw(errPlain) }})
	wantReported(t, Guard(scr, crash, func() error { throwText(marker); return nil }))
	if len(written) != 1 {
		t.Fatalf("written %d times: %q", len(written), written)
	}
	first, second, _ := strings.Cut(written[0], "panic with a *errors.errorString\n\t")
	if !strings.HasPrefix(first, "panic with a string\n\t") || !strings.HasSuffix(first, "\n") || !strings.Contains(second, "tui.throw (") {
		t.Errorf("%q", written[0])
	}
}

// Each of two is in the file, though another program has its lock for good.
func TestThePanicsOfARunAreReportedPastALockThatIsHeld(t *testing.T) {
	path, says := crashFile(t), &sayings{}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	other, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := unix.Flock(int(other.Fd()), unix.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	_, scr, _ := started(t, &scriptedScreen{fini: func() { throw(errPlain) }})
	wantReported(t, Guard(scr, Crash{File: path, Say: says.say}, func() error { throwText(marker); return nil }))
	if n := reports(t, path); n != 2 {
		t.Errorf("%d reports: %q", n, crashText(t, path))
	}
	if lines := says.all(); len(lines) != 1 {
		t.Errorf("it says %q", lines)
	}
}

// Each of two is reported, one after the other, and said.
func TestThePanicsOfARunAndOfItsEndAreBothReported(t *testing.T) {
	path, says := crashFile(t), &sayings{}
	_, scr, log := started(t, &scriptedScreen{fini: func() { throw(errPlain) }})
	err := Guard(scr, Crash{File: path, Say: says.say}, func() error { throwText(marker); return nil })
	wantReported(t, err)
	text := crashText(t, path)
	first, second := strings.Index(text, "\npanic with a string\n"), strings.Index(text, "\npanic with a *errors.errorString\n")
	if reports(t, path) != 2 || first < 0 || second < first {
		t.Errorf("reported %q", text)
	}
	lines := says.all()
	if len(lines) != 1 || !strings.Contains(lines[0], "a string at ") || !strings.Contains(lines[0], "a *errors.errorString at ") ||
		strings.Contains(lines[0], "\n") {
		t.Errorf("it says %q", lines)
	}
	if log.count() != 1 {
		t.Errorf("undone %d times", log.count())
	}
}

//go:noinline
func throw(v any) { panic(v) }

// ---- what is no panic, and no end either ----

// A run that ends its goroutine is finalized, as one that panics, and ends nobody else's.
func TestGuardFinalizesAfterAGoexit(t *testing.T) {
	s, path := newCountingScreen(t), crashFile(t)
	ended := make(chan error, 1)
	go func() { ended <- Guard(s, Crash{File: path}, func() error { runtime.Goexit(); return nil }) }()
	select {
	case err := <-ended:
		if !errors.Is(err, ErrCrashed) || !strings.Contains(err.Error(), "ended by itself at ") {
			t.Errorf("%v", err)
		}
	case <-time.After(patience):
		t.Fatal("Guard did not return")
	}
	if s.finis != 1 {
		t.Errorf("Fini called %d times, want 1", s.finis)
	}
	if text := crashText(t, path); !strings.Contains(text, "\nended by itself\n\t") ||
		!strings.Contains(text, "tui.TestGuardFinalizesAfterAGoexit") {
		t.Errorf("reported %q", text)
	}
}

// So is what opens the terminal.
func TestContainRestoresAfterAGoexit(t *testing.T) {
	var term Terminal
	path, log := crashFile(t), &restoreLog{}
	ended := make(chan error, 1)
	go func() {
		ended <- term.Contain(Crash{File: path}, func() error {
			_, err := term.start(context.Background(), &scriptedScreen{init: func() error { runtime.Goexit(); return nil }}, log.undo)
			return err
		})
	}()
	select {
	case err := <-ended:
		if !errors.Is(err, ErrCrashed) || !strings.Contains(err.Error(), "ended by itself at ") {
			t.Errorf("%v", err)
		}
	case <-time.After(patience):
		t.Fatal("Contain did not return")
	}
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
}
