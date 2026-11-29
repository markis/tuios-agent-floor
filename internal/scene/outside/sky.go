package outside

import (
	"math"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/skyline"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// The most bands and halo tones a frame's sky holds: the most a theme's view
// and light may set (world.Sky.SkyBands, world.Falloff.FalloffTones), so
// a frame's sky resolves without an allocation.
const (
	maxSkyBands  = 16
	maxHaloTones = 16
)

// skyTones is the sky one frame shows, its tones resolved once so a cell only
// picks among them (celestial.rs SkyView).
type skyTones struct {
	// view is the theme's view through the windows: its stars and its blaze;
	// clear is the glass rows its city leaves clear, which the stars shine in.
	view  *world.View
	clear int
	// falloff is the theme's light, whose dither the bands step by.
	falloff *world.Light
	// n is the flat bands the sky steps through, the view's SkyBands
	// (celestial.rs:246); bands are their tones, zenith first.
	n     int
	bands [maxSkyBands]pix.RGB
	// stars is whether the night shows stars; star is their tone per band.
	stars bool
	star  [maxSkyBands]pix.RGB
	// disc is the sun or the moon, if one shows; lit, dark and halo are its tones
	// per band, the halo by the light's falloff tones, haloN of them.
	disc      disc
	hasDisc   bool
	lit, dark [maxSkyBands]pix.RGB
	halo      [maxSkyBands][maxHaloTones]pix.RGB
	haloN     int
	beat      clock.Beat
	// blaze is the share of the golden hour's cast over open sky; 0 for none.
	blaze float32
}

// skyOf resolves the sky of m on w under th and the theme's view, stepped in
// its light lit (celestial.rs:306).
func skyOf(m *sky.Moment, th *theme.Theme, view *world.View, lit *world.Light, w Wall) skyTones {
	v := view.TheSky()
	t := &m.Tones
	n, tones := min(v.SkyBands, maxSkyBands), min(lit.Falloff.FalloffTones, maxHaloTones)
	s := skyTones{view: view, falloff: lit, n: n, haloN: tones, beat: m.Timing.Beat, stars: t.StarStrength > 0}
	s.clear = clearRows(view, w.GlassH())
	for k := range n {
		s.bands[k] = t.GlassZenith.Mix(t.GlassHorizon, float32(k)/float32(n-1))
	}
	s.disc, s.hasDisc = discOf(&m.Sky, v, w)
	core := th.Lighting.SunCore
	var vis, peak float32
	if s.hasDisc {
		if s.disc.body == sky.Moon {
			core = th.Lighting.MoonCore
		}
		vis, peak = s.disc.vis, s.disc.haloPeak()
	}
	for k, b := range s.bands[:n] {
		s.star[k] = pix.Blend(b, v.StarColor, t.StarStrength*v.StarAlphaMax)
		s.lit[k] = pix.Blend(b, core, vis)
		s.dark[k] = pix.Blend(b, v.MoonShadow, vis)
		for j := range tones {
			s.halo[k][j] = pix.Blend(b, core, peak*float32(j+1)/float32(tones))
		}
	}
	// Below the view's BlazeMin the golden hour is too faint to paint; a full one
	// pulls open sky BlazeShare of the way to the blaze (celestial.rs:253-255).
	if t.GoldenHour > v.BlazeMin {
		s.blaze = t.GoldenHour * v.BlazeShare
	}
	return s
}

// band is the band of the cell (x, y), gy rows down a glass glassH tall, its
// edge dithered.
func (s *skyTones) band(x, y, gy, glassH int) int {
	skyBands := s.n
	share := sky.HorizonShare(s.view, float32(gy), uint16(glassH)) //nolint:gosec // a glass is a few dozen rows
	return light.Nearest(s.falloff, share*float32(skyBands-1), x, y)
}

// color is the sky's cell before the blaze (the reference's PaneSky, celestial.rs:429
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
			if k := int(math.Round(float64(f * float32(s.haloN)))); k > 0 {
				return s.halo[i][k-1]
			}
		case partNone:
		}
	}
	if s.stars && gy < s.clear && s.starAt(x, y) {
		return s.star[i]
	}
	return s.bands[i]
}

// starAt is whether a star shines at the absolute cell (x, y) on the frame's
// beat.
func (s *skyTones) starAt(x, y int) bool {
	v := s.view.TheSky()
	return starExists(v, x, y) && starTwinkle(v, x, y, s.beat)
}

// over is c under the blaze, if there is one: the view's blaze color, each
// channel leaning toward it by its own share (celestial.rs:258-263).
func (s *skyTones) over(c pix.RGB) pix.RGB {
	if s.blaze == 0 {
		return c
	}
	v := s.view.TheSky()
	return pix.RGB{
		R: pix.Blend(c, v.Blaze, s.blaze*v.BlazeLean[0]).R,
		G: pix.Blend(c, v.Blaze, s.blaze*v.BlazeLean[1]).G,
		B: pix.Blend(c, v.Blaze, s.blaze*v.BlazeLean[2]).B,
	}
}

// clearRows is the rows of a glass glassH tall that view's city leaves clear:
// all of them where it has none.
func clearRows(view *world.View, glassH int) int {
	if view.CitySky == nil {
		return glassH
	}
	return skyline.ClearRows(view, glassH)
}
