package pix

import "testing"

func TestFilledThenGetSetRoundTrips(t *testing.T) {
	g := NewGrid(4, 3, uint8(0))
	if g.W() != 4 || g.H() != 3 {
		t.Fatalf("dims %dx%d", g.W(), g.H())
	}
	if v, ok := g.Get(0, 0); !ok || v != 0 {
		t.Fatalf("Get(0,0) = %v, %v", v, ok)
	}
	g.Set(2, 1, 7)
	if v, ok := g.Get(2, 1); !ok || v != 7 {
		t.Fatalf("Get(2,1) = %v, %v", v, ok)
	}
	if v, ok := g.Get(1, 2); !ok || v != 0 {
		t.Fatalf("Get(1,2) = %v, %v", v, ok)
	}
	if got := g.Cells()[1*4+2]; got != 7 {
		t.Fatalf("row-major cell = %v", got)
	}
}

func TestOutOfBoundsGetIsNoneAndSetIsANoop(t *testing.T) {
	g := NewGrid(2, 2, false)
	if _, ok := g.Get(2, 0); ok {
		t.Fatal("Get(2,0) in bounds")
	}
	if _, ok := g.Get(0, 2); ok {
		t.Fatal("Get(0,2) in bounds")
	}
	if _, ok := g.Get(-1, 0); ok {
		t.Fatal("Get(-1,0) in bounds")
	}
	g.Set(5, 5, true)
	g.Set(-1, 0, true)
	for _, c := range g.Cells() {
		if c {
			t.Fatal("out-of-bounds Set wrote a cell")
		}
	}
}
