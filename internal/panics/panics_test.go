package panics

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
)

// marker is what a panic must not say.
const marker = "Qz7Said"

var (
	errSaid = errors.New(marker)
	errOwn  = errors.New("its own")
)

// payload stands for what a program has in hand.
type payload struct{ text string }

func (p payload) Error() string { return p.text }

//go:noinline
func throw(v any) { panic(v) }

//go:noinline
func throwText(text string) { panic(text) }

//go:noinline
func index(s []int, i int) int { return s[i] }

//go:noinline
func write(m map[string]int) { m[marker]++ }

//go:noinline
func deref(p *payload) { p.text = marker }

//go:noinline
func convert(v any) int { return v.(int) }

//go:noinline
func slice(s []int, i int) { clear(s[i:]) }

// caught is the panic that in does.
func caught(t *testing.T, in func()) *Error {
	t.Helper()
	err := Catch(func() error { in(); return nil })
	p, ok := errors.AsType[*Error](err)
	if !ok {
		t.Fatalf("%v is no panic", err)
	}
	return p
}

// Of any value but the runtime's errors its type is told, and no word of it, in the line and in
// the report alike. Both say where it was.
func TestAPanicIsNamedByItsTypeAndItsFrames(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		in   func()
		says []string
	}{
		"text":          {func() { throwText(marker) }, []string{"string", "panics.throwText"}},
		"an error":      {func() { throw(fmt.Errorf("wrapping %w", errSaid)) }, []string{"*fmt.wrapError", "panics.throw"}},
		"a value":       {func() { throw(payload{marker}) }, []string{"panics.payload", "panics.throw"}},
		"a pointer":     {func() { throw(&payload{marker}) }, []string{"*panics.payload", "panics.throw"}},
		"nothing":       {func() { throw(nil) }, []string{"*runtime.PanicNilError", "panic called with nil argument", "panics.throw"}},
		"an index":      {func() { index([]int{1}, 6) }, []string{"runtime.boundsError", "index out of range [6] with length 1", "panics.index"}},
		"a slice":       {func() { slice([]int{1}, 60) }, []string{"slice bounds out of range [60:1]", "panics.slice"}},
		"a nil map":     {func() { write(nil) }, []string{"assignment to entry in nil map", "panics.write"}},
		"a nil pointer": {func() { deref(nil) }, []string{"nil pointer dereference", "panics.deref"}},
		"a conversion":  {func() { convert(marker) }, []string{"interface {} is string, not int", "panics.convert"}},
	} {
		p := caught(t, c.in)
		for what, text := range map[string]string{"its line": p.Error(), "its report": p.Report()} {
			for _, says := range append(c.says, "panic with a ", "panics_test.go:") {
				if !strings.Contains(text, says) {
					t.Errorf("%s: %s does not say %q: %q", name, what, says, text)
				}
			}
			if strings.Contains(text, marker) {
				t.Errorf("%s: %s says what it was with: %q", name, what, text)
			}
			if strings.Contains(text, "runtime.gopanic") || strings.Contains(text, "runtime.goexit") || strings.Contains(text, "0x") {
				t.Errorf("%s: %s tells of the runtime's own frames, or of arguments: %q", name, what, text)
			}
		}
		if strings.ContainsAny(p.Error(), "\n\t") || len(p.Error()) > 1000 {
			t.Errorf("%s: no line: %q", name, p.Error())
		}
	}
}

//go:noinline
func nested(depth int, said string) {
	if depth == 0 {
		throw(said)
	}
	nested(depth-1, said)
}

// The line tells the frames nearest to the panic, and the report more of them, a line each.
func TestTheFramesStartWhereItWas(t *testing.T) {
	t.Parallel()
	p := caught(t, func() { nested(10, marker) })
	if first, _, _ := strings.Cut(p.Error(), "panics_test.go"); !strings.Contains(first, "panics.throw ") {
		t.Errorf("%q", p.Error())
	}
	if n := strings.Count(p.Error(), "panics.nested"); n != maxFrames-1 {
		t.Errorf("%d frames in %q", n, p.Error())
	}
	lines := strings.Split(p.Report(), "\n")
	if !strings.HasPrefix(lines[0], "panic with a string") || !strings.HasPrefix(lines[1], "\ttuios-agent-floor/internal/panics.throw (") ||
		strings.Count(p.Report(), "panics.nested") != 11 || !strings.Contains(p.Report(), "panics.Run") || lines[len(lines)-1] != "" {
		t.Errorf("%q", p.Report())
	}
	deep := caught(t, func() { nested(1000, marker) }).Report()
	if len(deep) > 100*maxCallers || !strings.Contains(deep, "panics.nested") {
		t.Errorf("a deep one's is %d bytes", len(deep))
	}
}

// A panic while another is under way is told as the last, which is what ends the goroutine.
func TestTheLastOfTwoPanicsIsTold(t *testing.T) {
	t.Parallel()
	p := caught(t, func() {
		defer func() { deref(nil) }()
		throw(marker)
	})
	first, _, _ := strings.Cut(p.Error(), "panics_test.go")
	if !strings.Contains(first, "panics.deref ") || !strings.Contains(first, "nil pointer") {
		t.Errorf("%q", p.Error())
	}
}

