package main

import (
	"errors"
	"fmt"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/panics"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
	"tuios-agent-floor/internal/tui"
)

// The office with a fake live of its own, on a screen of the test's (house_test.go): what it shows
// of the agents, the desks it tells the source of, and how it ends.

// towerCells are the cells of the ground floor's first desk's paper tower, on a screen of cols x
// rows, for a session of 300,000 tokens.
func towerCells(t *testing.T, cols, rows int) image.Rectangle {
	t.Helper()
	pack := worldtest.Office().Pack
	s, ok := blueprint.Scene(pack, "", layout.Full(cols, (rows-1)*2), 0, nil)
	if !ok || len(s.HomeDesks) == 0 {
		t.Fatalf("%dx%d seats nobody", cols, rows)
	}
	office := agent.UniformScene(len(s.HomeDesks))
	id := agent.FromParts("claude-code", "t")
	office.Agents[id] = &agent.Slot{ID: id, Source: "claude-code", State: agent.IdleActivity(), TokensUsed: 300_000, Desk: &agent.FloorDesk{}}
	w := worldtest.Office()
	desks := figure.Desks(&figure.Input{
		Scene: s, Pack: pack, Theme: worldtest.Variant("normal"), Figures: &w.Figures, Signals: &w.Signals, Agents: office, Motion: clock.Still,
	})
	if len(desks[0].Papers) == 0 {
		t.Fatal("no tower")
	}
	p := desks[0].Papers[0]
	f := pack.Piece(p.Piece).FrameAt(p.Frame)
	return image.Rect(p.At.X, p.At.Y/2, p.At.X+f.W(), (p.At.Y+f.H()+1)/2)
}

// An agent in the office is its figure, its badge, the counts of the board and the footer, and with
// its tokens, its tower. Its leaving takes all of them away: the desk is as it was before.
func TestAnAgentComesAndItsLeavingTakesItAway(t *testing.T) {
	h := newHouse(t)
	r := h.opens(168, 60)
	r.until("an empty office", func() bool { return strings.HasPrefix(r.footer(), " 0 ") && r.shows("office empty") })
	tower := towerCells(t, 168, 60)
	desk := tower.Inset(-3)
	r.settled()
	empty := r.cells(desk)
	r.live.arrive(1)
	r.until("its badge and its counts", func() bool {
		return r.shows("cc·app") && strings.HasPrefix(r.footer(), " 1 · ○1 I ") && r.shows("1 idle")
	})
	r.settled()
	idle := r.cells(tower)
	if slices.Equal(r.cells(desk), empty) {
		t.Error("nobody sits at the desk")
	}
	r.live.spend("00000000-0000-0000-0000-000000000000", 300_000)
	r.until("its tower", func() bool { return !slices.Equal(r.cells(tower), idle) })
	r.settled()
	towered := r.cells(tower)
	r.live.arrive(0)
	r.until("its leaving", func() bool {
		return !r.shows("cc·app") && strings.HasPrefix(r.footer(), " 0 ") && r.shows("office empty")
	})
	if slices.Equal(r.cells(tower), towered) {
		t.Error("its tower stays")
	}
	// An empty room is lit for a while, and then dims: the desk is as it was in the light the room
	// had then, which the painter's clock, at noon, keeps from changing meanwhile.
	r.until("the desk as it was", func() bool { return slices.Equal(r.cells(desk), empty) })
}

// The source's warning is the footer's, as it comes and as it goes.
func TestTheSourcesWarningReachesTheFooter(t *testing.T) {
	r := newHouse(t).opens(168, 60)
	r.live.warn("tuios went away — retrying")
	r.until("the warning", func() bool {
		return strings.HasPrefix(r.footer(), " ⚠ tuios went away — retrying ") && strings.HasSuffix(r.footer(), " [q]uit ")
	})
	r.live.warn("")
	r.until("the counts again", func() bool { return strings.HasPrefix(r.footer(), " 0 ") && !strings.Contains(r.footer(), "⚠") })
}

// seated reports whether everybody in s has a desk that caps has, and there are n of them.
func seated(s *agent.Scene, n int, caps *[agent.MaxFloors]int) bool {
	for _, sl := range s.Agents {
		if sl.Desk == nil || sl.Desk.Index >= caps[sl.Desk.Floor] {
			return false
		}
	}
	return len(s.Agents) == n
}

