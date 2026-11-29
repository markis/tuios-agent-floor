package tui

import (
	"testing"

	"tuios-agent-floor/internal/scene/pix"
)

func rgbOf(c interface{ RGBA() (r, g, b, a uint32) }) pix.RGB {
	r, g, b, _ := c.RGBA()
	return pix.RGB{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8)}
}

func gradient(w, h int) *pix.Buffer {
	buf := pix.NewBuffer(w, h, pix.RGB{})
	for y := range h {
		for x := range w {
			buf.Put(x, y, pix.RGB{R: uint8(x), G: uint8(y), B: 9})
		}
	}
	return buf
}

func TestFlushWritesHalfBlocks(t *testing.T) {
	s, _ := newTestScreen(t, 3, 3, screenOptions()...)
	Flush(s, gradient(3, 4), 2)

	for r := range 2 {
		for x := range 3 {
			str, st, _ := s.Get(x, r)
			if str != "▀" {
				t.Fatalf("cell (%d,%d) = %q, want half block", x, r, str)
			}
			if got, want := rgbOf(st.GetForeground()), (pix.RGB{R: uint8(x), G: uint8(2 * r), B: 9}); got != want {
				t.Errorf("cell (%d,%d) fg = %v, want %v", x, r, got, want)
			}
			if got, want := rgbOf(st.GetBackground()), (pix.RGB{R: uint8(x), G: uint8(2*r + 1), B: 9}); got != want {
				t.Errorf("cell (%d,%d) bg = %v, want %v", x, r, got, want)
			}
		}
	}
	for x := range 3 {
		if str, _, _ := s.Get(x, 2); str == "▀" {
			t.Errorf("row 2 cell %d was written", x)
		}
	}
}

func TestFlushClipsToScreen(t *testing.T) {
	s, _ := newTestScreen(t, 3, 2, screenOptions()...)
	Flush(s, gradient(10, 10), 5)
	if str, _, _ := s.Get(2, 1); str != "▀" {
		t.Errorf("last cell = %q, want half block", str)
	}
}

func TestFlushOddHeightFillsOneRow(t *testing.T) {
	s, _ := newTestScreen(t, 2, 3, screenOptions()...)
	Flush(s, gradient(2, 3), 3)
	if str, _, _ := s.Get(0, 0); str != "▀" {
		t.Errorf("row 0 = %q, want half block", str)
	}
	if str, _, _ := s.Get(0, 1); str == "▀" {
		t.Errorf("row 1 was written")
	}
}
