package tui

import (
	"context"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tuios-agent-floor/internal/panics"
	"tuios-agent-floor/internal/scene/pix"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
)

// What a run paints once its terminal was restored by hand: nothing. The process is about to end,
// and the shell has the terminal.

func TestNothingIsPaintedOnceTheTerminalWasRestoredByHand(t *testing.T) {
	inner := &scriptedScreen{}
	term, scr, _ := started(t, inner)
	scr.Show()
	scr.Sync()
	if err := scr.Suspend(); err != nil {
		t.Fatal(err)
	}
	if err := scr.Resume(); err != nil {
		t.Fatal(err)
	}
	scr.Show()
	if n := inner.frames.Load(); n != 3 {
		t.Fatalf("%d frames of 3 are painted", n)
	}
	if err := term.Restore(); err != nil {
		t.Fatal(err)
	}
	scr.Show()
	scr.Sync()
	if n := inner.frames.Load(); n != 3 {
		t.Errorf("%d frames are painted after it", n-3)
	}
}

// A frame that is being written as the terminal is restored is written by then: what it leaves,
// such as a hidden cursor, is undone with the rest.
func TestRestoreWaitsForAFrameUnderWay(t *testing.T) {
	for name, paint := range map[string]func(tcell.Screen){"a frame": tcell.Screen.Show, "a whole one": tcell.Screen.Sync} {
		var order restoreOrder
		began := make(chan struct{})
		inner := &scriptedScreen{show: func() { close(began); time.Sleep(50 * time.Millisecond); order.note("painted") }}
		var term Terminal
		scr, err := term.start(context.Background(), inner, func() error { order.note("undone"); return nil })
		if err != nil {
			t.Fatal(err)
		}
		go paint(scr)
		<-began
		if err := term.Restore(); err != nil {
			t.Error(err)
		}
		if got := order.all(); got != "painted, undone" {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// restoreOrder is what came of a terminal, in order.
type restoreOrder struct {
	mu   sync.Mutex
	what []string
}

func (o *restoreOrder) note(what string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.what = append(o.what, what)
}

func (o *restoreOrder) all() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return strings.Join(o.what, ", ")
}

// A frame that a stalled terminal does not take is not waited for past its bound, nor is one that
// panicked waited for at all.
func TestRestoreDoesNotWaitForAFrameForGood(t *testing.T) {
	began, release := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { close(release) })
	term, scr, log := started(t, &scriptedScreen{show: func() { close(began); <-release }})
	go scr.Show()
	<-began
	start := time.Now()
	if err := term.Restore(); err != nil {
		t.Error(err)
	}
	if took := time.Since(start); took > time.Second || log.count() != 1 {
		t.Errorf("undone %d times, after %v", log.count(), took)
	}

	term, scr, log = started(t, &scriptedScreen{show: func() { throwText(marker) }})
	path := crashFile(t)
	wantReported(t, term.Contain(Crash{File: path}, func() error {
		defer func() {
			select {
			case <-term.painting:
			default:
				t.Error("a frame that panicked is waited for")
			}
		}()
		scr.Show()
		return nil
	}))
	if n := log.count(); n != 1 {
		t.Errorf("undone %d times, want 1", n)
	}
	wantReport(t, path, "tui.(*scriptedScreen).Show")
}

// Whoever ends the process once it returns, or has the terminal then, returns no sooner than
// everything is undone.
func TestNobodyGoesOnAheadOfAnUndoUnderWay(t *testing.T) {
	for name, goesOn := range map[string]func(*Terminal, tcell.Screen){
		"another Restore": func(term *Terminal, _ tcell.Screen) { _ = term.Restore() },
		"Fini":            func(_ *Terminal, scr tcell.Screen) { scr.Fini() },
		"Suspend":         func(_ *Terminal, scr tcell.Screen) { _ = scr.Suspend() },
		"Resume":          func(_ *Terminal, scr tcell.Screen) { _ = scr.Resume() },
		"Guard":           func(_ *Terminal, scr tcell.Screen) { _ = Guard(scr, Crash{}, func() error { return nil }) },
		"Contain": func(term *Terminal, scr tcell.Screen) {
			_ = term.Contain(Crash{}, func() error { scr.Fini(); return nil })
		},
	} {
		began, release := make(chan struct{}), make(chan struct{})
		var order restoreOrder
		var term Terminal
		scr, err := term.start(context.Background(), &scriptedScreen{}, func() error {
			close(began)
			<-release
			order.note("undone")
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		go func() { _ = term.Restore() }()
		<-began
		over := make(chan struct{})
		go func() {
			defer close(over)
			goesOn(&term, scr)
			order.note("gone on")
		}()
		select {
		case <-over:
			t.Errorf("%s: it went on ahead of it", name)
		case <-time.After(100 * time.Millisecond):
		}
		close(release)
		select {
		case <-over:
		case <-time.After(patience):
			t.Fatalf("%s: it never goes on", name)
		}
		if got := order.all(); got != "undone, gone on" {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// Nor does one that began ahead of it, took longer than Restore leaves it, and ends during it.
func TestATurnThatEndsDuringAnUndoGoesOnAfterIt(t *testing.T) {
	for name, goesOn := range map[string]func(*Terminal, tcell.Screen){
		"Fini":    func(_ *Terminal, scr tcell.Screen) { scr.Fini() },
		"Suspend": func(_ *Terminal, scr tcell.Screen) { _ = scr.Suspend() },
		"Resume":  func(_ *Terminal, scr tcell.Screen) { _ = scr.Resume() },
		"Guard":   func(_ *Terminal, scr tcell.Screen) { _ = Guard(scr, Crash{}, func() error { return nil }) },
		"Contain": func(term *Terminal, scr tcell.Screen) {
			_ = term.Contain(Crash{}, func() error { scr.Fini(); return nil })
		},
		"a Fini that panics": func(_ *Terminal, scr tcell.Screen) {
			wantPanic(t, panics.Catch(func() error { scr.Fini(); return nil }))
		},
	} {
		began, held, undoing, release := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
		turn := func() {
			close(began)
			<-held
			if strings.Contains(name, "panics") {
				throwText(marker)
			}
		}
		var order restoreOrder
		var term Terminal
		scr, err := term.start(context.Background(), &scriptedScreen{fini: turn, suspend: turn, resume: turn}, func() error {
			close(undoing)
			<-release
			order.note("undone")
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		over := make(chan struct{})
		go func() {
			defer close(over)
			goesOn(&term, scr)
			order.note("gone on")
		}()
		<-began
		go func() { _ = term.Restore() }()
		<-undoing // which it does not wait for the turn to
		close(held)
		select {
		case <-over:
			t.Errorf("%s: it went on ahead of it", name)
		case <-time.After(100 * time.Millisecond):
		}
		close(release)
		select {
		case <-over:
		case <-time.After(patience):
			t.Fatalf("%s: it never goes on", name)
		}
		if got := order.all(); got != "undone, gone on" {
			t.Errorf("%s: %s", name, got)
		}
	}
}

// Nor do they wait for one that panicked.
func TestNobodyWaitsForAnUndoThatPanicked(t *testing.T) {
	term, scr, _ := started(t, &scriptedScreen{})
	term.undo = func() error { throwText(marker); return nil }
	wantPanic(t, panics.Catch(term.Restore))
	over := make(chan struct{})
	go func() {
		defer close(over)
		scr.Fini()
		_ = scr.Resume()
		_ = term.Restore()
	}()
	select {
	case <-over:
	case <-time.After(patience):
		t.Error("they wait for it")
	}
}

// With both at once the terminal is handed back by one of them, and whatever tcell is at with it is
// over by the time that it is undone: what it sets up or hands back is not undone meanwhile, nor is
// what is undone handed back.
func TestARestoreIsNotAtOnceWithATurn(t *testing.T) {
	for name, turns := range map[string]func(scr tcell.Screen){
		"Fini": func(scr tcell.Screen) { scr.Fini() },
		"Suspend, Resume and Fini": func(scr tcell.Screen) {
			_ = scr.Suspend()
			_ = scr.Resume()
			scr.Fini()
		},
	} {
		during, after := 0, 0
		for range 60_000 {
			var turning, undone atomic.Bool
			turn := func() {
				turning.Store(true)
				if undone.Load() {
					after++
				}
				runtime.Gosched()
				turning.Store(false)
			}
			inner := &scriptedScreen{fini: turn, resume: turn, suspend: turn}
			var term Terminal
			scr, err := term.start(context.Background(), inner, func() error {
				undone.Store(true)
				if turning.Load() {
					during++
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			var both sync.WaitGroup
			both.Go(func() { turns(scr) })
			both.Go(func() { _ = term.Restore() })
			both.Wait()
			if by := inner.finis.Load(); (by == 1) == undone.Load() {
				t.Fatalf("%s: finished %d times, undone %v", name, by, undone.Load())
			}
		}
		if during > 0 || after > 0 {
			t.Errorf("%s: undone during it %d times, and it came to an undone terminal %d times", name, during, after)
		}
	}
}

// tape is a mock terminal that keeps what is written to it.
type tape struct {
	vt.MockTerm

	mu  sync.Mutex
	all strings.Builder
}

func (w *tape) Write(b []byte) (int, error) {
	w.mu.Lock()
	w.all.Write(b)
	w.mu.Unlock()
	return w.MockTerm.Write(b)
}

func (w *tape) text() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.all.String()
}

// An app that goes on leaves the terminal as Restore has, whatever frame was under way.
func TestAnAppThatGoesOnPaintsNothingOnAShellsTerminal(t *testing.T) {
	for range 10 {
		const undone = "UNDONE"
		mt := &tape{MockTerm: vt.NewMockTerm(vt.MockOptSize{X: 80, Y: 24}, vt.MockOptColors(1<<24))}
		s, err := tcell.NewTerminfoScreenFromTty(mt, screenOptions()...)
		if err != nil {
			t.Fatal(err)
		}
		var term Terminal
		scr, err := term.start(context.Background(), s, func() error {
			_, werr := mt.Write([]byte(undone))
			return werr
		})
		if err != nil {
			t.Fatal(err)
		}
		stop, painted := make(chan struct{}), make(chan int, 1)
		go func() {
			frames := 0
			app := NewApp(scr, func(cols, rows int, _ time.Time) Frame {
				frames++
				return Frame{Pixels: pix.NewBuffer(cols, rows*2, pix.RGB{R: uint8(frames), G: uint8(frames >> 8)}), OK: true}
			}, time.Now)
			for {
				select {
				case <-stop:
					painted <- frames
					return
				default:
					app.paint()
				}
			}
		}()
		eventually(t, "frames", func() bool { return strings.Count(mt.text(), vt.PmSyncOutput.Disable()) > 5 })
		if err := term.Restore(); err != nil {
			t.Error(err)
		}
		before := len(mt.text())
		time.Sleep(20 * time.Millisecond)
		close(stop)
		frames := <-painted
		text := mt.text()
		if _, after, _ := strings.Cut(text, undone); after != "" {
			t.Fatalf("%d bytes are written after it, of %d frames: %.200q", len(after), frames, after)
		}
		if before != len(text) {
			t.Errorf("it returned ahead of what it undoes")
		}
		s.Fini()
	}
}
