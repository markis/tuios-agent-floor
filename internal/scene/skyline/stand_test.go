package skyline

import (
	"testing"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
)

func bundled(tb testing.TB) *art.Pack {
	tb.Helper()
	pack, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		tb.Fatal(err)
	}
	return pack
}

// rise is the most a stand rises over the sill of a glass glassH tall.
func rise(glassH int, s *Stand) int { return glassH - s.Top }

// inPlane is the stands of p, in order.
func inPlane(stands []Stand, p Plane) []Stand {
	var out []Stand
	for i := range stands {
		if stands[i].Plane == p {
			out = append(out, stands[i])
		}
	}
	return out
}

// skyline.rs:613 all_lists_every_plane_at_its_index.
func TestThePlanesAreFarToNear(t *testing.T) {
	for i, p := range Planes {
		if int(p) != i {
			t.Errorf("Planes[%d] is plane %d", i, p)
		}
	}
	if Planes != [...]Plane{Far, Mid, Near} {
		t.Errorf("Planes = %v, want far, mid, near", Planes)
	}
}

// skyline.rs:677 the_city_is_drawn_far_to_near_across_the_whole_run.
func TestTheCityIsDrawnFarToNearAcrossTheWholeRun(t *testing.T) {
	stands := Stands(bundled(t), officeView(), 120, 20, 0)
	for i := 1; i < len(stands); i++ {
		if stands[i-1].Plane > stands[i].Plane {
			t.Fatalf("stand %d is plane %d after plane %d", i, stands[i].Plane, stands[i-1].Plane)
		}
	}
	for _, p := range Planes {
		in := inPlane(stands, p)
		if len(in) == 0 {
			t.Fatalf("plane %d stands nothing", p)
		}
		reach := in[0].X + in[0].W
		for i := range in {
			reach = max(reach, in[i].X+in[i].W)
		}
		if gap := depthOf(officeView().CitySky, p).Gap[1]; reach+gap < 120 {
			t.Errorf("plane %d reaches %d, short of the run's east end but for a gap of %d", p, reach, gap)
		}
	}
}

// skyline.rs:701 a_wider_run_shows_more_of_the_same_city.
func TestAWiderRunShowsMoreOfTheSameCity(t *testing.T) {
	pack := bundled(t)
	type place struct{ plane, x, top int }
	places := func(stands []Stand) map[place]bool {
		out := map[place]bool{}
		for i := range stands {
			out[place{int(stands[i].Plane), stands[i].X, stands[i].Top}] = true
		}
		return out
	}
	narrow, wide := places(Stands(pack, officeView(), 60, 20, 0)), places(Stands(pack, officeView(), 140, 20, 0))
	if len(narrow) == 0 || len(wide) <= len(narrow) {
		t.Fatalf("%d stands in 60 columns, %d in 140", len(narrow), len(wide))
	}
	for p := range narrow {
		if !wide[p] {
			t.Errorf("%v does not stay put", p)
		}
	}
}

// skyline.rs:711 a_building_stands_only_in_the_planes_it_names.
func TestABuildingStandsOnlyInThePlanesItNames(t *testing.T) {
	stands := Stands(bundled(t), officeView(), 200, 20, 0)
	for i := range stands {
		s := &stands[i]
		cp, packs := s.Plane.cityPlane()
		switch {
		case !packs && s.Building != nil:
			t.Errorf("stand %d: %s in the far plane, which is all blocks", i, s.Building.Name)
		case packs && s.Building == nil:
			t.Errorf("stand %d: the bundled pack stands buildings in plane %d, not a block", i, s.Plane)
		case packs && !s.Building.StandsIn(cp):
			t.Errorf("stand %d: %s in plane %d", i, s.Building.Name, s.Plane)
		}
	}
}

