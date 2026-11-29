package art

import (
	"image"
	"strings"

	"tuios-agent-floor/internal/scene/pix"
)

// Frame is one sprite frame: a row-major grid of Pixels.
type Frame struct{ pix.Grid[Pixel] }

// NewFrame returns a w×h frame of the row-major pixels px (w*h long).
func NewFrame(w, h int, px []Pixel) *Frame {
	g := pix.NewGrid(w, h, Pixel{})
	copy(g.Cells(), px)
	return &Frame{*g}
}

// MirrorH reverses each row: a right-facing sprite becomes a left-facing one.
func (f *Frame) MirrorH() *Frame {
	w, h := f.W(), f.H()
	src := f.Cells()
	out := make([]Pixel, 0, len(src))
	for y := range h {
		for x := w - 1; x >= 0; x-- {
			out = append(out, src[y*w+x])
		}
	}
	return NewFrame(w, h, out)
}

// Mark is a named point on one frame, from its `@mark <name> <x> <y>`: where a
// painter lays something over the art, in the frame's own pixels.
type Mark struct {
	Name string
	X, Y int
}

// indexedFrame is a frame as palette indices, so a recolor resolves the same
// indices through a different palette.
type indexedFrame struct {
	w, h int
	idx  []uint16
}

func (f indexedFrame) resolve(px []Pixel) *Frame {
	out := make([]Pixel, len(f.idx))
	for i, k := range f.idx {
		if int(k) < len(px) {
			out[i] = px[k]
		}
	}
	return NewFrame(f.w, f.h, out)
}

// Sprite is an animation: at least one frame, the palette indices they were
// drawn with, each frame's marks, the per-frame hold time and a walk's stride.
type Sprite struct {
	frames  []*Frame
	indexed []indexedFrame
	marks   [][]Mark
	palette *Palette
	frameMS int
	stride  int
}

func newSprite(frames []indexedFrame, marks [][]Mark, p *Palette) *Sprite {
	px := p.Resolved()
	s := &Sprite{indexed: frames, marks: marks, palette: p}
	for _, f := range frames {
		s.frames = append(s.frames, f.resolve(px))
	}
	return s
}

// SetTiming sets how long each frame holds in milliseconds and a walk's stride,
// as the pack manifest declares them; zero means none.
func (s *Sprite) SetTiming(frameMS, stride int) { s.frameMS, s.stride = frameMS, stride }

// Frames are the frames, played in order.
func (s *Sprite) Frames() []*Frame { return s.frames }

// FrameAt is frame i, or the first once i runs past the last: an animation
// with fewer frames than a shared cycle's index shows its first rather than
// vanishing.
func (s *Sprite) FrameAt(i int) *Frame { return s.frames[s.Wrap(i)] }

// Wrap is the frame that index i shows, as FrameAt and Recolored take it.
func (s *Sprite) Wrap(i int) int {
	if i >= 0 && i < len(s.frames) {
		return i
	}
	return 0
}

// Marks are frame i's marks in the order the file names them; none for a frame
// the sprite lacks.
func (s *Sprite) Marks(i int) []Mark {
	if i < 0 || i >= len(s.marks) {
		return nil
	}
	return s.marks[i]
}

// Head is where the head is, in the pixels of the frame that index shows, and
// the way it faces; false for a frame that marks none.
func (s *Sprite) Head(frame int) (image.Point, HeadView, bool) {
	for _, m := range s.Marks(s.Wrap(frame)) {
		if view, ok := strings.CutPrefix(m.Name, headMark); ok {
			return image.Pt(m.X, m.Y), HeadView(view), true
		}
	}
	return image.Point{}, "", false
}

// FrameMS is how long each frame holds before advancing: a walk with a stride
// steps by distance instead.
func (s *Sprite) FrameMS() int { return s.frameMS }

// Stride is the pixels a walker covers in one full cycle of its frames, or 0
// where the pack declares none.
func (s *Sprite) Stride() int { return s.stride }

// Recolored is frame i (wrapped) with each key of over replacing that key's
// color, and so every ramp of it.
//
// An override replaces a color and never adds one: a key the palette lacks
// or holds transparent stays as it is, so a pack that leaves a part out (a
// character with no hair) keeps it out for every agent.
func (s *Sprite) Recolored(i int, over map[rune]Pixel) *Frame {
	p := s.palette.Clone()
	for key, px := range over {
		if cur, ok := p.Get(key); ok && cur.Opaque {
			p.Insert(key, px)
		}
	}
	return s.indexed[s.Wrap(i)].resolve(p.Resolved())
}
