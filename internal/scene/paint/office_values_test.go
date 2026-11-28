package paint_test

import (
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/paint"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
)

// The office theme's parts hold the painter's own values: the carpet's speckle,
// the wall's band, the neon's tube, the clock's dial, the room walls' glass and
// the code-drawn furniture's colors.
func TestTheOfficeThemeHoldsTodaysValues(t *testing.T) {
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	p := &w.Parts
	if p.Wall.Kind != "band" || p.Wall.Band == nil {
		t.Errorf("the wall is %q, want a band", p.Wall.Kind)
	}
	theCarpetIsTodays(t, p.Floor.Speckle)
	theDialIsTodays(t, p.Clock.Dial)

	n := p.Sign.Neon
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"neon tube_whiten", n.TubeWhiten, paint.NeonTubeWhiten},
		{"neon interior_tint", n.InteriorTint, paint.NeonInteriorTint},
		{"neon white", n.White, paint.White},
		{"neon black", n.Black, paint.Black},
	} {
		if c.got != c.want {
			t.Errorf("%s is %v, want %v", c.name, c.got, c.want)
		}
	}

	g := p.Glass.SeeThrough
	if g.MullionStride != paint.MullionStride || g.GlintAt != paint.GlintAt || g.GlintGap != paint.GlintGap ||
		g.PaneLift != paint.PaneLift || g.RimLift != paint.RimLift || g.PostLift != paint.PostLift {
		t.Errorf("the glass is %+v, want stride %d, glint %d and %d, pane %d, rim %v, post %v", *g,
			paint.MullionStride, paint.GlintAt, paint.GlintGap, paint.PaneLift, paint.RimLift, paint.PostLift)
	}

	f := p.Furniture.Recolour
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"bin_outer", f.BinOuter, paint.BinOuter},
		{"bin_rim", f.BinRim, paint.BinRim},
		{"bag_liner", f.BagLiner, paint.BagLiner},
		{"bag_fill", f.BagFill, paint.BagFill},
		{"meeting_fabric", f.MeetingFabric, paint.MeetingFabric},
		{"meeting_fabric_lit", f.MeetingFabricLit, paint.MeetingFabricLit},
		{"runner_lattice_stride", f.RunnerLatticeStride, paint.RunnerLatticeStride},
		{"screen_casing_tint", f.ScreenCasingTint, float32(paint.ScreenCasingTint)},
		{"screen_upper_lift", f.ScreenUpperLift, float32(paint.ScreenUpperLift)},
		{"scanline_lift", f.ScanlineLift, float32(paint.ScanlineLift)},
		{"steam_cycle_ms", f.SteamCycleMS, paint.SteamCycleMS},
		{"steam_puffs", f.SteamPuffs, paint.SteamPuffs},
		{"steam_row_ms", f.SteamRowMS, paint.SteamRowMS},
		{"steam_wiggle_ms", f.SteamWiggleMS, paint.SteamWiggleMS},
	} {
		if c.got != c.want {
			t.Errorf("furniture %s is %v, want %v", c.name, c.got, c.want)
		}
	}
}

// theCarpetIsTodays checks the speckle's period, and that its hash's mixes and
// codes lay the tones the painter lays.
func theCarpetIsTodays(t *testing.T, s *world.Speckle) {
	t.Helper()
	if s.Period != paint.SpecklePeriod {
		t.Errorf("the speckle's period is %d, want %d", s.Period, paint.SpecklePeriod)
	}
	for y := range 96 {
		for x := range 96 {
			ux, uy := uint32(x), uint32(y)
			m := [4]uint32{uint32(s.Mix[0]), uint32(s.Mix[1]), uint32(s.Mix[2]), uint32(s.Mix[3])}
			code := int(((ux*m[0] + uy*m[1]) ^ (ux * m[2]) ^ (uy * m[3])) % uint32(s.Period))
			want := 1
			switch {
			case slices.Contains(s.LightCodes, code):
				want = 0
			case slices.Contains(s.DarkCodes, code):
				want = 2
			}
			if got := paint.CarpetTone(x, y); got != want {
				t.Fatalf("at (%d, %d) the speckle %+v lays tone %d, the painter %d", x, y, *s, want, got)
			}
		}
	}
}

// theDialIsTodays checks the dial's rows, and that its hands' reaches draw the
// hands the painter draws at every minute of twelve hours.
func theDialIsTodays(t *testing.T, d *world.Dial) {
	t.Helper()
	if !reflect.DeepEqual(d.Rows, paint.ClockDial) {
		t.Errorf("the dial is %q, want %q", d.Rows, paint.ClockDial)
	}
	th := theme.All()[0]
	octants := [8][2]int{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}
	octant := func(turn float32) [2]int { return octants[int(math.Round(float64(turn*8)))%8] }
	cx, cy := len(d.Rows[0])/2, len(d.Rows)/2
	for m := range 12 * 60 {
		now := time.Date(2026, 11, 28, m/60, m%60, 0, 0, time.UTC)
		want := map[[2]int]bool{}
		hand := func(dir [2]int, reach int) {
			for step := 0; step <= reach; step++ {
				want[[2]int{cx + dir[0]*step, cy + dir[1]*step}] = true
			}
		}
		hour, minute := float32(now.Hour()%12), float32(now.Minute())
		hand(octant((hour+minute/60)/12), d.HourReach)
		mdir := octant(minute / 60)
		if mdir[0] != 0 && mdir[1] != 0 {
			hand(mdir, d.DiagonalMinuteReach)
		} else {
			hand(mdir, d.MinuteReach)
		}
		buf := pix.NewBuffer(len(d.Rows[0]), len(d.Rows), pix.RGB{})
		paint.PaintClock(buf, layout.Point{}, now, th)
		got := map[[2]int]bool{}
		for y := range buf.H() {
			for x := range buf.W() {
				if buf.At(x, y) == th.Office.ClockHand {
					got[[2]int{x, y}] = true
				}
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("at %s the dial's hands are %v, the painter's %v", now.Format("15:04"), want, got)
		}
	}
}
