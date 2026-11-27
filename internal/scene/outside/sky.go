package outside

import (
	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
)

const (
	// skyBands is the flat bands the window sky steps through, zenith first
	// (celestial.rs:246).
	skyBands = 4
	// blazeMin is the golden hour below which the blaze is too faint to paint
	// (celestial.rs:253).
	blazeMin float32 = 0.05
	// blazeShare is how far a full golden hour pulls open sky toward blaze
	// (celestial.rs:255).
	blazeShare float32 = 0.35
)

// blaze is the golden hour's color, and blazeLean how far each channel leans
// toward it: red most, so the cast reads orange over any sky tone
// (celestial.rs:258-263).
var (
	blaze     = pix.RGB{R: 255, G: 160, B: 60}
	blazeLean = [3]float32{0.4, 0.25, 0.1}
)

// skyTones is the sky one frame shows, its tones resolved once so a cell only
// picks among them.
type skyTones struct {
	bands [skyBands]pix.RGB
	// blaze is the share of the golden hour's cast over open sky; 0 for none.
	blaze float32
}

func skyOf(t *sky.Tones) skyTones {
	var s skyTones
	for k := range s.bands {
		s.bands[k] = t.GlassZenith.Mix(t.GlassHorizon, float32(k)/float32(skyBands-1))
	}
	if t.GoldenHour > blazeMin {
		s.blaze = t.GoldenHour * blazeShare
	}
	return s
}

// band is the band of the cell (x, y), gy rows down a glass glassH tall, its
// edge dithered.
func (s *skyTones) band(x, y, gy, glassH int) int {
	share := sky.HorizonShare(float32(gy), uint16(glassH)) //nolint:gosec // a glass is a few dozen rows
	return light.Nearest(share*float32(skyBands-1), x, y)
}

// color is the sky's cell before the blaze (pixtuoid's PaneSky).
func (s *skyTones) color(x, y, gy, glassH int) pix.RGB {
	return s.bands[s.band(x, y, gy, glassH)]
}

// over is c under the blaze, if there is one.
func (s *skyTones) over(c pix.RGB) pix.RGB {
	if s.blaze == 0 {
		return c
	}
	return pix.RGB{
		R: pix.Blend(c, blaze, s.blaze*blazeLean[0]).R,
		G: pix.Blend(c, blaze, s.blaze*blazeLean[1]).G,
		B: pix.Blend(c, blaze, s.blaze*blazeLean[2]).B,
	}
}
