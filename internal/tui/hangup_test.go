package tui

import (
	"context"
	"errors"
	"testing"
	"time"

	"tuios-agent-floor/internal/ending"

	"github.com/gdamore/tcell/v3"
)

// The input of a terminal that closes fails at about the time that the hangup comes, before it or
// after it.

var errRead = errors.New("read /dev/tty: input/output error")

// An input error that a hangup follows within the ending package's window is the terminal's closing:
// the run ends with nil, as by the hangup. One that another end follows, or nothing within the window,
// is the run's error, once the window is over.
func TestAnInputErrorThatAHangupFollowsIsAnEnding(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		// after is when the run's context ends, from the error: never where it is 0.
		after time.Duration
		cause error
		ends  bool
	}{
		"a hangup after it":        {100 * time.Millisecond, ending.ErrHangup, true},
		"a hangup past the window": {ending.AtOnce + 150*time.Millisecond, ending.ErrHangup, false},
		"another end after it":     {100 * time.Millisecond, nil, false},
		"nothing after it":         {0, nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := startApp(t, 20, 10, nil)
			eventually(t, "first paint", func() bool { return len(h.paint.snapshot()) > 0 })
			began := time.Now()
			h.s.EventQ() <- tcell.NewEventError(errRead)
			if c.after > 0 {
				time.AfterFunc(c.after, func() { h.end(c.cause) })
			}
			var err error
			select {
			case err = <-h.done:
			case <-time.After(5 * time.Second):
				t.Fatal("Run did not return")
			}
			took := time.Since(began)
			switch {
			case c.ends && (err != nil || took >= ending.AtOnce):
				t.Errorf("Run = %v after %v, want nil at the hangup", err, took)
			case !c.ends && (!errors.Is(err, errRead) || took < min(c.after, ending.AtOnce)):
				t.Errorf("Run = %v after %v, want the error", err, took)
			}
		})
	}
}

// One that comes after the hangup is no error either, however long after: the run is ending.
func TestAnInputErrorAfterAHangupIsAnEnding(t *testing.T) {
	t.Parallel()
	ctx, end := context.WithCancelCause(context.Background())
	end(ending.ErrHangup)
	began := time.Now()
	if !hungUp(ctx) || time.Since(began) > ending.AtOnce/2 {
		t.Errorf("a hangup before it: not at once")
	}
	ctx, end = context.WithCancelCause(context.Background())
	end(nil)
	if hungUp(ctx) {
		t.Errorf("another end before it is a hangup")
	}
}
