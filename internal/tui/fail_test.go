package tui

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// A failure elsewhere.

// doneCounter counts how often it is asked for its end: once a turn of the app's loop.
type doneCounter struct {
	context.Context //nolint:containedctx // it is one

	asked atomic.Int64
}

func (d *doneCounter) Done() <-chan struct{} {
	d.asked.Add(1)
	return d.Context.Done()
}

// runs is an app that runs, with what fails it, and what its Run returns.
func runs(t *testing.T, failed <-chan error) (*fakePainter, *doneCounter, <-chan error) {
	t.Helper()
	s, _ := newTestScreen(t, 20, 10)
	p := &fakePainter{}
	app := NewApp(s, p.paint, newClock().now)
	app.FailOn(failed)
	inner, cancel := context.WithCancel(context.Background())
	ctx := &doneCounter{Context: inner}
	done, exited := make(chan error, 1), make(chan struct{})
	go func() {
		defer close(exited)
		done <- app.Run(ctx)
	}()
	t.Cleanup(func() { cancel(); <-exited })
	return p, ctx, done
}

func TestAFailureIsWhatRunReturns(t *testing.T) {
	failed := make(chan error, 1)
	p, _, done := runs(t, failed)
	eventually(t, "frames", func() bool { return len(p.snapshot()) >= 2 })
	failed <- errPlain
	select {
	case err := <-done:
		if !errors.Is(err, errPlain) || err.Error() != errPlain.Error() {
			t.Errorf("Run = %v", err)
		}
	case <-time.After(patience):
		t.Fatal("Run goes on")
	}
	if len(failed) != 0 {
		t.Error("it is there still")
	}
}

// One that came before it ran is no different.
func TestAFailureBeforeRunIsWhatRunReturns(t *testing.T) {
	failed := make(chan error, 1)
	failed <- errPlain
	_, _, done := runs(t, failed)
	select {
	case err := <-done:
		if !errors.Is(err, errPlain) {
			t.Errorf("Run = %v", err)
		}
	case <-time.After(patience):
		t.Fatal("Run goes on")
	}
}

// Neither a channel that closes, nor one that is none, nor no error is a failure, and none of
// them has the loop turn for nothing.
func TestWhatIsNoFailureEndsNothing(t *testing.T) {
	closed, empty := make(chan error), make(chan error, 1)
	close(closed)
	empty <- nil
	for name, failed := range map[string]<-chan error{"a closed channel": closed, "none": nil, "no error": empty} {
		p, ctx, done := runs(t, failed)
		eventually(t, "a frame", func() bool { return len(p.snapshot()) >= 1 })
		before, frames := ctx.asked.Load(), len(p.snapshot())
		eventually(t, "more frames", func() bool { return len(p.snapshot()) >= frames+5 })
		if turns := ctx.asked.Load() - before; turns > 100 {
			t.Errorf("%s: %d turns", name, turns)
		}
		select {
		case err := <-done:
			t.Errorf("%s: Run = %v", name, err)
		default:
		}
	}
}
