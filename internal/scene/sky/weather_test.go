package sky

import "testing"

func TestStormTransmitsLessThanRainOverall(t *testing.T) {
	s, r := TransmissionOf(Storm), TransmissionOf(Rain)
	if !(s.Direct <= r.Direct && s.Diffuse < r.Diffuse) {
		t.Errorf("storm steady-state darker than rain: %v vs %v", s, r)
	}
}

func TestClearBeamsHardOvercastKillsTheBeam(t *testing.T) {
	if TransmissionOf(Clear).Direct <= 0.9 {
		t.Error("clear is not a hard beam")
	}
	for _, w := range []Weather{Overcast, Rain, Storm} {
		if TransmissionOf(w).Direct != 0 {
			t.Errorf("%v does not scatter the beam to nothing", w)
		}
	}
}

func TestFogIsALuminousDiffuseWhiteout(t *testing.T) {
	f := TransmissionOf(Fog)
	if f.Diffuse < TransmissionOf(Overcast).Diffuse {
		t.Error("fog is not a bright veil")
	}
	if f.Direct >= 0.2 {
		t.Error("fog is not near-shadowless")
	}
	if f.Disc >= 0.2 {
		t.Error("the disc is not lost in fog")
	}
}

func TestDiscVisibilityIsClearThenHazyThenGone(t *testing.T) {
	if TransmissionOf(Clear).Disc <= 0.9 {
		t.Error("clear hides the disc")
	}
	if d := TransmissionOf(Smog).Disc; d < 0 || d >= 0.6 {
		t.Errorf("haze does not half-hide the disc: %v", d)
	}
	if TransmissionOf(Overcast).Disc >= 0.1 {
		t.Error("overcast shows the disc")
	}
}

func TestWindyNearFullBeam(t *testing.T) {
	if TransmissionOf(Windy).Direct <= 0.5 {
		t.Error("windy loses its strong beam")
	}
}

func TestHazeAndSnowKeepAFaintButNonzeroBeam(t *testing.T) {
	for _, w := range []Weather{Snow, Fog, Smog} {
		if d := TransmissionOf(w).Direct; !(0 < d && d < 0.5) {
			t.Errorf("%v should keep a faint but nonzero beam: %v", w, d)
		}
	}
}

func TestStormDiffuseDimmerThanOvercast(t *testing.T) {
	if TransmissionOf(Storm).Diffuse >= TransmissionOf(Overcast).Diffuse {
		t.Error("storm diffuse is not dimmer than overcast")
	}
}

func TestNightFloorVariesByWeather(t *testing.T) {
	if cityBounce(Snow) < cityBounce(Clear) {
		t.Error("snow albedo should bounce at least as much as a clear night")
	}
	if cityBounce(Clear) <= cityBounce(Overcast) {
		t.Error("clear night should out-glow overcast")
	}
	if cityBounce(Storm) >= cityBounce(Overcast) || cityBounce(Storm) >= cityBounce(Clear) {
		t.Error("storm should swallow more glow than overcast and clear")
	}
	for _, w := range AllWeathers {
		if cityBounce(w) <= 0 {
			t.Errorf("%v must keep a nonzero city-bounce floor", w)
		}
	}
}