// packed reports whether no agent of s sits on a floor while a lower floor has a free desk: every
// floor with an agent above it holds as many agents as caps gives it.
func packed(s *agent.Scene, caps *[agent.MaxFloors]int) bool {
	var count [agent.MaxFloors]int
	top := -1
	for _, sl := range s.Agents {
		count[sl.Desk.Floor]++
		top = max(top, sl.Desk.Floor)
	}
	for f := range top {
		if count[f] != caps[f] {
			return false
		}
	}
	return true
}

// The source starts with the desks the screen has, at most --max-desks a floor. A resize tells it of
// the new ones once the office is drawn at that size, and a terminal too small for one tells none.
func TestTheSourceIsToldTheDesksAsTheScreenIs(t *testing.T) {
	r := newHouse(t).opens(226, 75, "--max-desks", "5")
	if want := tui.Capacities(worldtest.Office().Pack, 226, 75, 5, ""); r.cfg.Caps != want || r.cfg.Caps[0] != 5 {
		t.Errorf("it starts with %v, want %v", r.cfg.Caps, want)
	}
	r.types("q")
	if err := r.end(); err != nil {
		t.Fatal(err)
	}
	h := newHouse(t)
	r = h.opens(226, 75)
	if want := tui.Capacities(worldtest.Office().Pack, 226, 75, 0, ""); r.cfg.Caps != want || r.cfg.Caps[0] <= 5 {
		t.Errorf("it starts with %v, want %v", r.cfg.Caps, want)
	}
	if n := r.live.timesTold(); n != 0 {
		t.Errorf("it is told of the desks it started with, %d times", n)
	}
	r.live.arrive(30)
	big, small := tui.Capacities(worldtest.Office().Pack, 226, 75, 0, ""), tui.Capacities(worldtest.Office().Pack, 120, 40, 0, "")
	r.until("thirty agents", func() bool { return seated(r.live.Scene(), 30, &big) })
	r.resize(120, 40)
	r.until("the smaller office's desks", func() bool { s := r.live.Scene(); return s.Caps == small && seated(s, 30, &small) })
	r.resize(40, 15)
	r.until("the notice", func() bool { return r.shows("too small") })
	time.Sleep(10 * tui.FrameInterval)
	if caps := r.live.desks(); caps != small {
		t.Errorf("a terminal too small for an office tells %v", caps)
	}
	r.resize(226, 75)
	r.until("the larger office's desks", func() bool { return r.live.desks() == big })
}

// On a terminal too small for an office the source starts with the desks of the smallest one, which
// the notice names: the footer counts whoever comes, and they are at their desks as it grows.
func TestATooSmallTerminalCountsEverybody(t *testing.T) {
	need := tui.Need(worldtest.Office().Pack, "")
	r := newHouse(t).opens(40, 10)
	if want := tui.Capacities(worldtest.Office().Pack, need.X, need.Y, 0, ""); r.cfg.Caps != want || r.cfg.Caps[0] == 0 {
		t.Errorf("it starts with %v, want %v", r.cfg.Caps, want)
	}
	r.live.arrive(8)
	// The floor's count, then the building's.
	counted := regexp.MustCompile(`^ [1-8]/8 · `)
	r.until("eight counted", func() bool { return r.shows("too small") && counted.MatchString(r.footer()) })
	r.resize(120, 40)
	caps := tui.Capacities(worldtest.Office().Pack, 120, 40, 0, "")
	r.until("eight at the desks", func() bool { s := r.live.Scene(); return s.Caps == caps && seated(s, 8, &caps) && packed(s, &caps) })
}

