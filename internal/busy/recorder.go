package busy

import (
	"math"
	"slices"
	"sync"
	"time"
)

// Recorder keeps the history of the CPU's load: the closed slices, and the one that is open. Its
// zero value is ready. One goroutine adds samples, and any number read the slices.
type Recorder struct {
	mu     sync.Mutex
	closed []Slice
	// open is the slice samples go into; its start is zero until the first sample.
	open  time.Time
	sum   float64
	count int
}

// Add records share, the busy share of the CPU, 0..1 (held to it), as of at. A sample at or after
// the open slice's end closes it, at the average of its samples, and opens the slice that holds
// at, which starts at a multiple of SliceSpan; a gap leaves no slice between. A sample before the
// open slice's start is a clock that stepped back: the history is cleared and a slice is opened
// afresh, so that none is ever from the future. A NaN share is no sample: it is dropped, and
// opens, closes and clears nothing.
func (r *Recorder) Add(at time.Time, share float32) {
	if math.IsNaN(float64(share)) {
		return
	}
	share = min(max(share, 0), 1)
	r.mu.Lock()
	defer r.mu.Unlock()
	switch {
	case r.count == 0 && r.open.IsZero():
		r.begin(at)
	case at.Before(r.open):
		r.closed = nil
		r.begin(at)
	case !at.Before(r.open.Add(SliceSpan)):
		r.closed = append(r.closed, Slice{Start: r.open, Busy: float32(r.sum / float64(r.count))})
		if len(r.closed) > Kept {
			r.closed = slices.Delete(r.closed, 0, len(r.closed)-Kept)
		}
		r.begin(at)
	}
	r.sum += float64(share)
	r.count++
}

// begin opens the slice that holds at. The caller holds the lock.
func (r *Recorder) begin(at time.Time) {
	r.open, r.sum, r.count = at.Truncate(SliceSpan), 0, 0
}

// Slices is a copy of the closed slices, the oldest first; nil for none.
func (r *Recorder) Slices() []Slice {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.closed)
}
