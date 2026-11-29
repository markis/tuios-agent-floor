package light

import (
	"math"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
)

// Ordered dither: how a gradient is drawn on a pixel grid, the one threshold
// matrix both painters step by, never a soft blend. A ramp of several tones is
// flat bands with a dithered seam (Step); a gradient between two is dithered
// across its span (TakesNext). The matrix, the seam and how many tones a falloff
// steps through are the theme's light's: an ordered (Bayer) matrix's evenly
// spread levels are why a dither reads as a smooth ramp rather than as noise or
// as banding.

const (
	// Period is the columns and rows after which an ordered dither repeats: the
	// side of the light's threshold matrix.
	Period = len(world.Falloff{}.Bayer)
	// bayerLevels is how many threshold levels the matrix spreads, one a cell.
	bayerLevels = Period * Period
)

// TakesNext is whether the pixel at (x, y) takes the next tone of an ordered
// dither by lit's matrix, covering coverage of its area.
func TakesNext(lit *world.Light, x, y int, coverage float32) bool {
	return lit.Falloff.Bayer[mod(y)][mod(x)] < level(coverage)
}

// level is coverage as one of the levels the matrix draws.
func level(coverage float32) uint8 {
	return uint8(min(max(coverage, 0), 1) * float32(bayerLevels))
}

func mod(v int) int { return ((v % Period) + Period) % Period }

// Step is the whole tone a ramp stops along paints at (x, y) in lit: solid
// through each band, dithered into the next only across the top of it that is
// lit's seam. A whole band of dither reads as grain.
func Step(lit *world.Light, stops float32, x, y int) int {
	seam := lit.Falloff.Seam
	whole := float32(math.Floor(float64(max(stops, 0))))
	intoSeam := (stops - whole - (1 - seam)) / seam
	n := int(whole)
	if intoSeam > 0 && TakesNext(lit, x, y, intoSeam) {
		n++
	}
	return n
}

// Nearest is Step, rounding to the nearer tone: the seam sits just below the
// midpoint between two, so a falloff keeps the reach its level gives it, where
// flooring would shave its faint outer ring off.
func Nearest(lit *world.Light, stops float32, x, y int) int { return Step(lit, stops+0.5, x, y) }

// Stepped is lvl drawn at (x, y) as one of the flat steps of peak that lit's
// falloff tones are, by Nearest.
func Stepped(lit *world.Light, lvl, peak float32, x, y int) float32 {
	if peak <= 0 || lvl <= 0 {
		return 0
	}
	tones := lit.Falloff.FalloffTones
	tone := peak / float32(tones)
	return float32(min(Nearest(lit, lvl/tone, x, y), tones)) * tone
}

// SteppedColours is colors already stepped by a ramp level: a shade crosses a
// handful of tones, and scanning them per pixel is cheaper than the ramp's
// hashed memo.
type SteppedColours struct {
	level int
	seen  []steppedColour
}

type steppedColour struct{ from, stepped pix.RGB }

// NewSteppedColours steps colors level stops.
func NewSteppedColours(level int) *SteppedColours { return &SteppedColours{level: level} }

// Of is c stepped.
func (s *SteppedColours) Of(c pix.RGB) pix.RGB {
	for _, e := range s.seen {
		if e.from == c {
			return e.stepped
		}
	}
	stepped := c.Ramp(s.level)
	s.seen = append(s.seen, steppedColour{c, stepped})
	return stepped
}
