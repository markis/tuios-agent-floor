// Package refimg loads pixtuoid's reference snapshots and compares painted
// buffers against them, and rebuilds the sample cast its snapshot tool seats in
// some of them.
package refimg

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // Load decodes PNGs
	"os"
	"path/filepath"
	"slices"
	"sort"

	"tuios-office/internal/scene/pix"
)

const (
	block      = 8  // snapshot pixels per scene pixel, horizontally and vertically
	footerRows = 16 // snapshot pixel rows of the footer line at the bottom
	maxWorst   = 20
)

var errTooSmall = errors.New("too small")

// Path is the file name under this package's testdata directory, found from the
// working directory, which go test sets to the package under test. The source
// path the binary records would do without one, but -trimpath cuts it.
func Path(name string) string {
	return filepath.Join(moduleRoot(), "internal", "refimg", "testdata", name)
}

// moduleRoot is the directory at or above the working one that holds go.mod, or
// "." when there is none.
func moduleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "."
		}
		dir = up
	}
}

// Load reads a snapshot PNG as one pixel per 8x8 block, sampled at the block
// center, without the footer rows at the bottom.
func Load(path string) (*pix.Buffer, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("loading a snapshot: %w", err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	w, h := b.Dx()/block, (b.Dy()-footerRows)/block
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("%s: image %dx%d %w", path, b.Dx(), b.Dy(), errTooSmall)
	}
	out := pix.NewBuffer(w, h, pix.RGB{})
	for y := range h {
		for x := range w {
			c := rgba.RGBAAt(x*block+block/2, y*block+block/2)
			out.Put(x, y, pix.RGB{R: c.R, G: c.G, B: c.B})
		}
	}
	return out, nil
}

// Report is the outcome of a Compare.
type Report struct {
	Compared, Within int
	// Worst lists up to 20 pixels beyond the tolerance, largest error first.
	Worst []image.Point
}

// Share is the fraction of compared pixels within tolerance; 0 when nothing
// was compared.
func (r Report) Share() float64 {
	if r.Compared == 0 {
		return 0
	}
	return float64(r.Within) / float64(r.Compared)
}

// Compare counts the pixels of got within tol of want in every channel,
// skipping those inside mask. Buffers of different sizes compare nothing.
func Compare(got, want *pix.Buffer, mask []image.Rectangle, tol uint8) Report {
	var r Report
	if got.W() != want.W() || got.H() != want.H() {
		return r
	}
	type miss struct {
		p   image.Point
		err uint8
	}
	var misses []miss
	for y := range want.H() {
		for x := range want.W() {
			p := image.Pt(x, y)
			if masked(mask, p) {
				continue
			}
			r.Compared++
			e := maxDiff(got.At(x, y), want.At(x, y))
			if e <= tol {
				r.Within++
			} else {
				misses = append(misses, miss{p, e})
			}
		}
	}
	// Scan order is already row then column, so a stable sort keeps ties in it.
	sort.SliceStable(misses, func(i, j int) bool { return misses[i].err > misses[j].err })
	for _, m := range misses[:min(len(misses), maxWorst)] {
		r.Worst = append(r.Worst, m.p)
	}
	return r
}

func masked(mask []image.Rectangle, p image.Point) bool {
	return slices.ContainsFunc(mask, p.In)
}

func maxDiff(a, b pix.RGB) uint8 {
	return max(absDiff(a.R, b.R), absDiff(a.G, b.G), absDiff(a.B, b.B))
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}
