package skyline

import "testing"

// skyline.rs:68 band.
func TestTheBandsAreTheReferences(t *testing.T) {
	for _, c := range []struct {
		p        Plane
		altitude float32
		want     int
	}{
		{Near, 0, 24}, {Near, 1, 13}, {Mid, 1, 15}, {Far, 1, 11}, {Near, 2, 13}, {Near, -1, 24},
	} {
		if got := c.p.Band(officeView(), 38, c.altitude); got != c.want {
			t.Errorf("plane %d Band(38, %v) = %d, want %d", c.p, c.altitude, got, c.want)
		}
	}
}

// skyline.rs:217 clear_sky_rows, :739.
func TestClearRowsAreWhatNoPlaneReaches(t *testing.T) {
	for glassH, want := range map[int]int{12: 5, 17: 6, 26: 10, 36: 13} {
		if got := ClearRows(officeView(), glassH); got != want {
			t.Errorf("ClearRows(%d) = %d, want %d", glassH, got, want)
		}
	}
	for _, glassH := range []int{12, 16, 21, 38, 60} {
		if ClearRows(officeView(), glassH) <= 0 {
			t.Errorf("ClearRows(%d) = %d, want above 0", glassH, ClearRows(officeView(), glassH))
		}
	}
}

// A sky with no city leaves the whole glass clear for the clouds.
func TestASkyWithNoCityLeavesTheWholeGlassClear(t *testing.T) {
	view := *officeView()
	view.Sky, view.CitySky = officeView().TheSky(), nil
	for _, glassH := range []int{1, 12, 38, 60} {
		if got := ClearRows(&view, glassH); got != glassH {
			t.Errorf("a sky's ClearRows(%d) = %d, want the whole glass", glassH, got)
		}
	}
}
