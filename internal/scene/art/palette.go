// Package art holds the sprite format: palettes, frames, `.sprite` decoding
// and blitting into a pix.Buffer.
package art

import (
	"maps"

	"tuios-agent-floor/internal/scene/pix"
)

// Pixel is one cell of a frame: a color, or transparent when not Opaque.
type Pixel struct {
	C      pix.RGB
	Opaque bool
}

// PaletteCapacity is the most keys a palette's frames can address: an index
// is 16 bits.
const PaletteCapacity = 1 << 16

type entry struct {
	key rune
	// ramp says the key has no color of its own: level steps along of's ramp.
	ramp  bool
	px    Pixel
	of    rune
	level int
}

// Palette maps single-character keys to colors, each key with an index: its
// own color, or a ramp step of another key's.
//
// A pack holds its frames as these indices, so replacing a key's color
// recolors exactly the pixels drawn with that key and every ramp of it, even
// where another key has the same color.
type Palette struct {
	entries []entry // in index order
	index   map[rune]int
}

// NewPalette returns a palette with no keys.
func NewPalette() *Palette { return &Palette{index: map[rune]int{}} }

// Clone returns an independent copy.
func (p *Palette) Clone() *Palette {
	c := &Palette{entries: append([]entry(nil), p.entries...), index: make(map[rune]int, len(p.index))}
	maps.Copy(c.index, p.index)
	return c
}

// Insert maps key to px; a key that was a ramp becomes this fixed color.
func (p *Palette) Insert(key rune, px Pixel) { p.set(entry{key: key, px: px}) }

// InsertRamp declares key as level steps along of's ramp. It has no color of
// its own, so replacing of's color moves it too.
//
// It resolves only while of has a color of its own: a ramp of an undefined key
// or of another ramp is undefined, so resolution never chains or cycles.
func (p *Palette) InsertRamp(key, of rune, level int) {
	p.set(entry{key: key, ramp: true, of: of, level: level})
}

// set replaces key's entry in place: frames hold its index, so a second slot
// for the key would leave them reading the old one.
func (p *Palette) set(e entry) {
	if i, ok := p.index[e.key]; ok {
		p.entries[i] = e
		return
	}
	p.index[e.key] = len(p.entries)
	p.entries = append(p.entries, e)
}

// IndexOf is key's index.
func (p *Palette) IndexOf(key rune) (int, bool) {
	i, ok := p.index[key]
	return i, ok
}

func (p *Palette) entry(key rune) (entry, bool) {
	i, ok := p.index[key]
	if !ok {
		return entry{}, false
	}
	return p.entries[i], true
}

// Get is key's pixel (which may be transparent); false if the key is
// undefined or a ramp that does not resolve.
func (p *Palette) Get(key rune) (Pixel, bool) {
	e, ok := p.entry(key)
	if !ok {
		return Pixel{}, false
	}
	return p.resolve(e)
}

func (p *Palette) resolve(e entry) (Pixel, bool) {
	if !e.ramp {
		return e.px, true
	}
	base, ok := p.entry(e.of)
	if !ok || base.ramp {
		return Pixel{}, false
	}
	if !base.px.Opaque {
		return Pixel{}, true
	}
	return Pixel{C: base.px.C.Ramp(e.level), Opaque: true}, true
}

// DrawableIndex is the index a frame stores for key, if the key resolves:
// decided from the entries alone, so parsing a pixel never derives a ramp's
// color.
func (p *Palette) DrawableIndex(key rune) (int, bool) {
	e, ok := p.entry(key)
	if !ok {
		return 0, false
	}
	if e.ramp {
		if base, ok := p.entry(e.of); !ok || base.ramp {
			return 0, false
		}
	}
	return p.index[key], true
}

// Resolved is every index's pixel: what a frame's indices resolve through. An
// index that does not resolve is transparent, though no parsed frame holds one.
func (p *Palette) Resolved() []Pixel {
	out := make([]Pixel, len(p.entries))
	for i, e := range p.entries {
		out[i], _ = p.resolve(e)
	}
	return out
}
