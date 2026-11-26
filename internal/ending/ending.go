// Package ending is the rule by which signals end a program's run: the first ends it, with those
// that come at once with it, and a later one the process.
package ending

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// endSignals end a run, as a hangup does. A run that takes them ends by itself, with all that
// it has left to do done.
var endSignals = []os.Signal{syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM}

const (
	// signalRoom is how many signals wait for who heeds them, who is there at once: the two
	// that count, and the hangups between them.
	signalRoom = 8
	// AtOnce is how long after the first signal another is the same request, and how near a
	// hangup the input of the terminal that closed fails.
	AtOnce = 250 * time.Millisecond
)

// ErrHangup is the cause of a run's end by a hangup: its terminal closed, whose input fails at
// about the same time, before the hangup or after it.
var ErrHangup = errors.New("the terminal hung up")

// CauseOf is what a run's end by sig is caused by: ErrHangup for a hangup, and nil, no cause of
// its own, for the rest.
func CauseOf(sig os.Signal) error {
	if sig == syscall.SIGHUP {
		return ErrHangup
	}
	return nil
}

// Signals takes the signals that end a run, until the function that comes with them is called,
// which closes them, and may be called again. A hangup that is ignored already, as under
// nohup, stays so.
func Signals() (<-chan os.Signal, context.CancelFunc) {
	sigs := make(chan os.Signal, signalRoom)
	signal.Notify(sigs, endSignals...)
	if !signal.Ignored(syscall.SIGHUP) {
		signal.Notify(sigs, syscall.SIGHUP)
	}
	return sigs, sync.OnceFunc(func() {
		signal.Stop(sigs)
		close(sigs) // Stop has returned, so nothing sends any more
	})
}

// Heed calls end with the first of sigs. Whichever comes within AtOnce of it, by now, which must
// be monotonic, is the same request: who ends a service sends it a hangup with a termination,
// and they are delivered by their numbers. A later one says that the run has not ended by
// itself: exit is called with its status, as a shell reports it. A later hangup says nothing: a
// terminal that closes sends two, its shell's to each of its jobs and the kernel's as the shell
// ends, and what the run has left to do may be under way. It returns then, or once sigs are
// closed.
func Heed(sigs <-chan os.Signal, now func() time.Time, end func(first os.Signal), exit func(code int)) {
	sig, ok := <-sigs
	if !ok {
		return
	}
	first := now()
	end(sig)
	for sig := range sigs {
		if sig == syscall.SIGHUP || now().Sub(first) <= AtOnce {
			continue
		}
		code := 1
		if s, isSys := sig.(syscall.Signal); isSys {
			code = 128 + int(s)
		}
		exit(code)
		return
	}
}
