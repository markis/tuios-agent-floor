package cpu

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pscpu "github.com/shirou/gopsutil/v4/cpu"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/panics"
)

var errBoom = errors.New("boom")

var t0 = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

// step is one read of a fake: what it returns, and the instant it is made at.
type step struct {
	rows []pscpu.TimesStat
	err  error
	at   time.Time
}

// script is a Sampler over fake reads, and what it logged.
type script struct {
	steps []step
	n     int
	logs  []error
	rec   busy.Recorder
	s     Sampler
}

func newScript(steps ...step) *script {
	sc := &script{steps: steps}
	sc.s = Sampler{
		Read: func(context.Context) ([]pscpu.TimesStat, error) { return sc.steps[sc.n].rows, sc.steps[sc.n].err },
		Now:  func() time.Time { return sc.steps[sc.n].at },
		Into: &sc.rec,
		Log:  func(err error) { sc.logs = append(sc.logs, err) },
	}
	return sc
}

func (sc *script) play() {
	for sc.n = range sc.steps {
		sc.s.Step(context.Background())
	}
}

func row(user, idle float64) []pscpu.TimesStat { return []pscpu.TimesStat{{User: user, Idle: idle}} }

func TestASamplerRecordsTheShareBetweenTwoReads(t *testing.T) {
	sc := newScript(
		step{rows: row(0, 100), at: t0},
		step{rows: row(50, 150), at: t0.Add(time.Second)},
		step{rows: row(50, 250), at: t0.Add(15 * time.Second)},
	)
	sc.play()
	want := []busy.Slice{{Start: t0, Busy: 0.5}}
	if got := sc.rec.Slices(); !slices.Equal(got, want) {
		t.Errorf("slices = %v, want %v", got, want)
	}
}

func TestAFailedReadIsLoggedOnceAndTheNextResumes(t *testing.T) {
	boom := errBoom
	sc := newScript(
		step{rows: row(0, 100), at: t0},
		step{err: boom, at: t0.Add(time.Second)},
		step{rows: []pscpu.TimesStat{}, at: t0.Add(2 * time.Second)},
		step{rows: row(30, 130), at: t0.Add(3 * time.Second)},
		step{rows: row(30, 230), at: t0.Add(15 * time.Second)},
	)
	sc.play()
	if len(sc.logs) != 1 || !errors.Is(sc.logs[0], boom) {
		t.Errorf("logged %v, want the first error once", sc.logs)
	}
	want := []busy.Slice{{Start: t0, Busy: 0.5}}
	if got := sc.rec.Slices(); !slices.Equal(got, want) {
		t.Errorf("slices = %v, want %v", got, want)
	}
}

func TestASamplerThatPanicsLogsAndEnds(t *testing.T) {
	var mu sync.Mutex
	var logged []error
	s := &Sampler{
		Read: func(context.Context) ([]pscpu.TimesStat, error) { panic("no CPU") },
		Now:  time.Now,
		Into: &busy.Recorder{},
		Log:  func(err error) { mu.Lock(); logged = append(logged, err); mu.Unlock() },
	}
	done := Start(context.Background(), s, time.Millisecond)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("the sampler does not end")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(logged) != 1 || !panics.Is(logged[0]) {
		t.Errorf("logged %v, want one *panics.Error", logged)
	}
}

func TestASamplerEndsWithItsContext(t *testing.T) {
	var reads atomic.Int64
	s := &Sampler{
		Read: func(context.Context) ([]pscpu.TimesStat, error) { reads.Add(1); return row(1, 1), nil },
		Now:  time.Now,
		Into: &busy.Recorder{},
		Log:  func(error) {},
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := Start(ctx, s, time.Millisecond)
	for deadline := time.Now().Add(time.Second); reads.Load() < 2; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("no reads")
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("the sampler does not end")
	}
	n := reads.Load()
	time.Sleep(20 * time.Millisecond)
	if reads.Load() != n {
		t.Error("a read follows the end")
	}
}
