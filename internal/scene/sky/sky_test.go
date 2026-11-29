package sky

import (
	"math"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/pix"
)

func TestASkyIsTheWeatherItIsGiven(t *testing.T) {
	rain, fair := At(clockFull(atHour(22)), Rain), At(clockFull(atHour(22)), Clear)
	if rain.Weather() != Rain {
		t.Errorf("weather %v, want rain", rain.Weather())
	}
	if rain.Transmission() != TransmissionOf(Rain) {
		t.Errorf("transmission %v, want rain's %v", rain.Transmission(), TransmissionOf(Rain))
	}
	if r, c := rain.Light().Exterior, fair.Light().Exterior; r >= c {
		t.Errorf("rain's night exterior %v is not below clear's %v", r, c)
	}
	if got, want := ResolveTones(rain, normal(), officeView(), officeLight()).GroundTint, (pix.RGB{R: 190, G: 200, B: 220}); got != want {
		t.Errorf("rain's ground tint %v, want %v", got, want)
	}
}

func TestBodyIsSunByDayMoonByNightNeverBoth(t *testing.T) {
	for slot := range 48 {
		h, m := slot/2, slot%2*30
		hour := float32(h) + float32(m)/60
		daytime := hour >= 5 && hour < 20
		switch e := clearSky(atHourMin(h, m)).Body(); e.Kind {
		case Sun:
			if !daytime {
				t.Errorf("sun only during the daylight ramp, got %d:%02d", h, m)
			}
		case Moon:
			if daytime {
				t.Errorf("moon only when the sun is down, got %d:%02d", h, m)
			}
		}
	}
}

func TestSunAltitudePeaksNearMiddayAndBottomsAtTheHorizon(t *testing.T) {
	noon := clearSky(atHourMin(12, 30)).Body().Altitude
	dawn := clearSky(atHourMin(6, 30)).Body().Altitude
	dusk := clearSky(atHourMin(18, 0)).Body().Altitude
	if noon <= 0.8 {
		t.Errorf("midday sun rides high: %v", noon)
	}
	if !(dawn < 0.4 && dusk < 0.5) {
		t.Errorf("dawn/dusk sit low: %v / %v", dawn, dusk)
	}
}

func TestWarmthIsHighLowOnTheHorizonAndNeutralAtApex(t *testing.T) {
	if clearSky(atHourMin(6, 30)).Body().Warmth <= 0.6 {
		t.Error("low sun is not warm/red")
	}
	if clearSky(atHourMin(12, 30)).Body().Warmth >= 0.3 {
		t.Error("apex sun is not neutral")
	}
}

func TestAzimuthAdvancesFromDawnToDusk(t *testing.T) {
	a := clearSky(atHourMin(7, 0)).Body().Azimuth
	b := clearSky(atHourMin(12, 0)).Body().Azimuth
	c := clearSky(atHourMin(18, 0)).Body().Azimuth
	if !(a < b && b < c) {
		t.Errorf("azimuth grows through the day: %v < %v < %v", a, b, c)
	}
}

func TestMoonLuminanceTracksPhase(t *testing.T) {
	lo, hi := float32(math.MaxFloat32), float32(-math.MaxFloat32)
	var loLum, hiLum float32
	for day := 1; day <= 30; day++ {
		s := onDay(day, 2)
		frac := moonPhaseAt(s)
		lum := clearSky(s).Body().Lum
		if frac < lo {
			lo, loLum = frac, lum
		}
		if frac > hi {
			hi, hiLum = frac, lum
		}
	}
	if hiLum <= loLum {
		t.Errorf("fuller moon lights brighter (%v vs %v)", hiLum, loLum)
	}
}

func TestNightExteriorTracksWeatherAtAFixedPhase(t *testing.T) {
	// One instant, so one moon phase: only the weather varies.
	night := onDay(1, 2)
	cloudless := atWith(night, Clear).Light().Exterior
	storm := atWith(night, Storm).Light().Exterior
	if cloudless <= storm {
		t.Errorf("clear night brighter than storm night at equal phase: %v vs %v", cloudless, storm)
	}
	if storm <= 0 {
		t.Errorf("storm night keeps some city glow: %v", storm)
	}
	if noon := atWith(atHourMin(12, 0), Clear).Light().Exterior; noon <= 0.9 {
		t.Errorf("clear noon ~fully lit: %v", noon)
	}
}

