package tui

import (
	"context"
	"os"
	"time"

	"tuios-agent-floor/internal/ending"
	"tuios-agent-floor/internal/panics"
)

// NotifyEnd returns a context that ends on the first of the signals that end a run: the
// terminal is restored and the process exits 0. Its cause is ending.ErrHangup where that is a
// hangup. A later one, if it is no hangup, says the run has not ended by itself: t is restored
// by hand and exit called with the signal's status, as a shell reports it. The function it
// returns ends the watch, and may be called again. Call it before t.Open, so that a signal
// during start-up is caught as well.
func (t *Terminal) NotifyEnd(exit func(code int)) (context.Context, context.CancelFunc) {
	t.mu.Lock()
	t.exit = exit
	t.mu.Unlock()
	sigs, stop := ending.Signals()
	ctx, cancel := context.WithCancelCause(context.Background())
	go t.endOn(sigs, time.Now, func(first os.Signal) { cancel(ending.CauseOf(first)) }, exit)
	return ctx, func() {
		stop()
		cancel(nil)
	}
}

// endOn calls end with the first signal from sigs, and on a later one, by now, restores t and
// calls exit. A closed sigs ends the watch. Nobody waits for it: a panic in it is the process's
// end.
func (t *Terminal) endOn(sigs <-chan os.Signal, now func() time.Time, end func(first os.Signal), exit func(code int)) {
	panics.Run(func() error {
		ending.Heed(sigs, now, end, func(code int) {
			t.tell(t.Restore())
			exit(code)
		})
		return nil
	}, func(err error) {
		if err != nil {
			t.lost(err)
		}
	})
}
