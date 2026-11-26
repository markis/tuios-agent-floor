package sky

import (
	"testing"

	"tuios-office/internal/scene/clock"
)

func TestTheClockPicksEveryWeatherWithinAWeek(t *testing.T) {
	const weekMS = 7 * 24 * 3_600_000
	start := uint64(1_700_000_000_000 / WeatherCycleMS)
	seen := map[Weather]bool{}
	for slot := start; slot < start+weekMS/WeatherCycleMS; slot++ {
		seen[slotWeather(slot)] = true
	}
	for _, w := range AllWeathers {
		if !seen[w] {
			t.Errorf("the clock never picked %v in a week of slots", w)
		}
	}
}

func TestWeatherNameRoundTripsForEveryVariant(t *testing.T) {
	for _, w := range AllWeathers {
		if got, ok := ParseWeather(w.Name()); !ok || got != w {
			t.Errorf("%v does not round-trip: %v %v", w, got, ok)
		}
	}
	if got, ok := ParseWeather("  SNOW "); !ok || got != Snow {
		t.Errorf("padded SNOW: %v %v", got, ok)
	}
	if _, ok := ParseWeather("drizzle"); ok {
		t.Error("drizzle parsed")
	}
}

// Clock is the clock's weather at every instant, and Forced holds its weather,
// pure, whatever the clock, through its transitions included.
func TestAPolicyPicksTheClockOrHoldsItsWeather(t *testing.T) {
	const strideMS = 7_000
	for s := uint64(0); s < 40*WeatherCycleMS; s += strideMS {
		ms := 1_700_000_000_000 + s
		if got := ByClock().weatherAtMS(ms); got != clockWeather(ms) {
			t.Fatalf("%d: %v vs %v", s, got, clockWeather(ms))
		}
		for _, w := range AllWeathers {
			if got := Forced(w).weatherAtMS(ms); got != Pure(w) {
				t.Fatalf("%d: forced %v gave %v", s, w, got)
			}
		}
	}
	if ByClock() != (Policy{}) {
		t.Error("the zero Policy is not the clock's")
	}
}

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

func TestRainMapsAudibleRainUnderItsPolicy(t *testing.T) {
	now := atMS(10_000_000)
	level := func(w Weather) float32 { return atWith(now, w).Rain() }
	if level(Storm) != 1.0 {
		t.Error("storm is not full rain")
	}
	if r := level(Rain); !(r > 0 && r < 1) {
		t.Errorf("rain sits strictly between clear and storm, got %v", r)
	}
	for _, quiet := range []Weather{Clear, Snow, Fog, Overcast, Windy, Smog} {
		if level(quiet) != 0 {
			t.Errorf("%v must be silent", quiet)
		}
	}
}

const holdMS = WeatherCycleMS - TransitionMS

// changes is every ordered pair of different weathers.
func changes() [][2]Weather {
	var out [][2]Weather
	for _, a := range AllWeathers {
		for _, b := range AllWeathers {
			if a != b {
				out = append(out, [2]Weather{a, b})
			}
		}
	}
	return out
}

// progress is progress through a transition, 0..1, in 1000 even steps.
func progress() []float32 {
	const samples = 1000
	out := make([]float32, samples)
	for k := range out {
		out[k] = float32(k) / samples
	}
	return out
}

// observedStage is element's (start, end) stage for from -> to, read off the
// incoming share: where it first leaves 0 and first reaches 1.
func observedStage(from, to Weather, e Element) stage {
	incoming := func(p float32) float32 { return Toward(from, to, p).Incoming(e) }
	var start float32
	for _, p := range progress() {
		if incoming(p) != 0 {
			break
		}
		start = p
	}
	end := float32(1)
	for _, p := range progress() {
		if incoming(p) >= 1 {
			end = p
			break
		}
	}
	return stage{start, end}
}