func TestInteriorBrightnessIsAltitudeCoupled(t *testing.T) {
	noon := atWith(atHourMin(12, 0), Storm).Light().Exterior
	dusk := atWith(atHourMin(18, 0), Storm).Light().Exterior
	if noon <= dusk {
		t.Errorf("a stormy noon out-lights a stormy dusk: %v vs %v", noon, dusk)
	}
}

func TestSolarNoonOutshinesTheBrightestNight(t *testing.T) {
	// Every weather at the FULLEST moon: its cityBounce floor plus peak lunar
	// illumination.
	fullMoonDay, best := 1, float32(-1)
	for day := 1; day <= 31; day++ {
		if p := moonPhaseAt(onDay(day, 2)); p >= best {
			fullMoonDay, best = day, p
		}
	}
	stormNoon := atWith(atHourMin(12, 0), Storm).Light().Exterior
	for _, w := range AllWeathers {
		// The night's brightest ten-minute mark, since the moon's apex moves
		// with its age.
		var fullMoon float32
		for m := range 9 * 6 {
			at := onDay(fullMoonDay, 20).Add(time.Duration(m) * 10 * time.Minute)
			fullMoon = max(fullMoon, atWith(at, w).Light().Exterior)
		}
		if stormNoon <= fullMoon {
			t.Errorf("a stormy solar noon must outshine a %v full-moon midnight: %v vs %v", w, stormNoon, fullMoon)
		}
	}
}

// How far a true lunation strays from the mean one: under a day.
const maxMissDays = 1.0

// 2026's full moons, month, day, hour, minute UTC, from NASA GSFC's "Phases of
// the Moon 2001 to 2100" (https://eclipse.gsfc.nasa.gov/phase/phases2001.html).
var fullMoons2026 = [13][4]int{
	{1, 3, 10, 3},
	{2, 1, 22, 9},
	{3, 3, 11, 38},
	{4, 2, 2, 12},
	{5, 1, 17, 23},
	{5, 31, 8, 45},
	{6, 29, 23, 57},
	{7, 29, 14, 36},
	{8, 28, 4, 18},
	{9, 26, 16, 49},
	{10, 26, 4, 12},
	{11, 24, 14, 53},
	{12, 24, 1, 28},
}

func utc2026(e [4]int) time.Time { return utc(2026, time.Month(e[0]), e[1], e[2], e[3]) }

// The phase lands on every 2026 new and full moon in the same NASA table; the
// tolerance is the illuminated fraction a maxMissDays miss leaves.
func TestTheMoonPhaseLandsOnPublishedLunations(t *testing.T) {
	tolerance := (1.0 - cos32(float32(tau32*maxMissDays)/synodicDays)) / 2.0
	newMoons := [12][4]int{
		{1, 18, 19, 52},
		{2, 17, 12, 1},
		{3, 19, 1, 23},
		{4, 17, 11, 52},
		{5, 16, 20, 1},
		{6, 15, 2, 54},
		{7, 14, 9, 43},
		{8, 12, 17, 37},
		{9, 11, 3, 27},
		{10, 10, 15, 50},
		{11, 9, 7, 2},
		{12, 9, 0, 52},
	}
	for _, e := range newMoons {
		if lit := moonPhaseAt(utc2026(e)); lit >= tolerance {
			t.Errorf("new moon 2026-%v lit %v", e, lit)
		}
	}
	for _, e := range fullMoons2026 {
		if lit := moonPhaseAt(utc2026(e)); lit <= 1.0-tolerance {
			t.Errorf("full moon 2026-%v lit %v", e, lit)
		}
	}
}

// newMoonEpochUnixDays's literal and the instant its doc names are one fact.
func TestTheNewMoonEpochIsTheInstantItsDocNames(t *testing.T) {
	named := float64(utc(2019, 11, 27, 2, 56).Unix()) / 86_400.0
	// A few minutes: above the literal's f32 step, below any mistyped date.
	if math.Abs(float64(newMoonEpochUnixDays)-named) >= 0.005 {
		t.Errorf("%v is not 2019-11-27 02:56 (%v)", newMoonEpochUnixDays, named)
	}
}