func TestAnErrorIsItself(t *testing.T) {
	t.Parallel()
	if err := Catch(func() error { return errOwn }); !errors.Is(err, errOwn) || err.Error() != errOwn.Error() {
		t.Errorf("%v", err)
	}
	if err := Catch(func() error { return nil }); err != nil {
		t.Errorf("%v", err)
	}
	if wrapped := fmt.Errorf("wrapped: %w", Catch(func() error { panic(marker) })); !Is(wrapped) || strings.Contains(wrapped.Error(), marker) {
		t.Errorf("%v", wrapped)
	}
	if Is(errOwn) || Is(nil) {
		t.Error("an error is a panic")
	}
}

//go:noinline
func leave() { runtime.Goexit() }

// What ends its goroutine is no panic, and ends no caller, nor hangs it: it ended by itself.
func TestAGoexitEndsNoCaller(t *testing.T) {
	t.Parallel()
	came := make(chan error, 1)
	go func() { came <- Catch(func() error { leave(); return nil }) }()
	select {
	case err := <-came:
		wantLeft(t, err)
	case <-time.After(30 * time.Second):
		t.Fatal("its caller is not told")
	}
}

// wantLeft fails unless err is that of who called leave.
func wantLeft(t *testing.T, err error) {
	t.Helper()
	p, ok := errors.AsType[*Error](err)
	if !ok {
		t.Fatalf("%v is none of these", err)
	}
	for _, text := range []string{p.Error(), p.Report()} {
		first, _, _ := strings.Cut(text, "panics_test.go")
		if !strings.HasPrefix(text, "ended by itself") || !strings.Contains(first, "panics.leave ") || strings.Contains(text, "runtime.") {
			t.Errorf("%q", text)
		}
	}
}

// Whatever ends it, who is to be told of it is, once, and in the goroutine itself: there is no
// other.
func TestRunTellsWhatCameOfIt(t *testing.T) {
	t.Parallel()
	for name, do := range map[string]func() error{
		"returns": func() error { return nil }, "fails": func() error { return errOwn },
		"panics": func() error { panic(marker) }, "leaves": func() error { leave(); return nil },
	} {
		told, ended := make(chan error, 2), make(chan struct{})
		went := make(chan bool, 1)
		go func() {
			defer close(ended)
			Run(do, func(err error) { told <- err })
			went <- true
		}()
		<-ended
		if len(told) != 1 {
			t.Fatalf("%s: told %d times", name, len(told))
		}
		switch err := <-told; name {
		case "returns":
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case "fails":
			if !errors.Is(err, errOwn) || Is(err) {
				t.Errorf("%s: %v", name, err)
			}
		case "panics":
			if !Is(err) || strings.Contains(err.Error(), marker) {
				t.Errorf("%s: %v", name, err)
			}
		case "leaves":
			wantLeft(t, err)
		}
		if goesOn := len(went) == 1; goesOn != (name != "leaves") {
			t.Errorf("%s: its caller goes on: %v", name, goesOn)
		}
	}
}

// asChild says that this process is a child of these tests whose then panics, and where its crash
// file is.
const asChild = "PANICS_TEST_CHILD"

// A then that panics ends the process by its own panic, which the runtime tells of. The panic that
// Run recovered is told nowhere: on stderr or in the crash file. Not parallel: a child that is being
// started holds the locks of other tests.
func TestAThenThatPanicsTellsNothingOfTheFirst(t *testing.T) {
	if path := os.Getenv(asChild); path != "" {
		thenPanics(path)
	}
	crash := filepath.Join(t.TempDir(), "crash.log")
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), asChild+"="+crash)
	shown, err := cmd.CombinedOutput()
	if code := cmd.ProcessState.ExitCode(); code != 2 {
		t.Fatalf("exits with %d: %v: %s", code, err, shown)
	}
	saved, err := os.ReadFile(crash)
	if err != nil {
		t.Fatal(err)
	}
	for what, text := range map[string]string{"stderr": string(shown), "the crash file": string(saved)} {
		if !strings.Contains(text, "panic: "+thenSaid) || strings.Contains(text, marker) {
			t.Errorf("%s: %q", what, text)
		}
	}
}

// thenSaid is what the then of thenPanics panics with.
const thenSaid = "its then panics"

// thenPanics is a child whose crashes go to the file at path, and whose then panics after a panic.
func thenPanics(path string) {
	out, err := os.Create(path)
	if err == nil {
		err = debug.SetCrashOutput(out, debug.CrashOptions{})
	}
	if err != nil {
		os.Exit(3)
	}
	go Run(func() error { throwText(marker); return nil }, func(error) { throwText(thenSaid) })
	select {}
}

// Each panic that an error holds, in order, however it holds them.
func TestAllIsEachPanicOfAnError(t *testing.T) {
	t.Parallel()
	one, two := caught(t, func() { throw(marker) }), caught(t, func() { deref(nil) })
	for name, c := range map[string]struct {
		err  error
		want []*Error
	}{
		"none":          {nil, nil},
		"another error": {errOwn, nil},
		"one":           {one, []*Error{one}},
		"wrapped":       {fmt.Errorf("wrapped: %w", one), []*Error{one}},
		"joined":        {errors.Join(errOwn, fmt.Errorf("wrapped: %w", one), two), []*Error{one, two}},
		"two wrapped":   {fmt.Errorf("%w, and %w", two, errors.Join(one)), []*Error{two, one}},
	} {
		if got := All(c.err); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v", name, got)
		}
		if Is(c.err) != (len(c.want) > 0) {
			t.Errorf("%s is a panic: %v", name, Is(c.err))
		}
	}
}
