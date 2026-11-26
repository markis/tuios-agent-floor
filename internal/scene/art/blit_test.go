package art

import (
	"testing"

	"tuios-office/internal/scene/pix"
)

var bg = pix.RGB{R: 1, G: 2, B: 3}

func TestBlitWritesOpaquePixelsAndSkipsTransparent(t *testing.T) {
	px := func(r, g, b uint8) Pixel { return opaque(pix.RGB{R: r, G: g, B: b}) }
	f := NewFrame(2, 2, []Pixel{px(10, 0, 0), {}, {}, px(0, 0, 30)})
	buf := pix.NewBuffer(4, 4, bg)
	Blit(f, 1, 1, buf)

	for _, c := range []struct {
		x, y int
		want pix.RGB
	}{
		{1, 1, pix.RGB{R: 10}},
		{2, 1, bg},
		{1, 2, bg},
		{2, 2, pix.RGB{B: 30}},
		{0, 0, bg},
	} {
		if got := buf.At(c.x, c.y); got != c.want {
			t.Errorf("(%d,%d) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestBlitIgnoresOutOfBounds(t *testing.T) {
	one := opaque(pix.RGB{R: 1, G: 1, B: 1})
	f := NewFrame(3, 3, []Pixel{one, one, one, one, one, one, one, one, one})
	buf := pix.NewBuffer(2, 2, bg)
	Blit(f, 1, 1, buf)
	if got := buf.At(1, 1); got != (pix.RGB{R: 1, G: 1, B: 1}) {
		t.Errorf("(1,1) = %v", got)
	}
	if got := buf.At(0, 0); got != bg {
		t.Errorf("(0,0) = %v", got)
	}
	// Left of and above the buffer clips as well.
	Blit(f, -2, -2, buf)
	if got := buf.At(0, 0); got != (pix.RGB{R: 1, G: 1, B: 1}) {
		t.Errorf("(0,0) after a negative offset = %v", got)
	}
}

func TestBlitKeepsToTheBufferClip(t *testing.T) {
	f := NewFrame(2, 2, []Pixel{opaque(red), opaque(red), opaque(red), opaque(red)})
	buf := pix.NewBuffer(4, 4, bg)
	buf.WithClip(1, 1, 2, 3, func() { Blit(f, 0, 0, buf) })
	var painted [][2]int
	for y := range 4 {
		for x := range 4 {
			if buf.At(x, y) == red {
				painted = append(painted, [2]int{x, y})
			}
		}
	}
	if len(painted) != 1 || painted[0] != [2]int{1, 1} {
		t.Errorf("painted %v, want only (1,1)", painted)
	}
}
