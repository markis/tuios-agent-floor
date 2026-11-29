package tui

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/internal/ending"
)

// restoreLog counts how often a terminal was undone by hand.
type restoreLog struct {
	mu sync.Mutex
	n  int
}

func (r *restoreLog) undo() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.n++
	return nil
}

func (r *restoreLog) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

// watch is a watch of an injected signal channel, and what it did.
type watch struct {
	sigs  chan os.Signal
	ended <-chan struct{}
	exits chan int
}

// stepping is a clock that steps a second whenever it is read: each signal is long after the one
// before it.
func stepping() func() time.Time {
	at := time.Now()
	return func() time.Time {
		at = at.Add(time.Second)
		return at
	}
}

// endedBy starts watching an injected signal channel and reports what it did.
func endedBy(t *testing.T, term *Terminal) watch {
	t.Helper()
	w := watch{sigs: make(chan os.Signal), exits: make(chan int, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	w.ended = ctx.Done()
	go term.endOn(w.sigs, stepping(), func(os.Signal) { cancel() }, func(code int) { w.exits <- code })
	return w
}

func TestTheFirstSignalEndsTheRunAndDoesNotExit(t *testing.T) {
	var log restoreLog
	term := &Terminal{undo: log.undo, taken: true}
	w := endedBy(t, term)
	select {
	case <-w.ended:
		t.Fatal("the run ended before any signal")
	default:
	}
	w.sigs <- syscall.SIGINT
	select {
	case <-w.ended:
	case <-time.After(2 * time.Second):
		t.Fatal("the run did not end")
	}
	select {
	case code := <-w.exits:
		t.Fatalf("one signal exited with %d", code)
	case <-time.After(50 * time.Millisecond):
	}
	if n := log.count(); n != 0 {
		t.Errorf("one signal restored the terminal by hand %d times", n)
	}
}

func TestASecondSignalRestoresBeforeItExits(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		var log restoreLog
		term := &Terminal{undo: log.undo, taken: true}
		sigs := make(chan os.Signal)
		codes := make(chan int, 1)
		restoredFirst := false
		go term.endOn(sigs, stepping(), func(os.Signal) {}, func(code int) {
			restoredFirst = log.count() == 1
			codes <- code
		})
		sigs <- syscall.SIGTERM
		sigs <- sig
		select {
		case code := <-codes:
			if code != 128+int(sig) {
				t.Errorf("%v: exit %d, want %d", sig, code, 128+int(sig))
			}
			if !restoredFirst {
				t.Errorf("%v: exited before the terminal was restored", sig)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%v: the second signal did nothing", sig)
		}
	}
}

// Those that come at once are one request: the terminal is left to the run, which ends by
// itself.
func TestSignalsAtOnceRestoreNothing(t *testing.T) {
	var log restoreLog
	term := &Terminal{undo: log.undo, taken: true}
	sigs, at, ends := make(chan os.Signal, 8), time.Now(), 0
	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT} {
		sigs <- sig
	}
	close(sigs)
	term.endOn(sigs, func() time.Time { return at }, func(os.Signal) { ends++ }, func(code int) { t.Errorf("exits with %d", code) })
	if n := log.count(); n != 0 || ends != 1 {
		t.Errorf("the terminal is undone %d times, and the run ended %d times", n, ends)
	}
}

// A run stuck where it cannot see its context end (a wedged paint, a stalled
// write) is what the second signal is for.
func TestASecondSignalEndsAStuckRun(t *testing.T) {
	var log restoreLog
	term := &Terminal{undo: log.undo, taken: true}
	w := endedBy(t, term)
	s, _ := newTestScreen(t, 2, 2)
	stuck := make(chan struct{})
	done := make(chan struct{})
	// Made here, so that its directory is removed after the cleanup that waits for the run.
	crash := Crash{File: crashFile(t)}
	go func() {
		defer close(done)
		_ = Guard(&openedScreen{Screen: s, term: term}, crash, func() error { <-stuck; return nil })
	}()
	t.Cleanup(func() { close(stuck); <-done })
	w.sigs <- syscall.SIGTERM
	w.sigs <- syscall.SIGTERM
	select {
	case <-w.exits:
	case <-time.After(2 * time.Second):
		t.Fatal("the second signal did not end the process")
	}
	if n := log.count(); n != 1 {
		t.Errorf("terminal undone %d times, want 1", n)
	}
}

// A hangup after the first signal says nothing, however many come: a terminal that closes sends
// two, its shell's and the kernel's. Another signal is a second request still.
func TestAnotherHangupIsNoSecondRequest(t *testing.T) {
	for _, first := range []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM} {
		var log restoreLog
		term := &Terminal{undo: log.undo, taken: true}
		w := endedBy(t, term)
		for _, sig := range []syscall.Signal{first, syscall.SIGHUP, syscall.SIGHUP, syscall.SIGHUP} {
			w.sigs <- sig
		}
		select {
		case code := <-w.exits:
			t.Fatalf("a hangup after %v exits with %d", first, code)
		case <-time.After(50 * time.Millisecond):
		}
		if n := log.count(); n != 0 {
			t.Errorf("a hangup after %v undoes the terminal %d times", first, n)
		}
		w.sigs <- syscall.SIGQUIT
		select {
		case code := <-w.exits:
			if code != 128+int(syscall.SIGQUIT) || log.count() != 1 {
				t.Errorf("exits with %d, the terminal undone %d times", code, log.count())
			}
		case <-time.After(patience):
			t.Fatal("the second signal did nothing")
		}
	}
}

