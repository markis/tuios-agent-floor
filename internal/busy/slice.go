// Package busy is the CPU's recent load as the office draws it: closed slices of
// wall-clock time, each with the share of the machine that was busy. It holds no
// reader: whoever samples the CPU makes the slices.
package busy

import "time"

const (
	// SliceSpan is how long a slice is; one starts at a multiple of it.
	SliceSpan = 15 * time.Second
	// Kept is how many closed slices the history holds.
	Kept = 40
	// Window is the stretch of time the history covers.
	Window = Kept * SliceSpan
)

// Slice is the CPU's load over one SliceSpan.
type Slice struct {
	// Start is when the slice began, aligned on SliceSpan.
	Start time.Time
	// Busy is the average share of the CPU in use over the slice, 0..1.
	Busy float32
}

// End is when the slice closed.
func (s Slice) End() time.Time { return s.Start.Add(SliceSpan) }

// Moment is the instant the slice stands for: its middle.
func (s Slice) Moment() time.Time { return s.Start.Add(SliceSpan / 2) }