// Every slot opens on its own weather, pure, and so does every local hh:00 the
// committed media render at.
func TestEverySlotOpensOnItsOwnPureWeather(t *testing.T) {
	for slot := range uint64(10_000) {
		if got := clockWeather(slot * WeatherCycleMS); got != Pure(slotWeather(slot)) {
			t.Fatalf("slot %d: %v", slot, got)
		}
	}
	for day := range 40 {
		for h := range 24 {
			if ends := clockSky(onDay(day, h)).Weather().Ends(); ends[0] != ends[1] {
				t.Fatalf("day %d %d:00: %v", day, h, ends)
			}
		}
	}
}

// A slot holds its weather until its last TransitionMS, then runs toward the
// next slot's linearly in time, landing on its pure weather.
func TestASlotHoldsThenRunsIntoTheNextSlotsWeather(t *testing.T) {
	const slots, strideMS = 500, 997
	changed := 0
	for slot := range uint64(slots) {
		here, next := slotWeather(slot), slotWeather(slot+1)
		for into := uint64(0); into < WeatherCycleMS; into += strideMS {
			got := ByClock().weatherAtMS(slot*WeatherCycleMS + into)
			want := Pure(here)
			if into >= holdMS {
				want = Toward(here, next, float32(into-holdMS)/TransitionMS)
			}
			if got != want {
				t.Fatalf("slot %d +%dms: %v vs %v", slot, into, got, want)
			}
		}
		if here != next {
			changed++
		}
	}
	if changed == 0 {
		t.Errorf("no slot changed weather in %d", slots)
	}
}

// Every element's share of the incoming weather starts at 0, never falls, and
// reaches 1 by the transition's end, for every change.
func TestEveryShareRisesFromNothingToWhole(t *testing.T) {
	for _, c := range changes() {
		for _, e := range elements {
			incoming := func(p float32) float32 { return Toward(c[0], c[1], p).Incoming(e) }
			if incoming(0) != 0 {
				t.Errorf("%v -> %v %v does not start at 0", c[0], c[1], e)
			}
			if !(incoming(1) == 1 && incoming(1-1e-6) > 1-1e-3) {
				t.Errorf("%v -> %v %v does not land whole", c[0], c[1], e)
			}
			var prev float32
			for _, p := range progress() {
				now := incoming(p)
				if now < prev {
					t.Errorf("%v -> %v %v fell at %v", c[0], c[1], e, p)
				}
				prev = now
			}
		}
	}
}

func abs32(x float32) float32 { return max(x, -x) }

// Each element moves only inside its course's stage, mirrored when the course
// runs backward: still before it, whole after it.
func TestEachElementMovesOnlyInsideItsStage(t *testing.T) {
	const edge = 2e-3
	for _, c := range changes() {
		cs, backward := courseOf(c[0], c[1])
		for _, e := range elements {
			st := cs.stages().of(e)
			start, end := st[0], st[1]
			if backward {
				start, end = 1-end, 1-start
			}
			seen := observedStage(c[0], c[1], e)
			if abs32(seen[0]-start) > edge || abs32(seen[1]-end) > edge {
				t.Errorf("%v -> %v %v: moved over %v..%v, not %v..%v",
					c[0], c[1], e, seen[0], seen[1], start, end)
			}
		}
	}
}

// Rain gathers after the cloud and stops before the sky clears; a storm's rain
// heavies before its lightning and its lightning stops before its rain eases.
func TestTheElementsMoveInTheirWeathersOrder(t *testing.T) {
	before := func(from, to Weather, first, then Element) {
		firstEnd := observedStage(from, to, first)[1]
		thenStart := observedStage(from, to, then)[0]
		if firstEnd > thenStart {
			t.Errorf("%v -> %v: %v ends at %v, %v starts at %v", from, to, first, firstEnd, then, thenStart)
		}
	}
	before(Clear, Rain, Cloud, Precipitation)
	before(Rain, Clear, Precipitation, Cloud)
	before(Rain, Storm, Precipitation, Lightning)
	before(Storm, Rain, Lightning, Precipitation)
	rainStart := observedStage(Clear, Storm, Precipitation)[0]
	lightningStart := observedStage(Clear, Storm, Lightning)[0]
	if rainStart >= lightningStart {
		t.Error("a storm's lightning does not come last")
	}
}

