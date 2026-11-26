package pix

import (
	"strings"
	"testing"
)

// drawn renders each row as one digit per pixel: 0 for bg, 1 for anything else.
func drawn(b *Buffer, bg RGB) []string {
	rows := make([]string, b.H())
	for y := range rows {
		var sb strings.Builder
		for x := range b.W() {
			if b.At(x, y) == bg {
				sb.WriteByte('0')
			} else {
				sb.WriteByte('1')
			}
		}
		rows[y] = sb.String()
	}
	return rows
}

func TestAClipNestsByIntersectionAndRestores(t *testing.T) {
	bg, ink := RGB{0, 0, 0}, RGB{9, 9, 9}
	b := NewBuffer(6, 4, bg)
	b.WithClip(1, 0, 5, 9, func() {
		if r := b.writable(); r != (rect{1, 0, 5, 4}) {
			t.Fatalf("the buffer bounds a wide clip: got %d", r)
		}
		b.WithClip(3, 1, 9, 3, func() {
			if r := b.writable(); r != (rect{3, 1, 5, 3}) {
				t.Fatalf("inner clip: got %d", r)
			}
			for y := range 4 {
				for x := range 6 {
					b.Put(x, y, ink)
				}
			}
		})
		if r := b.writable(); r != (rect{1, 0, 5, 4}) {
			t.Fatalf("the inner clip is lifted: got %d", r)
		}
	})
	if r := b.writable(); r != (rect{0, 0, 6, 4}) {
		t.Fatalf("and the outer one: got %d", r)
	}
	want := []string{"000000", "000110", "000110", "000000"}
	got := drawn(b, bg)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("drawn = %v, want %v", got, want)
		}
	}
}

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
