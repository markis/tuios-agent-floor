package outside

import (
	"slices"
	"testing"

	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/pix"
)

// celestial.rs:480 the_horizon_dithers_no_deeper_than_the_last_band.
func TestTheHorizonDithersNoDeeperThanTheLastBand(t *testing.T) {
	for x := range 4 {
		for y := range 4 {
			if i := light.Nearest(3, x, y); i >= skyBands {
				t.Errorf("Nearest(3, %d, %d) = %d", x, y, i)
			}
		}
	}
}

// celestial.rs:800 the_sky_is_flat_at_its_ends.
func TestTheSkyIsFlatAtItsEnds(t *testing.T) {
	th := normal()
	m := momentAt(th, atHour(12))
	s := skyOf(&m.Tones)
	const glassH = 30
	for x := range 4 {
		for y := range 4 {
			if got := s.band(x, y, 0, glassH); got != 0 {
				t.Errorf("(%d,%d) gy 0 is band %d, want 0", x, y, got)
			}
			if got := s.band(x, y, glassH-1, glassH); got != skyBands-1 {
				t.Errorf("(%d,%d) gy %d is band %d, want %d", x, y, glassH-1, got, skyBands-1)
			}
		}
	}
}

// celestial.rs:727 a_window_shows_its_pane_s_sky_under_the_blaze.
func TestAWindowShowsTheSkyUnderTheBlaze(t *testing.T) {
	th := normal()
	m := momentAt(th, atHour(19))
	if m.Tones.GoldenHour <= blazeMin {
		t.Fatalf("premise: golden hour %v at 19:00 is not above %v", m.Tones.GoldenHour, blazeMin)
	}
	s := skyOf(&m.Tones)
	wall := WallOf(sceneOf(t, 140, 84))
	views := Views(&Input{Moment: &m, Wall: wall, Theme: th})
	share := m.Tones.GoldenHour * blazeShare
	cells := 0
	for i := range views {
		views[i].Each(func(x, y, gy int, c pix.RGB) pix.RGB {
			cells++
			base := s.bands[s.band(x, y, gy, wall.GlassH())]
			want := pix.RGB{
				R: pix.Blend(base, blaze, share*blazeLean[0]).R,
				G: pix.Blend(base, blaze, share*blazeLean[1]).G,
				B: pix.Blend(base, blaze, share*blazeLean[2]).B,
			}
			if c != want {
				t.Fatalf("(%d,%d) gy %d shows %v, want %v", x, y, gy, c, want)
			}
			return c
		})
	}
	if cells == 0 {
		t.Error("no glass")
	}
}

// celestial.rs:755 the_window_sky_paints_only_its_resolved_tones, bands only
// until the disc and the stars are drawn.
func TestTheWindowSkyPaintsOnlyItsBands(t *testing.T) {
	th := normal()
	glassH := WallOf(sceneOf(t, 140, 84)).GlassH()
	for _, h := range []int{6, 12, 19, 22} {
		m := momentAt(th, atHour(h))
		s := skyOf(&m.Tones)
		for gy := range glassH {
			for x := range 8 {
				c := s.color(x, 3, gy, glassH)
				if !slices.Contains(s.bands[:], c) {
					t.Fatalf("%d h: (%d, gy %d) is %v, no band", h, x, gy, c)
				}
			}
		}
	}
}