// skyline.rs:734 every_window_keeps_its_sky_and_shows_every_plane.
func TestEveryWindowKeepsItsSkyAndShowsEveryPlane(t *testing.T) {
	pack := bundled(t)
	for _, glassH := range []int{12, 16, 21, 38, 60} {
		skyRows := ClearRows(officeView(), glassH)
		if skyRows <= 0 {
			t.Errorf("%d-row glass keeps no sky", glassH)
		}
		for _, altitude := range []float32{0, 1} {
			stands := Stands(pack, officeView(), 120, glassH, altitude)
			for _, p := range Planes {
				shows := false
				in := inPlane(stands, p)
				for i := range in {
					r := rise(glassH, &in[i])
					shows = shows || r > 0
					if r > glassH-skyRows {
						t.Errorf("plane %d rises %d behind %d-row glass at altitude %v, into the top %d rows",
							p, r, glassH, altitude, skyRows)
					}
				}
				if !shows {
					t.Errorf("plane %d does not show behind %d-row glass at altitude %v", p, glassH, altitude)
				}
			}
		}
	}
}

// tallestRise is the most any stand of p rises behind a glass glassH tall.
func tallestRise(t *testing.T, stands []Stand, p Plane, glassH int) int {
	t.Helper()
	in := inPlane(stands, p)
	if len(in) == 0 {
		t.Fatalf("plane %d stands nothing", p)
	}
	most := rise(glassH, &in[0])
	for i := range in {
		most = max(most, rise(glassH, &in[i]))
	}
	return most
}

// skyline.rs:766 from_the_ground_floor_the_nearer_planes_stand_taller.
func TestFromTheGroundFloorTheNearerPlanesStandTaller(t *testing.T) {
	pack := bundled(t)
	for _, glassH := range []int{12, 38, 60} {
		stands := Stands(pack, officeView(), 200, glassH, 0)
		far, mid, near := tallestRise(t, stands, Far, glassH), tallestRise(t, stands, Mid, glassH),
			tallestRise(t, stands, Near, glassH)
		if far > mid || mid > near {
			t.Errorf("behind %d-row glass the planes rise %d, %d, %d far to near", glassH, far, mid, near)
		}
	}
}

// skyline.rs:786 a_higher_office_sees_the_near_city_lower_and_the_horizon_hold.
func TestAHigherOfficeSeesTheNearCityLowerAndTheHorizonHold(t *testing.T) {
	pack := bundled(t)
	ground, top := Stands(pack, officeView(), 80, 38, 0), Stands(pack, officeView(), 80, 38, 1)
	lower := false
	for i := range min(len(ground), len(top)) {
		g, h := rise(38, &ground[i]), rise(38, &top[i])
		if ground[i].Plane == Far {
			if h != g {
				t.Errorf("stand %d: the horizon rises %d from the top floor, %d from the ground", i, h, g)
			}
			continue
		}
		if h > g {
			t.Errorf("stand %d of plane %d rises %d from the top floor, %d from the ground", i, ground[i].Plane, h, g)
		}
		lower = lower || h < g
	}
	if !lower {
		t.Error("the nearer planes do not drop away")
	}
}

// skyline.rs:1038 more_windows_burn_as_it_darkens, at the rest beat.
func TestMoreWindowsBurnAsItDarkens(t *testing.T) {
	count := func(darkness float32) int {
		n := 0
		for i := range 2000 {
			if _, on := lit(officeView().CitySky, Near, 7, i, darkness); on {
				n++
			}
		}
		return n
	}
	noon, dusk, night := count(0), count(0.5), count(1)
	if noon >= dusk || dusk >= night {
		t.Errorf("%d < %d < %d does not hold", noon, dusk, night)
	}
	if noon <= 0 {
		t.Error("no light is on by day")
	}
	if night >= 2000 {
		t.Error("every window burns all night")
	}
	for i := range 2000 {
		if _, on := lit(officeView().CitySky, Near, 7, i, 0.3); on {
			if _, still := lit(officeView().CitySky, Near, 7, i, 0.9); !still {
				t.Errorf("window %d is on at 0.3 and off at 0.9", i)
			}
		}
	}
}
