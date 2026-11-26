// Package panics says what a panic was, in words that quote nothing of what the program had in
// hand: the type of its value, its message where it is one of the runtime's own errors (they
// speak of indexes and types alone), and the frames it was in, without their arguments.
package panics

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// maxFrames is how many of a panic's frames its line tells.
	maxFrames = 4
	// maxCallers is how many are looked through for a panic's: the runtime's own come first.
	maxCallers = 64
)

// Error is a panic that was recovered, or a goroutine that ended by itself (runtime.Goexit),
// which is no panic, and no way for any of ours to end.
type Error struct {
	what   string
	frames []string
}

// Error says what it was, and where, in a line.
func (e *Error) Error() string {
	return e.what + " at " + strings.Join(e.frames[:min(len(e.frames), maxFrames)], ", ")
}

// Report is the same with each of its frames, in lines.
func (e *Error) Report() string {
	var b strings.Builder
	b.WriteString(e.what + "\n")
	for _, frame := range e.frames {
		b.WriteString("\t" + frame + "\n")
	}
	return b.String()
}

// Run runs do, and gives then what came of it, however it ended: its error, or an *Error. It is
// for the whole of a goroutine: of one that ends by itself, then is the last that runs.
func Run(do func() error, then func(err error)) {
	var err error
	returned := false
	// Once the recovery is over: a panic of then's, told by the runtime, tells nothing of the one
	// recovered, which it would while that was under way.
	defer func() { then(err) }()
	defer func() {
		switch v := recover(); {
		case v != nil:
			err = &Error{"panic with a " + what(v), frames()}
		case !returned:
			err = &Error{"ended by itself", frames()}
		}
	}()
	err = do()
	returned = true
}

// Catch runs do, and returns what came of it, however it ended: its error, or an *Error. It
// does so in a goroutine of its own, so that none ends that of its caller.
func Catch(do func() error) error {
	came := make(chan error, 1)
	go Run(do, func(err error) { came <- err })
	return <-came
}

// Is reports whether err is an *Error, or holds one.
func Is(err error) bool { return len(All(err)) > 0 }

// All is each *Error that err holds, in order.
func All(err error) []*Error {
	switch e := any(err).(type) {
	case *Error:
		return []*Error{e}
	case interface{ Unwrap() error }:
		return All(e.Unwrap())
	case interface{ Unwrap() []error }:
		var all []*Error
		for _, wrapped := range e.Unwrap() {
			all = append(all, All(wrapped)...)
		}
		return all
	}
	return nil
}

// what names a panic's value.
func what(v any) string {
	if err, ok := v.(runtime.Error); ok {
		return fmt.Sprintf("%T (%s)", v, err.Error())
	}
	return fmt.Sprintf("%T", v)
}

// frames is where what ends the goroutine was. It is called by the deferred function that is
// told of that.
func frames() []string {
	callers := make([]uintptr, maxCallers)
	rest := runtime.CallersFrames(callers[:runtime.Callers(0, callers)])
	var where []string
	for ending, more := false, true; more; {
		var frame runtime.Frame
		frame, more = rest.Next()
		switch {
		case frame.Function == "runtime.gopanic", frame.Function == "runtime.Goexit":
			ending = true
		case ending && !strings.HasPrefix(frame.Function, "runtime."):
			where = append(where, fmt.Sprintf("%s (%s:%d)", frame.Function, filepath.Base(frame.File), frame.Line))
		}
	}
	return where
}
