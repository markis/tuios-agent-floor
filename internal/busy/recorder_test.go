package busy

import (
	"math"
	"slices"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

func TestSamplesAverageIntoFifteenSecondSlices(t *testing.T) {
	var r Recorder
	r.Add(t0, 0.2)
	r.Add(t0.Add(5*time.Second), 0.4)
	r.Add(t0.Add(14999*time.Millisecond), 0.6)
	if got := r.Slices(); got != nil {
		t.Fatalf("an open slice shows: %v", got)
	}
	r.Add(t0.Add(15*time.Second), 0)
	want := []Slice{{Start: t0, Busy: 0.4}}
	if got := r.Slices(); !slices.Equal(got, want) {
		t.Errorf("slices = %v, want %v", got, want)
	}
}

func TestAGapClosesTheOpenSliceAndLeavesNoneBetween(t *testing.T) {
	var r Recorder
	r.Add(t0, 0.2)
	r.Add(t0.Add(15*time.Second), 0.4)
	r.Add(t0.Add(60*time.Second), 0)
	want := []Slice{{Start: t0, Busy: 0.2}, {Start: t0.Add(15 * time.Second), Busy: 0.4}}
	if got := r.Slices(); !slices.Equal(got, want) {
		t.Errorf("slices = %v, want %v", got, want)
	}
}

func TestTheHistoryKeepsFortySlices(t *testing.T) {
	var r Recorder
	for i := range 51 { // 51 samples close 50 slices
		r.Add(t0.Add(time.Duration(i)*SliceSpan), 0.5)
	}
	got := r.Slices()
	if len(got) != Kept {
		t.Fatalf("%d slices, want %d", len(got), Kept)
	}
	if first, last := got[0].Start, got[Kept-1].Start; !first.Equal(t0.Add(150*time.Second)) || !last.Equal(t0.Add(735*time.Second)) {
		t.Errorf("slices run from %v to %v", first, last)
	}
}

func TestSlicesIsACopy(t *testing.T) {
	var r Recorder
	r.Add(t0, 0.5)
	r.Add(t0.Add(SliceSpan), 0.5)
	r.Slices()[0].Busy = 1
	if got := r.Slices()[0].Busy; got != 0.5 {
		t.Errorf("a changed result changed the history: %v", got)
	}
}

func TestAStepBackClearsTheHistory(t *testing.T) {
	var r Recorder
	for i := range 21 {
		r.Add(t0.Add(time.Duration(i)*SliceSpan), 0.5)
	}
	r.Add(t0.Add(5*time.Minute), 0.5)
	r.Add(t0, 0.3)
	if got := r.Slices(); got != nil {
		t.Fatalf("a step back left %v", got)
	}
	r.Add(t0.Add(SliceSpan), 0)
	want := []Slice{{Start: t0, Busy: 0.3}}
	if got := r.Slices(); !slices.Equal(got, want) {
		t.Errorf("slices = %v, want %v", got, want)
	}
}

func TestASharePastItsEndsIsClamped(t *testing.T) {
	var r Recorder
	r.Add(t0, 1.5)
	r.Add(t0.Add(time.Second), -0.5)
	r.Add(t0.Add(SliceSpan), 0)
	if got := r.Slices(); len(got) != 1 || got[0].Busy != 0.5 {
		t.Errorf("slices = %v, want one at 0.5 (1 and 0 averaged)", got)
	}
}

// A NaN share is no sample: it is dropped, so it neither opens, closes nor
// counts toward a slice, and the slice's average stays a number.
func TestANaNSampleIsDropped(t *testing.T) {
	nan := float32(math.NaN())
	var r Recorder
	r.Add(t0.Add(-time.Minute), nan)
	r.Add(t0, 0.25)
	r.Add(t0.Add(time.Second), nan)
	r.Add(t0.Add(2*time.Second), 0.75)
	r.Add(t0.Add(SliceSpan), nan)
	if got := r.Slices(); got != nil {
		t.Fatalf("a NaN closed a slice: %v", got)
	}
	r.Add(t0.Add(SliceSpan+time.Second), 0)
	want := []Slice{{Start: t0, Busy: 0.5}}
	if got := r.Slices(); !slices.Equal(got, want) {
		t.Errorf("slices = %v, want %v", got, want)
	}
}

func TestOneWriterAndReadersRace(_ *testing.T) {
	var r Recorder
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 1000 {
			r.Add(t0.Add(time.Duration(i)*time.Second), 0.5)
		}
	}()
	go func() {
		defer wg.Done()
		for range 1000 {
			_ = r.Slices()
		}
	}()
	wg.Wait()
}
