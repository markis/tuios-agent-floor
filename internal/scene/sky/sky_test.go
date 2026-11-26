package sky

import (
	"math"
	"testing"
	"time"

	"tuios-office/internal/scene/clock"
)

// paintFrameMS is one 30 fps frame truncated to whole ms.
const paintFrameMS = 33

func flashLevelAt(beat clock.Beat, p Policy) float32 { return strikePhaseAt(beat, p).Level() }

func TestBodyIsSunByDayMoonByNightNeverBoth(t *testing.T) {
	for slot := range 48 {
		h, m := slot/2, slot%2*30
		hour := float32(h) + float32(m)/60
		daytime := hour >= 5 && hour < 20
		switch e := clockSky(atHourMin(h, m)).Body(); e.Kind {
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
	noon := clockSky(atHourMin(12, 30)).Body().Altitude
	dawn := clockSky(atHourMin(6, 30)).Body().Altitude
	dusk := clockSky(atHourMin(18, 0)).Body().Altitude
	if noon <= 0.8 {
		t.Errorf("midday sun rides high: %v", noon)
	}
	if !(dawn < 0.4 && dusk < 0.5) {
		t.Errorf("dawn/dusk sit low: %v / %v", dawn, dusk)
	}
}

func TestWarmthIsHighLowOnTheHorizonAndNeutralAtApex(t *testing.T) {
	if clockSky(atHourMin(6, 30)).Body().Warmth <= 0.6 {
		t.Error("low sun is not warm/red")
	}
	if clockSky(atHourMin(12, 30)).Body().Warmth >= 0.3 {
		t.Error("apex sun is not neutral")
	}
}

func TestAzimuthAdvancesFromDawnToDusk(t *testing.T) {
	a := clockSky(atHourMin(7, 0)).Body().Azimuth
	b := clockSky(atHourMin(12, 0)).Body().Azimuth
	c := clockSky(atHourMin(18, 0)).Body().Azimuth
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
		lum := clockSky(s).Body().Lum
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

func TestLightningEnvelopeIsATwoPulseThenDark(t *testing.T) {
	env := func(since uint64) float32 {
		phase, ok := lightning.Phase(since, 0)
		if !ok {
			return 0
		}
		return strike[phase].Level()
	}
	mid := func(phase uint64) uint64 { return phase*strikePhaseMS + strikePhaseMS/2 }
	if env(0) != 1.0 {
		t.Error("no primary strike")
	}
	if env(mid(1)) >= env(mid(0)) {
		t.Error("no dim between flickers")
	}
	if env(mid(2)) <= env(mid(1)) {
		t.Error("the after-flash does not rebrighten")
	}
	if env(strikeMS) != 0 {
		t.Error("the flash is not over")
	}
	if env(5000) != 0 {
		t.Error("not dark between strikes")
	}
}

// A strike stays inside the photosensitive-safe envelope: at most four phases,
// each at least PhotosensitivePhaseMinMS, and at most
// PhotosensitiveFlashesPerSecond flashes in any second.
func TestAStrikeKeepsThePhotosensitiveFlashBounds(t *testing.T) {
	env := func(since uint64) float32 {
		phase, ok := lightning.Phase(since, 0)
		if !ok {
			return 0
		}
		return strike[phase].Level()
	}
	type run struct {
		level float32
		len   uint64
	}
	var phases []run
	samples := []clock.Sample{{MS: 0, Level: 0}}
	for ms := uint64(0); ms <= strikeMS; ms++ {
		l := env(ms)
		if n := len(phases); n > 0 && phases[n-1].level == l {
			phases[n-1].len++
		} else {
			phases = append(phases, run{l, 1})
		}
		samples = append(samples, clock.Sample{MS: ms, Level: l})
	}
	lit := phases[:len(phases)-1]
	if len(lit) > 4 {
		t.Errorf("%v", lit)
	}
	for _, p := range lit {
		if p.len < clock.PhotosensitivePhaseMinMS {
			t.Errorf("%v", lit)
		}
	}
	if got := clock.MostFlashesInASecond(samples); got > clock.PhotosensitiveFlashesPerSecond {
		t.Errorf("%d flashes: %v", got, phases)
	}
}

// A full storm on every tier, sampled at a live painter's rate across many
// strikes: never more than three flashes in any second of wall time.
func TestAStormFlashesAtMostThreeTimesASecondOnEveryTier(t *testing.T) {
	const buckets = 40
	storm := Forced(Storm)
	for _, m := range clock.Motions {
		pace, _ := m.Pace()
		span := buckets * lightningPeriodMS * max(pace, 1)
		var samples []clock.Sample
		for ms := uint64(0); ms < span; ms += paintFrameMS {
			samples = append(samples, clock.Sample{MS: ms, Level: flashLevelAt(m.Beat(atMS(ms)), storm)})
		}
		most := clock.MostFlashesInASecond(samples)
		if most > clock.PhotosensitiveFlashesPerSecond {
			t.Errorf("%v: %d", m, most)
		}
		if m != clock.Still && most == 0 {
			t.Errorf("%v never struck", m)
		}
	}
}

// Every strike ends before its bucket's last strikeGapMS, so a scrub into that
// gap never shows a flash.
func TestEveryStrikeLeavesItsBucketsLastGapDark(t *testing.T) {
	for bucket := range uint64(200_000) {
		quiet := (bucket+1)*lightningPeriodMS - strikeGapMS
		if strikeStart(bucket)+strikeMS > quiet {
			t.Fatalf("bucket %d", bucket)
		}
	}
}

// Two strikes never fall within a second of each other, so their flashes never
// add up past three a second.
func TestStrikesAreAtLeastASecondApart(t *testing.T) {
	for bucket := range uint64(100_000) {
		end := strikeStart(bucket) + strikeMS
		next := strikeStart(bucket + 1)
		if next-end < 1000 {
			t.Fatalf("bucket %d", bucket)
		}
	}
}

func TestLightningStrikesAreJitteredNotMetronomic(t *testing.T) {
	distinct := map[uint64]bool{}
	for b := range uint64(24) {
		distinct[strikeStart(b)-b*lightningPeriodMS] = true
	}
	if len(distinct) <= 12 {
		t.Errorf("strike offsets should vary across buckets, got %d distinct", len(distinct))
	}
}

// At rest no strike flashes, for the photosensitive.
func TestNoStrikeFlashesAtRest(t *testing.T) {
	for bucket := range uint64(24) {
		s := At(clock.Still.Timing(atMS(strikeStart(bucket))), Forced(Storm))
		if s.Flash() != 0 {
			t.Errorf("bucket %d", bucket)
		}
	}
}

// The one pin on the clock-to-flash path through At, and on the flash being the
// storm's alone.
func TestAStrikeFlashesAtItsBucketOffsetAndEndsWithTheFlash(t *testing.T) {
	for bucket := range uint64(24) {
		off := strikeStart(bucket) - bucket*lightningPeriodMS
		at := func(ms uint64) time.Time { return atMS(bucket*lightningPeriodMS + ms) }
		storm := func(ms uint64) float32 { return atWith(at(ms), Storm).Flash() }
		if storm(off) != Primary.Level() {
			t.Errorf("bucket %d: no primary strike at its offset", bucket)
		}
		if storm(off+strikeMS) != 0 {
			t.Errorf("bucket %d: the flash outlasts the strike", bucket)
		}
		if off > 0 && storm(off-1) != 0 {
			t.Errorf("bucket %d: a flash before the strike", bucket)
		}
		for _, w := range AllWeathers {
			if w != Storm && atWith(at(off), w).Flash() != 0 {
				t.Errorf("%v never strikes", w)
			}
		}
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
		if !clockSky(utc2026(e)).MoonWaxing() {
			t.Errorf("first quarter 2026-%v does not wax", e)
		}
	}
	for _, e := range [][4]int{{1, 10, 15, 48}, {8, 6, 2, 21}} {
		if clockSky(utc2026(e)).MoonWaxing() {
			t.Errorf("last quarter 2026-%v does not wane", e)
		}
	}
	// The flip itself sits within a miss of every full moon.
	miss := time.Duration(maxMissDays * 86_400 * float64(time.Second))
	for _, e := range fullMoons2026 {
		full := utc2026(e)
		if !clockSky(full.Add(-miss)).MoonWaxing() {
			t.Errorf("does not wax a miss before full 2026-%v", e)
		}
		if clockSky(full.Add(miss)).MoonWaxing() {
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

// A fraction of a storm fires that share of the strikes, and a stronger storm
// keeps every strike a weaker one fired.
func TestAChangingStormFiresItsShareOfTheStrikes(t *testing.T) {
	const buckets, shares = 10_000, 20
	share := func(k int) float32 { return float32(k) / shares }
	for _, k := range []int{0, shares / 4, shares / 2, 3 * shares / 4, shares} {
		fired := 0
		for b := range uint64(buckets) {
			if strikes(b, share(k)) {
				fired++
			}
		}
		if rate := float32(fired) / buckets; abs32(rate-share(k)) >= 0.03 {
			t.Errorf("share %v: fired %v", share(k), rate)
		}
	}
	for b := range uint64(buckets) {
		for k := range shares {
			if strikes(b, share(k)) && !strikes(b, share(k+1)) {
				t.Fatalf("a stronger storm drops bucket %d's strike", b)
			}
		}
	}
}

// wallAt is the wall-clock instant a loop clock of pace reads loopMS at.
func wallAt(pace, loopMS uint64) time.Time { return atMS(loopMS * pace) }

// On no moving tier does a strike run across a slot's start, so a storm's
// strike never lights the next slot's weather.
func TestNoStrikeRunsIntoTheNextSlot(t *testing.T) {
	slot := func(at time.Time) uint64 { return clock.EpochMS(at) / WeatherCycleMS }
	for _, m := range clock.Motions {
		pace, ok := m.Pace()
		if !ok {
			continue
		}
		for bucket := range uint64(200_000) {
			start := strikeStart(bucket)
			last := wallAt(pace, start+strikeMS).Add(-time.Millisecond)
			if slot(wallAt(pace, start)) != slot(last) {
				t.Fatalf("%v bucket %d's strike runs into the next slot", m, bucket)
			}
		}
	}
}

// A slot's start is a bucket's start on every moving tier's loop clock: the
// compile-time check the reference makes.
func TestSlotsStartOnEveryTiersLightningBuckets(t *testing.T) {
	for _, m := range clock.Motions {
		pace, ok := m.Pace()
		if !ok {
			continue
		}
		if WeatherCycleMS%(clock.FullTickMS*pace) != 0 || (WeatherCycleMS/pace)%lightningPeriodMS != 0 {
			t.Errorf("%v: a slot does not start on a lightning bucket", m)
		}
	}
}

// On every moving tier a strike fires by the storm's share at its start, read
// on the wall clock its loop time plays at, and then runs whole. On Calm a
// bucket spans several of a transition's steps, so a step can fall mid-strike.
func TestEveryStrikeFiresByItsStartAndRunsWholeOnEveryTier(t *testing.T) {
	var phaseStarts []uint64
	for ms := uint64(0); ms < strikeMS; ms += strikePhaseMS {
		phaseStarts = append(phaseStarts, ms)
	}
	whole := make([]float32, len(phaseStarts))
	for i, ms := range phaseStarts {
		phase, _ := lightning.Phase(ms, 0)
		whole[i] = strike[phase].Level()
	}
	cutByALaterRead := 0
	for _, m := range clock.Motions {
		pace, ok := m.Pace()
		if !ok {
			continue
		}
		storm := func(loopMS uint64) float32 {
			return clockWeather(clock.EpochMS(wallAt(pace, loopMS))).Share(Lightning, Storm)
		}
		for bucket := range uint64(200_000) {
			start := strikeStart(bucket)
			fires := strikes(bucket, storm(start))
			for i, ms := range phaseStarts {
				got := flashLevelAt(m.Beat(wallAt(pace, start+ms)), ByClock())
				want := float32(0)
				if fires {
					want = whole[i]
				}
				if got != want {
					t.Fatalf("%v bucket %d phase %d: %v vs %v", m, bucket, i, got, want)
				}
			}
			if fires != strikes(bucket, storm(start+strikeMS-1)) {
				cutByALaterRead++
			}
		}
	}
	if cutByALaterRead == 0 {
		t.Error("no strike's eligibility changes mid-strike, so none tells a start read from a later one")
	}
}

// The local hour is the time's own location's, the instant the moon's and the
// weather's.
func TestTheLocalHourIsTheTimesLocationAndTheEpochIsTheInstant(t *testing.T) {
	instant := time.Date(2026, 6, 1, 2, 0, 0, 0, time.UTC)
	other := instant.In(time.FixedZone("", -7*3600))
	a, b := clockSky(instant), clockSky(other)
	if a.Weather() != b.Weather() || a.MoonPhase() != b.MoonPhase() || a.MoonWaxing() != b.MoonWaxing() {
		t.Error("the instant's sky differs by zone")
	}
	if a.Nightfall() != 1 || b.Nightfall() != 0 || a.Body().Kind != Moon || b.Body().Kind != Sun {
		t.Errorf("02:00 UTC is %v/%v, 19:00 at -7 is %v/%v", a.Body().Kind, a.Nightfall(), b.Body().Kind, b.Nightfall())
	}
}