func TestEverySignalThatEndsTheRunIsCaught(t *testing.T) {
	guard := make(chan os.Signal, 64) // whatever the watch does not catch does nothing
	signal.Notify(guard, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(guard)
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP} {
		var term Terminal
		ctx, stop := term.NotifyEnd(func(code int) { t.Errorf("%v exited with %d", sig, code) })
		if err := syscall.Kill(syscall.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
			t.Errorf("%v did not end the run", sig)
		}
		// A hangup's end is told by its cause: the input fails at about the same time.
		if cause := context.Cause(ctx); (sig == syscall.SIGHUP) != errors.Is(cause, ending.ErrHangup) {
			t.Errorf("%v: the cause is %v", sig, cause)
		}
		stop()
	}
}

func TestTheWatchMayBeStoppedAgain(t *testing.T) {
	var term Terminal
	ctx, stop := term.NotifyEnd(func(code int) { t.Errorf("exited with %d", code) })
	for range 3 {
		stop()
	}
	if ctx.Err() == nil {
		t.Error("the context outlived its watch")
	}
}

func TestStopEndsTheWatch(t *testing.T) {
	var term Terminal
	ctx, stop := term.NotifyEnd(func(code int) { t.Errorf("exited with %d", code) })
	stop()
	if ctx.Err() == nil {
		t.Error("the context outlived its watch")
	}
	// Keep the test process alive while checking that nothing is caught any
	// more: a watch still running would exit on the second signal.
	guard := make(chan os.Signal, 1)
	signal.Notify(guard, syscall.SIGHUP)
	defer signal.Stop(guard)
	for range 2 {
		if err := syscall.Kill(syscall.Getpid(), syscall.SIGHUP); err != nil {
			t.Fatal(err)
		}
		<-guard
	}
	time.Sleep(50 * time.Millisecond) // an exit would have been reported by now
}

func TestUndoTerminalRestoresTheModeWhenTheWriteHangs(t *testing.T) {
	w := &hungWriter{release: make(chan struct{})}
	t.Cleanup(func() { close(w.release) })
	restored := make(chan struct{})
	start := time.Now()
	if err := undoTerminal(w, func() error { close(restored); return nil }, func(err error) { t.Error(err) }); err != nil {
		t.Error(err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("undoTerminal took %v on a stalled terminal", took)
	}
	select {
	case <-restored:
	default:
		t.Fatal("the terminal's mode was not restored")
	}
}

type hungWriter struct{ release chan struct{} }

func (h *hungWriter) Write(p []byte) (int, error) { <-h.release; return len(p), nil }

func TestUndoTerminalWritesTheSequencesThenRestoresTheMode(t *testing.T) {
	var out strings.Builder
	written := ""
	if err := undoTerminal(&out, func() error { written = out.String(); return nil }, func(err error) { t.Error(err) }); err != nil {
		t.Error(err)
	}
	if written != undoSequences {
		t.Errorf("wrote %q before restoring the mode, want %q", written, undoSequences)
	}
}
