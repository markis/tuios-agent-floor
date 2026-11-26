package layout

import "testing"

// newOpen is a fully-open w×h builder whose coarse grid tiles all of it.
func newOpen(w, h int) *MaskBuilder {
	return NewMaskBuilder(w, h, Bounds{0, 0, w, h})
}

// markWalkable reopens a rect, clipped to the canvas.
func (b *MaskBuilder) markWalkable(x, y, w, h int) {
	b.fill(x, min(x+w, b.open.W()), y, min(y+h, b.open.H()), true)
}

func TestOpenMaskIsWalkableIffInBounds(t *testing.T) {
	for _, w := range []int{1, 2, 3, 4, 7, 64, 200, 256} {
		for _, h := range []int{1, 5, 8, 64, 255, 256} {
			m := newOpen(w, h).Freeze()
			for x := 0; x < 512; x += 7 {
				for y := 0; y < 512; y += 11 {
					if got, want := m.Walkable(x, y), x < w && y < h; got != want {
						t.Fatalf("%dx%d (%d,%d): got %v", w, h, x, y, got)
					}
				}
			}
			if m.Walkable(-1, 0) || m.Walkable(0, -1) {
				t.Fatalf("%dx%d: negative coordinates are not walkable", w, h)
			}
		}
	}
}

func TestMarkBlockedBlocksExactlyItsClippedPaddedRect(t *testing.T) {
	seed := uint64(1)
	next := func(n int) int {
		seed = seed*6364136223846793005 + 1442695040888963407
		return int(seed>>33) % n
	}
	for i := range 400 {
		w, h := 1+next(48), 1+next(48)
		x, y, rw, rh, pad := next(160), next(160), next(160), next(160), next(24)
		b := newOpen(w, h)
		b.MarkBlocked(x, y, rw, rh, pad)
		m := b.Freeze()
		minX, maxX := max(x-pad, 0), min(x+rw+pad, w)
		minY, maxY := max(y-pad, 0), min(y+rh+pad, h)
		for yy := range h {
			for xx := range w {
				blocked := xx >= minX && xx < maxX && yy >= minY && yy < maxY
				if m.Walkable(xx, yy) == blocked {
					t.Fatalf("case %d cell (%d, %d): walkable %v, blocked %v", i, xx, yy, m.Walkable(xx, yy), blocked)
				}
			}
		}
	}
}