// Sixty agents on several floors and a resize every frame for two seconds, to sizes that fit an
// office and to some that do not: no panic, the floors still reachable, and once it is quit,
// nothing of it left running.
func TestSixtyAgentsAndAResizeEveryFrame(t *testing.T) {
	// The signal package's goroutine runs for good once a signal is first asked for.
	ahead := make(chan os.Signal, 1)
	signal.Notify(ahead, syscall.SIGWINCH)
	signal.Stop(ahead)
	before := runtime.NumGoroutine()
	r := newHouse(t).opens(226, 75)
	r.live.arrive(60)
	r.until("sixty agents on floors", func() bool { return strings.Contains(r.footer(), "/60 ") && strings.Contains(r.footer(), " F1/") })
	need := tui.Need(worldtest.Office().Pack, "")
	sizes := []image.Point{{168, 60}, need, {need.X - 1, need.Y}, {need.X, need.Y - 1}, {120, 40}, {20, 8}, {1, 1}, {226, 75}}
	for i, began := 0, time.Now(); time.Since(began) < 2*time.Second; i++ {
		r.resize(sizes[i%len(sizes)].X, sizes[i%len(sizes)].Y)
		time.Sleep(tui.FrameInterval)
	}
	r.resize(226, 75)
	r.until("the office again", func() bool { return strings.Contains(r.footer(), " F1/") })
	r.types("k")
	r.until("the floor above", func() bool { return strings.Contains(r.footer(), " F2/") })
	r.types("q")
	if err := r.end(); err != nil {
		t.Fatalf("it ends with %v", err)
	}
	until(t, "the goroutines to end", func() bool { return runtime.NumGoroutine() <= before })
}

// undone is a live whose end never comes.
type undone struct{ *fakeLive }

func (undone) Done() <-chan struct{} { return nil }

// failsAsItEnds is a live that fails as it is ended, which the run is not told of until then: by
// the time it is done, as a source's failure is.
type failsAsItEnds struct {
	*fakeLive

	failed chan error
	done   chan struct{}
}

func (f failsAsItEnds) Failed() <-chan error { return f.failed }

func (f failsAsItEnds) Done() <-chan struct{} { return f.done }

// wantOrdered fails unless the terminal was restored, and then the source ended, before the run did.
// The cancel is noted once it is seen, which may be after the run's end: that the source ended by
// then is told by its own end.
func (r *running) wantOrdered(what string) {
	r.t.Helper()
	until(r.t, "the source's cancel", func() bool { return slices.Contains(r.notes.all(), "canceled") })
	if said := r.notes.all(); len(said) != 3 || said[0] != "restored" {
		r.t.Errorf("%s: %v", what, said)
	}
	select {
	case <-r.live.Done():
	default:
		r.t.Errorf("%s: it ends ahead of its source", what)
	}
}

