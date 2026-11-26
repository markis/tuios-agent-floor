package pix

// Buffer is a grid of RGB pixels with a nestable write clip.
type Buffer struct {
	g *Grid[RGB]
	// clip is the writable rect; nil means the whole buffer.
	clip *rect
}

// rect is [x0,x1)×[y0,y1).
type rect struct{ x0, y0, x1, y1 int }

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

// Put writes c at (x, y), ignored outside the buffer or the current clip.
func (b *Buffer) Put(x, y int, c RGB) {
	w := b.writable()
	if x < w.x0 || x >= w.x1 || y < w.y0 || y >= w.y1 {
		return
	}
	b.g.Set(x, y, c)
}

// Clone returns an independent copy of the pixels, without any clip.
func (b *Buffer) Clone() *Buffer {
	g := NewGrid(b.W(), b.H(), RGB{})
	copy(g.Cells(), b.Pix())
	return &Buffer{g: g}
}

// WithClip runs f with writes kept to [x0,x1)×[y0,y1) intersected with any clip
// already set, and restores the previous clip afterwards.
func (b *Buffer) WithClip(x0, y0, x1, y1 int, f func()) {
	o := b.writable()
	was := b.clip
	b.clip = &rect{max(x0, o.x0), max(y0, o.y0), min(x1, o.x1), min(y1, o.y1)}
	defer func() { b.clip = was }()
	f()
}

// writable is the rect Put may write: the clip within the buffer.
func (b *Buffer) writable() rect {
	if b.clip == nil {
		return rect{0, 0, b.W(), b.H()}
	}
	return *b.clip
}
