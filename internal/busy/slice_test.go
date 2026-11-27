package busy

import (
	"testing"
	"time"
)

func TestASliceIsFifteenSecondsAndItsMomentItsMiddle(t *testing.T) {
	if SliceSpan != 15*time.Second || Kept != 40 || Window != 10*time.Minute {
		t.Fatalf("span %v, kept %d, window %v", SliceSpan, Kept, Window)
	}
	start := time.Date(2026, 11, 27, 12, 0, 15, 0, time.UTC)
	s := Slice{Start: start, Busy: 0.5}
	if got, want := s.End(), start.Add(15*time.Second); !got.Equal(want) {
		t.Errorf("End = %v, want %v", got, want)
	}
	if got, want := s.Moment(), start.Add(7500*time.Millisecond); !got.Equal(want) {
		t.Errorf("Moment = %v, want %v", got, want)
	}
}
