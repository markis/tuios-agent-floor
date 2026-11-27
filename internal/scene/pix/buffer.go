package pix

// Buffer is a grid of RGB pixels.
type Buffer struct {
	g *Grid[RGB]
}

// NewBuffer returns a w×h buffer filled with fill.
func NewBuffer(w, h int, fill RGB) *Buffer {
	return &Buffer{g: NewGrid(w, h, fill)}
}

// W is the width in pixels.
func (b *Buffer) W() int { return b.g.W() }

// H is the height in pixels.
func (b *Buffer) H() int { return b.g.H() }

// Pix is the flat row-major pixel data, W*H long.
func (b *Buffer) Pix() []RGB { return b.g.Cells() }

// At returns the pixel at (x, y), or black outside the buffer.
func (b *Buffer) At(x, y int) RGB {
	c, _ := b.g.Get(x, y)
	return c
}

// Put writes c at (x, y), ignored outside the buffer.
func (b *Buffer) Put(x, y int, c RGB) {
	if x < 0 || x >= b.W() || y < 0 || y >= b.H() {
		return
	}
	b.g.Set(x, y, c)
}

// Clone returns an independent copy of the pixels.
func (b *Buffer) Clone() *Buffer {
	g := NewGrid(b.W(), b.H(), RGB{})
	copy(g.Cells(), b.Pix())
	return &Buffer{g: g}
}