// What falls settles fallSettle from either end of every change.
func TestPrecipitationSettlesClearOfTheSlotBoundary(t *testing.T) {
	for _, c := range changes() {
		seen := observedStage(c[0], c[1], Precipitation)
		if seen[0] < fallSettle-1e-3 || seen[1] > 1-fallSettle+1e-3 {
			t.Errorf("%v -> %v: %v..%v", c[0], c[1], seen[0], seen[1])
		}
	}
}

// Mid-change, each parameter the sky hands on is its two presets' lerp by its
// element's share, and at either end one preset's.
func TestAChangeLerpsTheSkysParametersBetweenThePresets(t *testing.T) {
	type param struct {
		name    string
		element Element
		handed  func(Sky) float32
		preset  func(Weather) float32
	}
	params := []param{
		{"direct", Cloud, func(s Sky) float32 { return s.Transmission().Direct }, func(w Weather) float32 { return TransmissionOf(w).Direct }},
		{"diffuse", Cloud, func(s Sky) float32 { return s.Transmission().Diffuse }, func(w Weather) float32 { return TransmissionOf(w).Diffuse }},
		{"disc", Cloud, func(s Sky) float32 { return s.Transmission().Disc }, func(w Weather) float32 { return TransmissionOf(w).Disc }},
		{"rain", Precipitation, Sky.Rain, rainLevel},
		{"city bounce", Cloud, func(s Sky) float32 { return s.Light().Exterior - s.Light().Interior }, cityBounce},
	}
	const samples = 24
	here, next := Clear, Storm
	skyIn := func(slot, ms uint64) Sky { return clockSky(atMS(slot*WeatherCycleMS + ms)) }
	// At full night the glass's light is the room's plus the whole city bounce.
	var slot uint64
	for ; ; slot++ {
		night := func(ms uint64) bool { return skyIn(slot, ms).Nightfall() == 1.0 }
		if slotWeather(slot) == here && slotWeather(slot+1) == next && night(0) && night(WeatherCycleMS) {
			break
		}
		if slot > 100_000 {
			t.Fatal("no night slot a storm comes in on")
		}
	}
	sky := func(ms uint64) Sky { return skyIn(slot, ms) }
	near := func(got, want float32) bool { return abs32(got-want) < 1e-6 }
	for _, p := range params {
		if !near(p.handed(sky(0)), p.preset(here)) {
			t.Errorf("%s does not open on %v's", p.name, here)
		}
		if !near(p.handed(sky(WeatherCycleMS)), p.preset(next)) {
			t.Errorf("%s does not land on %v's", p.name, next)
		}
		for k := range uint64(samples) {
			s := sky(holdMS + k*TransitionMS/samples)
			share := s.Weather().Share(p.element, next)
			want := p.preset(here) + (p.preset(next)-p.preset(here))*share
			if !near(p.handed(s), want) {
				t.Errorf("%s at sample %d: %v vs %v", p.name, k, p.handed(s), want)
			}
		}
	}
}

// The weather, transitions included, keeps the wall clock on every tier: only
// the loops slow or rest.
func TestTheWeatherKeepsRealTimeOnEveryTier(t *testing.T) {
	for ms := uint64(0); ms < 24*3_600_000; ms += 97_000 {
		now := atMS(1_700_000_000_000 + ms)
		weather := func(m clock.Motion) WeatherMix { return At(m.Timing(now), ByClock()).Weather() }
		if weather(clock.Calm) != weather(clock.Full) || weather(clock.Still) != weather(clock.Full) {
			t.Fatalf("%dms", ms)
		}
	}
}
