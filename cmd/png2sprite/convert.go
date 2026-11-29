package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// RGB is a color of three bytes.
type RGB [3]uint8

// Hex is the color as "#rrggbb".
func (c RGB) Hex() string { return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]) }

// Cell is one pixel of a Grid: a color that counts only where Opaque.
type Cell struct {
	C      RGB
	Opaque bool
}

// Grid is a row-major picture of w by h cells.
type Grid struct {
	W, H int
	Px   []Cell
}

// NewGrid is a transparent w by h grid.
func NewGrid(w, h int) *Grid { return &Grid{W: w, H: h, Px: make([]Cell, w*h)} }

// At is the cell at x, y; outside the grid it is transparent.
func (g *Grid) At(x, y int) Cell {
	if x < 0 || y < 0 || x >= g.W || y >= g.H {
		return Cell{}
	}
	return g.Px[y*g.W+x]
}

func (g *Grid) set(x, y int, c Cell) { g.Px[y*g.W+x] = c }

// What a bad cell, key or size is, for errors.Is.
var (
	errCellNumber  = errors.New("columns and rows count from 1")
	errCellOutside = errors.New("lies outside the sheet")
	errKeyRange    = errors.New("is a key range that runs backwards")
	errCodePoint   = errors.New("is not a code point written U+XXXX")
)

// Cut is the cell at 1-based column col and row r of img, cells of cw by ch
// pixels. A pixel whose alpha is under half is transparent.
func Cut(img image.Image, cw, ch, col, r int) (*Grid, error) {
	if col < 1 || r < 1 {
		return nil, fmt.Errorf("cell %d,%d: %w", col, r, errCellNumber)
	}
	b := img.Bounds()
	x0, y0 := b.Min.X+(col-1)*cw, b.Min.Y+(r-1)*ch
	if x0+cw > b.Max.X || y0+ch > b.Max.Y {
		return nil, fmt.Errorf("cell %d,%d %w (%dx%d)", col, r, errCellOutside, b.Dx(), b.Dy())
	}
	g := NewGrid(cw, ch)
	for y := range ch {
		for x := range cw {
			if c, ok := opaqueRGB(img.At(x0+x, y0+y)); ok {
				g.set(x, y, Cell{C: c, Opaque: true})
			}
		}
	}
	return g, nil
}

// opaqueRGB is c's color, and whether its alpha is at least half.
func opaqueRGB(c color.Color) (RGB, bool) {
	r, g, b, a := c.RGBA() // premultiplied, 16 bits
	if a < 0x8000 {
		return RGB{}, false
	}
	un := func(v uint32) uint8 { return uint8((v * 0xffff / a) >> 8 & 0xff) }
	return RGB{un(r), un(g), un(b)}, true
}

// Merge replaces, in every grid, a color by the more frequent color that all
// its channels are within tol of. Colors are taken most frequent first, and a
// color joins the first earlier one it is near, so the result does not depend
// on the order of the grids.
func Merge(grids []*Grid, tol int) {
	count := map[RGB]int{}
	for _, g := range grids {
		for _, p := range g.Px {
			if p.Opaque {
				count[p.C]++
			}
		}
	}
	order := make([]RGB, 0, len(count))
	for c := range count {
		order = append(order, c)
	}
	slices.SortFunc(order, func(a, b RGB) int {
		if count[a] != count[b] {
			return count[b] - count[a]
		}
		return slices.Compare(a[:], b[:])
	})
	into := map[RGB]RGB{}
	var heads []RGB
	for _, c := range order {
		target := c
		for _, h := range heads {
			if near(c, h, tol) {
				target = h
				break
			}
		}
		if target == c {
			heads = append(heads, c)
		}
		into[c] = target
	}
	for _, g := range grids {
		for i, p := range g.Px {
			if p.Opaque {
				g.Px[i].C = into[p.C]
			}
		}
	}
}

func near(a, b RGB, tol int) bool {
	for i := range a {
		if d := int(a[i]) - int(b[i]); d > tol || -d > tol {
			return false
		}
	}
	return true
}

func darkness(c RGB) int { return int(c[0]) + int(c[1]) + int(c[2]) }

// darker is whether a is darker than b, equal darkness broken by comparing the
// channels, so a tie does not depend on map order.
func darker(a, b RGB) bool {
	if da, db := darkness(a), darkness(b); da != db {
		return da < db
	}
	return slices.Compare(a[:], b[:]) < 0
}

