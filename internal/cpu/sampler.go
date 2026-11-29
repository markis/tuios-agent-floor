package cpu

import (
	"context"
	"errors"
	"time"

	pscpu "github.com/shirou/gopsutil/v4/cpu"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/panics"
)

// Every is how often the CPU is read.
const Every = time.Second

// errNoTimes is a read that gave no row: Linux's answer when /proc/stat cannot be read.
var errNoTimes = errors.New("read no CPU times")

// Sampler reads the CPU and records its busy share.
type Sampler struct {
	// Read reads the counters.
	Read Reader
	// Now is the clock a sample is dated by.
	Now func() time.Time
	// Into is where the shares go.
	Into *busy.Recorder
	// Log is told of the first failure of a run, and of a panic; nil for neither.
	Log func(err error)

	baseline pscpu.TimesStat
	have     bool
	logged   bool
}

// Step reads once. A failed read (an error, or no row) is logged the first time of the run and
// no other, and keeps the baseline; a good one records its share since the baseline, if there is
// one, and becomes it.
func (s *Sampler) Step(ctx context.Context) {
	rows, err := s.Read(ctx)
	if err == nil && len(rows) == 0 {
		err = errNoTimes
	}
	if err != nil {
		if !s.logged && s.Log != nil {
			s.Log(err)
		}
		s.logged = true
		return
	}
	if s.have {
		if share, ok := Busy(s.baseline, rows[0]); ok {
			s.Into.Add(s.Now(), share)
		}
	}
	s.baseline, s.have = rows[0], true
}

// Run steps now, and each every, until ctx ends.
func (s *Sampler) Run(ctx context.Context, every time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		s.Step(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Start runs s in a goroutine of its own until ctx ends. A panic in it is told to s.Log and ends
// it. The channel closes once the goroutine has returned.
func Start(ctx context.Context, s *Sampler, every time.Duration) <-chan struct{} {
	done := make(chan struct{})
	go panics.Run(func() error { s.Run(ctx, every); return nil }, func(err error) {
		defer close(done)
		if err != nil && s.Log != nil {
			s.Log(err)
		}
	})
	return done
}
