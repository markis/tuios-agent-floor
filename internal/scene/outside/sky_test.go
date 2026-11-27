package outside

import (
	"maps"
	"slices"
	"testing"
	"time"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/skyline"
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
	s := skyOf(&m, th, Wall{Span: layout.Span{Start: 0, End: 96}, BandH: 40})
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
	wall := WallOf(sceneOf(t, 140, 84))
	s := skyOf(&m, th, wall)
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

// palette is every tone the sky resolved for a frame.
func (s *skyTones) palette() []pix.RGB {
	var p []pix.RGB
	p = append(p, s.bands[:]...)
	p = append(p, s.star[:]...)
	p = append(p, s.lit[:]...)
	p = append(p, s.dark[:]...)
	for _, h := range s.halo {
		p = append(p, h[:]...)
	}
	return p
}

// celestial.rs:755 the_window_sky_paints_only_its_resolved_tones.
func TestTheWindowSkyPaintsOnlyItsResolvedTones(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	glassH := wall.GlassH()
	for _, h := range []int{6, 12, 19, 22} {
		m := momentAt(th, atHour(h))
		s := skyOf(&m, th, wall)
		palette := s.palette()
		for _, bay := range wall.Bays {
			for gy := range glassH {
				for x := bay.X; x < bay.X+bay.W; x++ {
					c := s.color(bay, x, 3, gy, glassH)
					if !slices.Contains(palette, c) {
						t.Fatalf("%d h: (%d, gy %d) is %v, no resolved tone", h, x, gy, c)
					}
				}
			}
		}
	}
}

// celestial.rs:718 the_window_sky_lights_stars_only_when_the_night_is_clear.
func TestTheWindowSkyLightsStarsOnlyWhenTheNightIsClear(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	lights := func(h int, w sky.Weather) bool {
		m := momentIn(th, clock.Full.Timing(atHour(h)), w)
		return skyOf(&m, th, wall).stars
	}
	if !lights(2, sky.Clear) {
		t.Error("a clear night lights no stars")
	}
	if lights(2, sky.Overcast) {
		t.Error("an overcast night lights stars")
	}
	if lights(12, sky.Clear) {
		t.Error("a clear noon lights stars")
	}
}

// hasTone is whether any cell of v shows one of tones, after the blaze.
func hasTone(v *View, s *skyTones, tones []pix.RGB) bool {
	found := false
	v.Each(func(_, _, _ int, c pix.RGB) pix.RGB {
		for _, tone := range tones {
			if c == s.over(tone) {
				found = true
			}
		}
		return c
	})
	return found
}

func TestOnlyTheBayUnderTheDiscShowsIt(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	now := atHour(0)
	found := false
	for m := 0; m < 24*60 && !found; m += 10 {
		now = atHour(0).Add(time.Duration(m) * time.Minute)
		mom := momentAt(th, now)
		d, ok := discOf(&mom.Sky, wall)
		found = ok && d.hostedBy(wall.Bays[1])
	}
	if !found {
		t.Fatal("premise: no hour puts the disc over bay 1")
	}
	m := momentAt(th, now)
	s := skyOf(&m, th, wall)
	views := Views(&Input{Moment: &m, Wall: wall, Theme: th})
	for i := range views {
		got := hasTone(&views[i], &s, s.lit[:])
		if got != (i == 1) {
			t.Errorf("bay %d shows a lit tone: %v", i, got)
		}
	}
}

func TestStarsKeepToTheClearRows(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 226, 148))
	m := momentAt(th, atHour(2))
	s := skyOf(&m, th, wall)
	clearRows := skyline.ClearRows(wall.GlassH())
	above := 0
	views := Views(&Input{Moment: &m, Wall: wall, Theme: th})
	for i := range views {
		views[i].Each(func(_, _, gy int, c pix.RGB) pix.RGB {
			if !slices.Contains(s.star[:], c) {
				return c
			}
			if gy >= clearRows {
				t.Fatalf("a star at gy %d, at or past the clear rows %d", gy, clearRows)
			}
			above++
			return c
		})
	}
	if above == 0 {
		t.Error("no star above the clear rows")
	}
}

func TestTheStarsHoldUnderStill(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	cells := func(now time.Time) map[[2]int]bool {
		m := momentIn(th, clock.Still.Timing(now), sky.Clear)
		s := skyOf(&m, th, wall)
		out := map[[2]int]bool{}
		views := Views(&Input{Moment: &m, Wall: wall, Theme: th})
		for i := range views {
			views[i].Each(func(x, y, _ int, c pix.RGB) pix.RGB {
				if slices.Contains(s.star[:], c) {
					out[[2]int{x, y}] = true
				}
				return c
			})
		}
		return out
	}
	a, b := cells(atHour(2)), cells(atHour(2).Add(time.Minute))
	if len(a) == 0 {
		t.Fatal("no star under Still")
	}
	if !maps.Equal(a, b) {
		t.Errorf("the stars moved under Still: %d cells then %d", len(a), len(b))
	}
}