// Halve is g at half size: each 2 by 2 block is the block's most common opaque
// color, the darkest of those tied (so a one-pixel outline stays closed), and
// transparent where the block has no opaque pixel. An odd last row or column
// reads its missing pixels as transparent.
func Halve(g *Grid) *Grid {
	out := NewGrid((g.W+1)/2, (g.H+1)/2)
	for by := range out.H {
		for bx := range out.W {
			count := map[RGB]int{}
			for _, d := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				if p := g.At(bx*2+d[0], by*2+d[1]); p.Opaque {
					count[p.C]++
				}
			}
			best, n := RGB{}, 0
			for c, k := range count {
				if k > n || (k == n && darker(c, best)) {
					best, n = c, k
				}
			}
			if n > 0 {
				out.set(bx, by, Cell{C: best, Opaque: true})
			}
		}
	}
	return out
}

// Box is the smallest rectangle holding every opaque cell of g, with X1 and Y1
// inclusive; OK is false for a grid with none.
type Box struct {
	X0, Y0, X1, Y1 int
	OK             bool
}

// W is the box's width.
func (b Box) W() int { return b.X1 - b.X0 + 1 }

// H is the box's height.
func (b Box) H() int { return b.Y1 - b.Y0 + 1 }

func (b Box) with(x, y int) Box {
	if !b.OK {
		return Box{x, y, x, y, true}
	}
	b.X0, b.Y0, b.X1, b.Y1 = min(b.X0, x), min(b.Y0, y), max(b.X1, x), max(b.Y1, y)
	return b
}

// OpaqueBox is the box of g's opaque cells.
func OpaqueBox(g *Grid) Box { return UnionBox([]*Grid{g}) }

// UnionBox is the box of the opaque cells of every grid, on the same axes.
func UnionBox(grids []*Grid) Box {
	var b Box
	for _, g := range grids {
		for y := range g.H {
			for x := range g.W {
				if g.Px[y*g.W+x].Opaque {
					b = b.with(x, y)
				}
			}
		}
	}
	return b
}

// Crop gives every grid the same w by h box, w = 0 or h = 0 meaning the union
// box's size. It is centered across on the union box's middle and puts each
// grid's own lowest opaque row on the last row, so the feet stand on one line
// whatever the frame's height. What does not fit is cut off.
func Crop(grids []*Grid, w, h int) []*Grid {
	u := UnionBox(grids)
	if !u.OK {
		return nil
	}
	if w == 0 {
		w = u.W()
	}
	if h == 0 {
		h = u.H()
	}
	left := u.X0 + (u.W()-w)/2
	out := make([]*Grid, len(grids))
	for i, g := range grids {
		o := NewGrid(w, h)
		out[i] = o
		b := OpaqueBox(g)
		if !b.OK {
			continue
		}
		dy := h - 1 - b.Y1
		for y := b.Y0; y <= b.Y1; y++ {
			for x := range g.W {
				ox, oy := x-left, y+dy
				if ox < 0 || ox >= w || oy < 0 || oy >= h {
					continue
				}
				if p := g.Px[y*g.W+x]; p.Opaque {
					o.set(ox, oy, p)
				}
			}
		}
	}
	return out
}

// ParseKeys is a list of key ranges such as "U+1401-U+166C,U+1200-U+135A": each
// element a code point or a range of them, in order.
func ParseKeys(spec string) ([]rune, error) {
	var keys []rune
	for part := range strings.SplitSeq(spec, ",") {
		lo, hi, isRange := strings.Cut(strings.TrimSpace(part), "-")
		a, err := parseCodePoint(lo)
		if err != nil {
			return nil, err
		}
		b := a
		if isRange {
			if b, err = parseCodePoint(hi); err != nil {
				return nil, err
			}
		}
		if b < a {
			return nil, fmt.Errorf("%q %w", part, errKeyRange)
		}
		for r := a; r <= b; r++ {
			keys = append(keys, r)
		}
	}
	return keys, nil
}

func parseCodePoint(s string) (rune, error) {
	digits, ok := strings.CutPrefix(strings.ToUpper(strings.TrimSpace(s)), "U+")
	if !ok {
		return 0, fmt.Errorf("key %q %w", s, errCodePoint)
	}
	n, err := strconv.ParseInt(digits, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("key %q %w", s, errCodePoint)
	}
	return rune(n), nil
}

