package outside

import (
	"math"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/skyline"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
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
// picks among them (celestial.rs SkyView).
type skyTones struct {
	bands [skyBands]pix.RGB
	// stars is whether the night shows stars; star is their tone per band.
	stars bool
	star  [skyBands]pix.RGB
	// disc is the sun or the moon, if one shows; lit, dark and halo are its tones
	// per band, the halo by the light's falloff tones.
	disc      disc
	hasDisc   bool
	lit, dark [skyBands]pix.RGB
	halo      [skyBands][]pix.RGB
	// falloff is the theme's light, whose dither the bands step by.
	falloff *world.Light
	beat    clock.Beat
	// blaze is the share of the golden hour's cast over open sky; 0 for none.
	blaze float32
}

// skyOf resolves the sky of m on w under th, stepped in lit (celestial.rs:306).
func skyOf(m *sky.Moment, th *theme.Theme, lit *world.Light, w Wall) skyTones {
	t := &m.Tones
	s := skyTones{beat: m.Timing.Beat, stars: t.StarStrength > 0, falloff: lit}
	for k := range s.bands {
		s.bands[k] = t.GlassZenith.Mix(t.GlassHorizon, float32(k)/float32(skyBands-1))
	}
	s.disc, s.hasDisc = discOf(&m.Sky, w)
	core := th.Lighting.SunCore
	var vis, peak float32
	if s.hasDisc {
		if s.disc.body == sky.Moon {
			core = th.Lighting.MoonCore
		}
		vis, peak = s.disc.vis, s.disc.haloPeak()
	}
	for k, b := range s.bands {
		s.star[k] = pix.Blend(b, starColor, t.StarStrength*starAlphaMax)
		s.lit[k] = pix.Blend(b, core, vis)
		s.dark[k] = pix.Blend(b, moonShadow, vis)
		tones := lit.Falloff.FalloffTones
		s.halo[k] = make([]pix.RGB, tones)
		for j := range s.halo[k] {
			s.halo[k][j] = pix.Blend(b, core, peak*float32(j+1)/float32(tones))
		}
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
	return light.Nearest(s.falloff, share*float32(skyBands-1), x, y)
}

// color is the sky's cell before the blaze (pixtuoid's PaneSky, celestial.rs:429
// at 1x): the disc where bay hosts it, else a star above the clear rows, else
// the band.
func (s *skyTones) color(bay layout.WindowBay, x, y, gy, glassH int) pix.RGB {
	i := s.band(x, y, gy, glassH)
	if s.hasDisc && s.disc.hostedBy(bay) {
		part, f := s.disc.at(float32(x), float32(y))
		switch part {
		case partLit:
			return s.lit[i]
		case partDark:
			return s.dark[i]
		case partHalo:
			if k := int(math.Round(float64(f * float32(len(s.halo[i]))))); k > 0 {
				return s.halo[i][k-1]
			}
		case partNone:
		}
	}
	if s.stars && gy < skyline.ClearRows(glassH) && starExists(x, y) && starTwinkle(x, y, s.beat) {
		return s.star[i]
	}
	return s.bands[i]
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
