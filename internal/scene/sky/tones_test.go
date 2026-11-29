package sky

import (
	"fmt"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func tonesAt(now time.Time, w Weather) Tones {
	return ResolveTones(atWith(now, w), normal(), officeView(), officeLight())
}

// Hand-built Body and Transmission values, not real clock times: a real moon's
// low altitude and luminance could never produce these, so a maximally
// warm and lit MOON proves the gate is absolute rather than well-behaved in
// practice.
func TestGoldenHourBlazeIsSunOnly(t *testing.T) {
	full := Transmission{Direct: 1, Diffuse: 1, Disc: 1}
	moon := Body{Kind: Moon, Altitude: 1, Azimuth: 0.5, Warmth: 1, Lum: 1}
	if got := goldenHourBlaze(moon, full); got != 0 {
		t.Errorf("a moon blazes at %v, even at maximal warmth and luminance", got)
	}
	sun := moon
	sun.Kind = Sun
	if got := goldenHourBlaze(sun, full); got <= 0.9 {
		t.Errorf("a maximal sun blazes only %v", got)
	}
}

// Every value the sky hands the painters moves by at most a step a minute,
// through every hour, weather and moon age: none flips at dusk or dawn.
func TestTheLookMovesWithoutAStepMinuteByMinute(t *testing.T) {
	const maxStep = 0.04
	const maxChannelStep = 4
	scalars := func(l Tones) [8]float32 {
		return [8]float32{
			l.Darkness, l.Sunlight, l.GroundWash[0].Strength, l.GroundWash[1].Strength,
			l.ObjectWash[0].Strength, l.ObjectWash[1].Strength, l.GoldenHour, l.StarStrength,
		}
	}
	scalarNames := [8]string{"darkness", "sunlight", "ground dim", "ground lift", "object dim", "object lift", "golden hour", "stars"}
	channels := func(l Tones) [2]pix.RGB { return [2]pix.RGB{l.GlassHorizon, l.GlassZenith} }
	channelNames := [2]string{"glass horizon", "glass zenith"}
	chanStep := func(a, b pix.RGB) int {
		d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
		return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
	}
	for _, day := range []int{0, 4, 8, 11, 15, 19, 23, 26} {
		midnight := onDay(day, 0)
		for _, w := range []Weather{Clear, Fog, Snow, Storm} {
			look := func(m int) Tones { return tonesAt(midnight.Add(time.Duration(m)*time.Minute), w) }
			prev := look(0)
			for m := 1; m < 24*60; m++ {
				next := look(m)
				at := fmt.Sprintf("day %d %v %02d:%02d", day, w, m/60, m%60)
				pa, na := scalars(prev), scalars(next)
				for i := range pa {
					if abs32(na[i]-pa[i]) > maxStep {
						t.Fatalf("%s stepped %v -> %v at %s", scalarNames[i], pa[i], na[i], at)
					}
				}
				pc, nc := channels(prev), channels(next)
				for i := range pc {
					if chanStep(pc[i], nc[i]) > maxChannelStep {
						t.Fatalf("%s stepped %v -> %v at %s", channelNames[i], pc[i], nc[i], at)
					}
				}
				prev = next
			}
		}
	}
}

func abs32(x float32) float32 { return max(x, -x) }

func TestWeatherGroundTintDiffersByVariant(t *testing.T) {
	cloudless, rain, fog := officeTint(Clear), officeTint(Rain), officeTint(Fog)
	if cloudless == rain {
		t.Error("rain biases the ground cooler")
	}
	if cloudless == fog {
		t.Error("fog desaturates")
	}
	if rain.B < rain.R {
		t.Errorf("rain tint should be cool (blue >= red), got %v", rain)
	}
}

func TestWeatherGroundTintClearIsNearNeutral(t *testing.T) {
	if c := officeTint(Clear); c.R <= 200 || c.G <= 200 || c.B <= 200 {
		t.Errorf("clear should be a near-white slight-warm tint, got %v", c)
	}
}

func TestFogGroundTintIsBrighterThanOvercast(t *testing.T) {
	lum := func(c pix.RGB) int { return int(c.R) + int(c.G) + int(c.B) }
	fog, oc := officeTint(Fog), officeTint(Overcast)
	if lum(fog) <= lum(oc) {
		t.Errorf("fog %v should outshine overcast %v", fog, oc)
	}
}

func TestStarsGateOnNightNotDarknessAlone(t *testing.T) {
	// A HIGH darkness passed at an hour when the sun is up: the pale dawn sky is
	// dark enough to pass a darkness gate, yet washes the stars out.
	if got := nightStarStrength(atWith(atHour(7), Clear), 0.6); got != 0 {
		t.Errorf("stars at 7am while the sun is up: %v", got)
	}
	stars := func(w Weather) float32 { return tonesAt(atHour(2), w).StarStrength }
	if stars(Clear) <= officeView().CitySky.StarMin {
		t.Error("a clear night should light the stars")
	}
	if stars(Overcast) != 0 {
		t.Error("overcast should hide the stars even at night")
	}
}

func TestTheGroundIsDimmedByTheDarkAndLiftedByTheSun(t *testing.T) {
	wash := func(h int) [2]Wash { return tonesAt(atHour(h), Clear).GroundWash }
	noon, night := wash(12), wash(0)
	if night[0].Tint != normal().Lighting.NightTint {
		t.Error("the dim is not the night tint")
	}
	if noon[1].Tint != officeView().CitySky.SunTint {
		t.Error("the lift is not the sun tint")
	}
	if noon[1].Strength <= 0 {
		t.Error("a clear noon lifts the ground")
	}
	if night[1].Strength != 0 {
		t.Error("the moon lifts nothing")
	}
	if night[0].Strength <= noon[0].Strength {
		t.Error("midnight dims the ground past noon")
	}
	if night[0].Strength >= officeView().CitySky.NightGroundDim {
		t.Error("the dim rides the darkness, which the city's glow keeps short of full")
	}
}

func TestALitObjectTakesTheGroundsDaylightAtItsShare(t *testing.T) {
	for _, hm := range [][2]int{{0, 0}, {3, 0}, {7, 0}, {12, 30}, {19, 30}, {22, 0}} {
		look := ResolveTones(atWith(atHourMin(hm[0], hm[1]), Clear), normal(), officeView(), officeLight())
		if got, want := look.ObjectWash[1].Strength, float32(look.GroundWash[1].Strength*officeView().CitySky.ObjectWashShare); got != want {
			t.Errorf("%02d:%02d: %v vs %v", hm[0], hm[1], got, want)
		}
	}
}

func TestSkyShareReachesTheHorizonColourSevenTenthsDown(t *testing.T) {
	if got := HorizonShare(officeView(), 0, 10); got != 0 {
		t.Errorf("top: %v", got)
	}
	if got := HorizonShare(officeView(), 7, 10); got != 1 {
		t.Errorf("seven tenths: %v", got)
	}
	if got := HorizonShare(officeView(), 9, 10); got != 1 {
		t.Errorf("past the horizon: %v", got)
	}
	if got := HorizonShare(officeView(), 3.5, 10); got != 0.5 {
		t.Errorf("halfway: %v", got)
	}
}

func TestResolveCarriesTheSkyItsTonesAndTheFrame(t *testing.T) {
	timing := clockFull(atHour(12))
	s := atWith(timing.Now, Rain)
	parts := &worldtest.Office().Parts
	m := Resolve(s, normal(), &parts.View, &parts.Light, 3, timing)
	if m.Sky != s || m.Tones != ResolveTones(s, normal(), &parts.View, &parts.Light) || m.Altitude != 3 || m.Timing != timing {
		t.Errorf("%+v", m)
	}
}