// Palette is what pack manifests say of their keys: the first key of each
// [palette] color, and every key that table or [ramps] defines.
type Palette struct {
	Keys map[RGB]rune
	Used map[rune]bool
}

// NewPalette is a palette of no keys.
func NewPalette() *Palette { return &Palette{Keys: map[RGB]rune{}, Used: map[rune]bool{}} }

var (
	tableLine = regexp.MustCompile(`^\s*\[([^\]]*)\]`)
	keyLine   = regexp.MustCompile(`^\s*"(.)"\s*=\s*(.*)$`)
	hexValue  = regexp.MustCompile(`^"#([0-9a-fA-F]{6})"`)
)

// Read adds the keys of the pack manifest text src.
func (p *Palette) Read(src string) {
	table := ""
	for line := range strings.SplitSeq(src, "\n") {
		if m := tableLine.FindStringSubmatch(line); m != nil {
			table = strings.TrimSpace(m[1])
			continue
		}
		if table != "palette" && table != "ramps" {
			continue
		}
		m := keyLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		key, _ := utf8.DecodeRuneInString(m[1])
		p.Used[key] = true
		h := hexValue.FindStringSubmatch(m[2])
		if table != "palette" || h == nil {
			continue
		}
		var c RGB
		if b, err := hex.DecodeString(h[1]); err == nil {
			copy(c[:], b)
			if _, seen := p.Keys[c]; !seen {
				p.Keys[c] = key
			}
		}
	}
}

// NewKey is a color the palettes lacked and the key it was given.
type NewKey struct {
	C   RGB
	Key rune
}

// Line is the palette line of the key: `"ᐁ" = "#f5dec2"`.
func (n NewKey) Line() string { return fmt.Sprintf("%q = %q", string(n.Key), n.C.Hex()) }

// ErrOutOfKeys is a sheet with more new colors than keys.
var ErrOutOfKeys = errors.New("out of keys")

// Assign gives each color of the grids a key, in the order the colors first
// appear: the key the palettes already give it, else the next of keys that no
// palette uses and no earlier color took. It returns the key of every color
// and the new ones.
func Assign(grids []*Grid, pal *Palette, keys []rune) (map[RGB]rune, []NewKey, error) {
	of := map[RGB]rune{}
	var added []NewKey
	next := 0
	for _, g := range grids {
		for _, p := range g.Px {
			if !p.Opaque {
				continue
			}
			if _, ok := of[p.C]; ok {
				continue
			}
			if k, ok := pal.Keys[p.C]; ok {
				of[p.C] = k
				continue
			}
			for next < len(keys) && pal.Used[keys[next]] {
				next++
			}
			if next == len(keys) {
				return nil, nil, fmt.Errorf("%w: %s is a new color and the key lists have no more (%d given)",
					ErrOutOfKeys, p.C.Hex(), len(added))
			}
			of[p.C] = keys[next]
			added = append(added, NewKey{p.C, keys[next]})
			next++
		}
	}
	return of, added, nil
}

// Sprite is the text of a `.sprite` file of the grids, all one size: a comment
// header, then one `@frame` each with a `head.<view>` mark on the middle of its
// topmost opaque row, two rows down.
func Sprite(grids []*Grid, of map[RGB]rune, view, comment string) string {
	var sb strings.Builder
	w, h := 0, 0
	if len(grids) > 0 {
		w, h = grids[0].W, grids[0].H
	}
	if comment != "" {
		for line := range strings.SplitSeq(comment, "\n") {
			sb.WriteString("# " + line + "\n")
		}
	}
	fmt.Fprintf(&sb, "# %dx%d, %d frames, cut from a sprite sheet by cmd/png2sprite.\n", w, h, len(grids))
	for i, g := range grids {
		fmt.Fprintf(&sb, "@frame %d\n", i)
		if b := OpaqueBox(g); b.OK {
			fmt.Fprintf(&sb, "@mark head.%s %d %d\n", view, (b.X0+b.X1)/2, min(b.Y0+2, g.H-1))
		}
		for y := range g.H {
			for x := range g.W {
				if x > 0 {
					sb.WriteByte(' ')
				}
				if p := g.Px[y*g.W+x]; p.Opaque {
					sb.WriteRune(of[p.C])
				} else {
					sb.WriteByte('.')
				}
			}
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}