// Each way that it is told to end restores the terminal, then ends the source, and waits for it, as
// long as a second: q, Ctrl+C and the four signals. A failed source ends it so too, a crash.
func TestEveryEndRestoresTheTerminalThenEndsTheSource(t *testing.T) {
	taken := make(chan os.Signal, 64) // whatever the run does not take does nothing
	signal.Notify(taken, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(taken)
	keys := func(k string) func(*running) { return func(r *running) { r.types(k) } }
	kill := func(sig syscall.Signal) func(*running) {
		return func(*running) {
			if err := syscall.Kill(syscall.Getpid(), sig); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, end := range []struct {
		name string
		does func(*running)
	}{
		{"q", keys("q")},
		{"Ctrl+C", keys("\x03")},
		{"SIGINT", kill(syscall.SIGINT)},
		{"SIGQUIT", kill(syscall.SIGQUIT)},
		{"SIGTERM", kill(syscall.SIGTERM)},
		{"SIGHUP", kill(syscall.SIGHUP)},
	} {
		r := newHouse(t).opens(120, 40)
		r.live.arrive(1)
		r.until("its agent", func() bool { return strings.HasPrefix(r.footer(), " 1 · ○1 I ") })
		end.does(r)
		if err := r.end(); err != nil {
			t.Errorf("%s: it ends with %v", end.name, err)
		}
		r.wantOrdered(end.name)
	}

	// A source that is held up is waited for, a second and no more.
	r := newHouse(t).opensSo(120, 40, &how{wrap: func(f *fakeLive) live { return undone{f} }})
	r.types("q")
	if err := r.end(); err != nil {
		t.Errorf("held up: it ends with %v", err)
	}
	if said := r.notes.all(); !slices.Equal(said, []string{"restored", "canceled", "ended"}) {
		t.Errorf("held up: %v", said)
	}
	if waited := r.notes.between("canceled", "ended"); waited < 900*time.Millisecond || waited > 2*time.Second {
		t.Errorf("held up, it waits %v for its source", waited)
	}

	// A source that fails is a crash, told of, the terminal restored first.
	h := newHouse(t)
	r = h.opens(120, 40)
	r.live.crash()
	if err := r.end(); !errors.Is(err, tui.ErrCrashed) {
		t.Errorf("failed: it ends with %v", err)
	}
	r.wantOrdered("failed")
	if text := fileText(t, filepath.Join(h.home, "state", "tuios-agent-floor", "crash.log")); strings.Count(text, "panic with a string") != 1 {
		t.Errorf("failed: the crash file reads %q", text)
	}

	// One that fails as it is ended is no less of a crash.
	h = newHouse(t)
	r = h.opensSo(120, 40, &how{wrap: func(f *fakeLive) live {
		late := failsAsItEnds{fakeLive: f, failed: make(chan error, 1), done: make(chan struct{})}
		go func() {
			<-f.Done()
			late.failed <- panics.Catch(func() error { throwText(marker); return nil })
			close(late.done)
		}()
		return late
	}})
	r.types("q")
	if err := r.end(); !errors.Is(err, tui.ErrCrashed) {
		t.Errorf("failed as it ends: it ends with %v", err)
	}
	if text := fileText(t, filepath.Join(h.home, "state", "tuios-agent-floor", "crash.log")); strings.Count(text, "panic with a string") != 1 {
		t.Errorf("failed as it ends: the crash file reads %q", text)
	}
}

// The source is started with the socket and the session that the environment names, and the desks
// the first frame will have.
func TestTheSourceGetsTheSessionAndSocket(t *testing.T) {
	r := newHouse(t).opensSo(168, 60, &how{env: []string{"TUIOS_SOCKET", "/s", "TUIOS_SESSION", "work"}})
	if r.cfg.Path != "/s" || r.cfg.Session != "work" {
		t.Errorf("started with path %q and session %q, want /s and work", r.cfg.Path, r.cfg.Session)
	}
	if want := tui.Capacities(worldtest.Office().Pack, 168, 60, 0, ""); r.cfg.Caps != want {
		t.Errorf("started with the desks %v, want %v", r.cfg.Caps, want)
	}
	if r.cfg.Now == nil {
		t.Error("started with no clock")
	}
}

// Without TUIOS_SOCKET the socket is where tuios puts it by default, and outside a pane there is
// no session.
func TestTheSocketDefaultsToTuiosOwn(t *testing.T) {
	h := newHouse(t)
	r := h.opens(168, 60)
	if want := filepath.Join(h.home, "tuios", "tuios.sock"); r.cfg.Path != want || r.cfg.Session != "" {
		t.Errorf("started with path %q and session %q, want %q and none", r.cfg.Path, r.cfg.Session, want)
	}
}

// Picking an agent goes to it, through the program's own wiring: Tab then Enter, and a click on
// its figure, each reach the source's Go with the agent's id.
func TestPickingAnAgentGoesToIt(t *testing.T) {
	id := agent.FromParts("claude-code", "00000000-0000-0000-0000-000000000000")
	arrived := func(t *testing.T) *running {
		t.Helper()
		r := newHouse(t).opens(168, 60)
		r.live.arrive(1)
		r.until("its badge", func() bool { return r.shows("cc·app") })
		r.settled()
		return r
	}
	t.Run("Tab and Enter", func(t *testing.T) {
		r := arrived(t)
		r.types("\t\r")
		r.until("the jump", func() bool { return len(r.live.goneTo()) > 0 })
		if got := r.live.goneTo(); !slices.Equal(got, []agent.ID{id}) {
			t.Errorf("went to %v, want %v", got, id)
		}
	})
	t.Run("a click on its figure", func(t *testing.T) {
		r := arrived(t)
		// The figure stands under its badge: press on the cells below it until one is over it.
		x0, y0 := -1, -1
		for y := range r.rows - 1 {
			if x := strings.Index(r.row(y), "cc·app"); x >= 0 {
				x0, y0 = len([]rune(r.row(y)[:x])), y
				break
			}
		}
		if y0 < 0 {
			t.Fatal("no badge on the screen")
		}
		for y := y0 + 1; y <= y0+10 && len(r.live.goneTo()) == 0; y++ {
			for x := max(x0-6, 0); x <= x0+14 && len(r.live.goneTo()) == 0; x++ {
				r.types(fmt.Sprintf("\x1b[<0;%d;%dM\x1b[<0;%d;%dm", x+1, y+1, x+1, y+1))
				time.Sleep(time.Millisecond)
			}
		}
		r.until("the jump", func() bool { return len(r.live.goneTo()) > 0 })
		if got := r.live.goneTo(); got[0] != id {
			t.Errorf("went to %v, want %v", got, id)
		}
	})
}
