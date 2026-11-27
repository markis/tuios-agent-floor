package pix

import (
	"testing"
)

func TestPutOutsideIsIgnored(t *testing.T) {
	b := NewBuffer(2, 2, RGB{})
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {2, 0}, {0, 2}} {
		b.Put(p[0], p[1], RGB{1, 2, 3})
	}
	for _, c := range b.Pix() {
		if c != (RGB{}) {
			t.Fatalf("wrote outside: %v", c)
		}
	}
}

func TestAtOutsideIsBlackAndCloneIsIndependent(t *testing.T) {
	b := NewBuffer(2, 2, RGB{5, 5, 5})
	if got := b.At(-1, 0); got != (RGB{}) {
		t.Fatalf("At outside = %v", got)
	}
	if got := b.At(2, 1); got != (RGB{}) {
		t.Fatalf("At outside = %v", got)
	}
	c := b.Clone()
	c.Put(1, 1, RGB{1, 2, 3})
	if b.At(1, 1) != (RGB{5, 5, 5}) {
		t.Fatal("Clone shares storage")
	}
	if c.At(1, 1) != (RGB{1, 2, 3}) {
		t.Fatal("Clone Put lost")
	}
}
