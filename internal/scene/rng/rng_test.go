package rng

import "testing"

func TestSplitMix64KnownValues(t *testing.T) {
	// The finalizer maps 0 to 0, and Draw counts from 1 to avoid that fixed point.
	if got := SplitMix64(0); got != 0 {
		t.Fatalf("SplitMix64(0) = %d", got)
	}
	// First output of splitmix64 seeded at 0 (Vigna's reference generator).
	if got, want := Draw(0, 1), uint64(0xe220a8397b1dcdaf); got != want {
		t.Fatalf("Draw(0, 1) = %#x, want %#x", got, want)
	}
	if got, want := Draw(0, 2), uint64(0x6e789e6aa1b965f4); got != want {
		t.Fatalf("Draw(0, 2) = %#x, want %#x", got, want)
	}
}

func TestStreamCountsFromOne(t *testing.T) {
	s := NewStream(7)
	for n := uint64(1); n <= 5; n++ {
		if got, want := s.Draw(), Draw(7, n); got != want {
			t.Fatalf("draw %d = %#x, want %#x", n, got, want)
		}
	}
}

func TestStreamUnitStaysBelowOne(t *testing.T) {
	s := NewStream(1)
	for range 10000 {
		if u := s.U(); u < 0 || u >= 1 {
			t.Fatalf("U = %v", u)
		}
	}
	if got := NewStream(3).Between(2, 4); got < 2 || got >= 4 {
		t.Fatalf("Between = %v", got)
	}
}

func TestSpreadKeepsTheHighBitsAndAnEmptyRangeIsZero(t *testing.T) {
	hash := uint64(1)<<40 | 5
	if got, want := Spread(hash, 7), int(hash%7); got != want {
		t.Fatalf("Spread = %d, want %d", got, want)
	}
	if Spread(hash, 7) == Spread(5, 7) {
		t.Fatal("the high bit changed nothing")
	}
	if Spread(hash, 0) != 0 {
		t.Fatal("an empty range is not 0")
	}
}