// The moon waxes from new to full and wanes after, on the First and Last
// Quarter columns of NASA GSFC's table.
func TestTheMoonWaxesToFullAndWanesAfter(t *testing.T) {
	for _, e := range [][4]int{{1, 26, 4, 47}, {7, 21, 11, 6}} {
		if !clearSky(utc2026(e)).MoonWaxing() {
			t.Errorf("first quarter 2026-%v does not wax", e)
		}
	}
	for _, e := range [][4]int{{1, 10, 15, 48}, {8, 6, 2, 21}} {
		if clearSky(utc2026(e)).MoonWaxing() {
			t.Errorf("last quarter 2026-%v does not wane", e)
		}
	}
	// The flip itself sits within a miss of every full moon.
	miss := time.Duration(maxMissDays * 86_400 * float64(time.Second))
	for _, e := range fullMoons2026 {
		full := utc2026(e)
		if !clearSky(full.Add(-miss)).MoonWaxing() {
			t.Errorf("does not wax a miss before full 2026-%v", e)
		}
		if clearSky(full.Add(miss)).MoonWaxing() {
			t.Errorf("does not wane a miss after full 2026-%v", e)
		}
	}
}

// A full moon is up from dusk to dawn, a first quarter sets before midnight,
// and a new moon is down all night.
func TestTheMoonKeepsItsPhasesHours(t *testing.T) {
	up := func(h, age float32) bool { _, ok := moonArc(h, age); return ok }
	full := synodicDays / 2.0
	for _, h := range []float32{20.5, 23.0, 2.0, 4.5} {
		if !up(h, full) {
			t.Errorf("a full moon is down at %v", h)
		}
		if up(h, 0) {
			t.Errorf("a new moon is up at %v", h)
		}
	}
	firstQuarter := synodicDays / 4.0
	if !up(22.5, firstQuarter) {
		t.Error("a first quarter is not up late evening")
	}
	if up(23.5, firstQuarter) {
		t.Error("a first quarter has not set by midnight")
	}
}

// Night comes in over nightfallH after dusk and goes over it before dawn.
func TestNightfallRampsAcrossDuskAndDawn(t *testing.T) {
	between := func(x float32) bool { return x >= 0 && x < 1 }
	if nightfall(12.0) != 0 || nightfall(sunSetH) != 0 {
		t.Error("night by day")
	}
	if !between(nightfall(sunSetH + nightfallH/2)) {
		t.Error("dusk does not ramp")
	}
	if nightfall(0.0) != 1.0 {
		t.Error("midnight is not full night")
	}
	if !between(nightfall(sunRiseH - nightfallH/2)) {
		t.Error("dawn does not ramp")
	}
}

// The moon's light and the sky's other night terms ride one nightfall: a night
// whose moon is already up through the dusk ramp.
func TestTheMoonsLightRidesTheSkysNightfall(t *testing.T) {
	rampLit := func(m int) bool {
		s := atWith(onDay(1, 20).Add(time.Duration(m)*time.Minute), Clear)
		return s.Body().Altitude > 0 && s.Nightfall() < 1.0
	}
	found := false
	for m := range 45 {
		found = found || rampLit(m)
	}
	if !found {
		t.Error("the moon is not up while night comes in")
	}
	for m := range 9 * 60 {
		s := atWith(onDay(1, 20).Add(time.Duration(m)*time.Minute), Clear)
		e := s.Body()
		want := float32(float32(float32(moonPeakLum*e.Altitude)*s.MoonPhase()) * s.Nightfall())
		if e.Lum != want {
			t.Fatalf("minute %d: %v vs %v", m, e.Lum, want)
		}
	}
}

// The local hour is the time's own location's, the instant the moon's and the
// weather's.
func TestTheLocalHourIsTheTimesLocationAndTheEpochIsTheInstant(t *testing.T) {
	instant := time.Date(2026, 6, 1, 2, 0, 0, 0, time.UTC)
	other := instant.In(time.FixedZone("", -7*3600))
	a, b := clearSky(instant), clearSky(other)
	if a.Weather() != b.Weather() || a.MoonPhase() != b.MoonPhase() || a.MoonWaxing() != b.MoonWaxing() {
		t.Error("the instant's sky differs by zone")
	}
	if a.Nightfall() != 1 || b.Nightfall() != 0 || a.Body().Kind != Moon || b.Body().Kind != Sun {
		t.Errorf("02:00 UTC is %v/%v, 19:00 at -7 is %v/%v", a.Body().Kind, a.Nightfall(), b.Body().Kind, b.Nightfall())
	}
}
