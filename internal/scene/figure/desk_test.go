package figure

import (
	"math"
	"reflect"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// What the token meter counts by, written out.
const (
	firstTier = 250_000
	bigSpend  = 25_000
	fallMS    = 550
)

// Ports of S/token_meter.rs.

func TestTierLadderBoundariesDeriveFromTheConsts(t *testing.T) {
	const second, third = firstTier * 8, firstTier * 8 * 8
	for tokens, want := range map[uint64]int{
		0: 0, 1: 0, firstTier - 1: 0, firstTier: 1, second - 1: 1, second: 2, third - 1: 2, third: 3, third * 8: 3, third * 64: 3,
		math.MaxInt64: 3, 1 << 63: 3, math.MaxUint64: 3,
	} {
		if got := tokenTier(tokens); got != want {
			t.Errorf("%d tokens are tier %d, want %d", tokens, got, want)
		}
	}
}

func spent(delta uint64, at time.Time) *agent.Slot {
	s := atDesk(idOf("ses_t"), 0, agent.IdleActivity())
	s.LastUsage = &agent.UsageObservation{Delta: delta, SeenAt: at}
	return s
}

// fallen is how far the sheet of s has fallen; -1 for none in the air.
func fallen(s *agent.Slot, m clock.Motion, now time.Time) int {
	if d := sheetFall(s, m, now); d != nil {
		return *d
	}
	return -1
}

func TestSheetFallsOnlyForABigFreshReadingWithinTheWindow(t *testing.T) {
	t0 := time.Unix(1_000_000, 0)
	s := spent(bigSpend, t0)
	early, late := fallen(s, clock.Full, t0), fallen(s, clock.Full, t0.Add((fallMS-1)*time.Millisecond))
	if early < 0 || early >= late || late > 6 {
		t.Errorf("it falls from %d to %d", early, late)
	}
	none := spent(bigSpend, t0)
	none.LastUsage = nil
	for name, got := range map[string]int{
		"landed":                 fallen(s, clock.Full, t0.Add(fallMS*time.Millisecond)),
		"too small":              fallen(spent(bigSpend-1, t0), clock.Full, t0),
		"no reading":             fallen(none, clock.Full, t0),
		"a clock set back":       fallen(s, clock.Full, t0.Add(-time.Second)),
		"a clock set back a bit": fallen(s, clock.Full, t0.Add(-1)),
		"still":                  fallen(s, clock.Still, t0),
		"still, midway":          fallen(s, clock.Still, t0.Add(300*time.Millisecond)),
		"a reading of no time":   fallen(spent(bigSpend, time.Time{}), clock.Full, t0),
		"hours ago":              fallen(s, clock.Full, t0.Add(10*time.Hour)),
	} {
		if got != -1 {
			t.Errorf("%s: a sheet has fallen %d", name, got)
		}
	}
}

// Six rows, falling ever faster, in whole numbers: 6*ms*ms/550^2. A sheet keeps
// its pace when the loops are calm.
func TestASheetFallsAsTheReferenceHasIt(t *testing.T) {
	s := spent(math.MaxUint64, rigNow)
	firsts := map[int]int{}
	for ms := range fallMS {
		got := fallen(s, clock.Full, rigNow.Add(time.Duration(ms)*time.Millisecond))
		if want := 6 * ms * ms / 302_500; got != want {
			t.Errorf("at %d ms it has fallen %d, want %d", ms, got, want)
		}
		if calm := fallen(s, clock.Calm, rigNow.Add(time.Duration(ms)*time.Millisecond)); calm != got {
			t.Errorf("at %d ms it has fallen %d when calm, want %d", ms, calm, got)
		}
		if part := fallen(s, clock.Full, rigNow.Add(time.Duration(ms)*time.Millisecond+999_999)); part != got {
			t.Errorf("a part of the %dth ms counts", ms)
		}
		if _, ok := firsts[got]; !ok {
			firsts[got] = ms
		}
	}
	if want := map[int]int{0: 0, 1: 225, 2: 318, 3: 389, 4: 450, 5: 503}; !reflect.DeepEqual(firsts, want) {
		t.Errorf("it reaches its rows at %v, want %v", firsts, want)
	}
}

// Port of S/sim/mod.rs.

// The beat counts from the epoch, so its phase outgrows a u16.
func TestTheScanlineKeepsSteppingPastAU16Phase(t *testing.T) {
	col := func(step uint64) int { return scanlineColumn(officeRoom(), 0, clock.BeatAtMS(step*125+1)) }
	if got, want := col(math.MaxUint16+1), (col(math.MaxUint16)+1)%6; got != want {
		t.Errorf("column %d, want %d", got, want)
	}
	at := clock.BeatAtMS(7 * 125)
	if got, want := scanlineColumn(officeRoom(), 3, at), (scanlineColumn(officeRoom(), 0, at)+3)%6; got != want {
		t.Errorf("column %d, want %d: each desk a column on from its west neighbor's", got, want)
	}
	for _, ms := range []uint64{0, 124, 125, 749, 750, 1_700_000_000_000, math.MaxUint64} {
		for x := range 400 {
			if got, want := scanlineColumn(officeRoom(), x, clock.BeatAtMS(ms)), int((ms/125%6+uint64(x)%6)%6); got != want {
				t.Fatalf("desk %d at %d ms: column %d, want %d", x, ms, got, want)
			}
		}
	}
	if got := scanlineColumn(officeRoom(), 17, clock.Still.Beat(rigNow)); got != 5 {
		t.Errorf("at rest it is on column %d, want 17 %% 6", got)
	}
}

// Ports of S/pixel_painter/tests.rs.

// A seated occupant's tool lights a screen, on a north-facing desk only.
func TestADeskScreenGlowsOnlyForASeatedToolUserFacingNorth(t *testing.T) {
	id := idOf("/t.jsonl")
	editing := agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit})
	for _, th := range worldtest.Variants() {
		for _, c := range []struct {
			name   string
			state  agent.Activity
			facing art.Facing
			want   *pix.RGB
		}{
			{"an edit", editing, art.North, &th.ToolGlow.Edit},
			{"a search", agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolSearch}), art.North, &th.ToolGlow.Grep},
			{"an open turn", agent.RunningActivity(nil), art.North, &th.ToolGlow.Default},
			// its monitor's back is toward us
			{"facing us", editing, art.South, nil},
			{"facing east", editing, art.East, nil},
			{"facing west", editing, art.West, nil},
			{"idle", agent.IdleActivity(), art.North, nil},
			{"waiting", agent.RequiresActionActivity(nil), art.North, nil},
		} {
			slot := atDesk(id, 0, c.state)
			in := inputOf(t, oneDesk(layout.Point{X: 40, Y: 30}, c.facing, bareOffice), rigNow, clock.Full, slot)
			in.Theme = th
			if got := Desks(in)[0].Screen; !agent.EqPtr(got, c.want) {
				t.Errorf("%s, %s: the screen glows %v, want %v", th.Name, c.name, got, c.want)
			}
			slot.ExitingAt = new(rigNow)
			if got := Desks(in)[0].Screen; got != nil {
				t.Errorf("%s, %s: it glows %v for one who has left", th.Name, c.name, *got)
			}
		}
	}
	in := inputOf(t, oneDesk(layout.Point{X: 40, Y: 30}, art.North, bareOffice), rigNow, clock.Full)
	if got := Desks(in)[0].Screen; got != nil {
		t.Errorf("it glows %v for nobody", *got)
	}
}

// Its cups come with walks.
func TestSimStepDecidesEachDesksPropsFromItsOccupant(t *testing.T) {
	s := officeOf(t)
	for _, m := range clock.Motions {
		for desk := range s.HomeDesks {
			slot := atDesk(idOf("/p/sim-seam.jsonl"), desk, agent.IdleActivity())
			slot.TokensUsed, slot.LastUsage = firstTier, &agent.UsageObservation{Delta: bigSpend, SeenAt: rigNow}
			in := inputOf(t, s, rigNow, m, slot)
			fresh, late := Desks(in), Desks(in.at(rigNow.Add(2*time.Minute)))
			if len(fresh) != len(s.HomeDesks) {
				t.Fatalf("%d desks, want %d", len(fresh), len(s.HomeDesks))
			}
			for i, got := range fresh {
				want := DeskProps{Scanline: int((in.Beat.MS()/125 + uint64(s.HomeDesks[i].At.X)) % 6)}
				if i == desk {
					want.Tier, want.Papers = 1, got.Papers
					if m != clock.Still {
						// a big reading drops a sheet, where it takes time to fall
						want.Sheet = new(0)
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%v: desk %d of %d shows %+v, want %+v", m, i, desk, got, want)
				}
			}
			if late[desk].Sheet != nil || late[desk].Tier != 1 {
				t.Errorf("%v: it has landed and is %v, tier %d", m, late[desk].Sheet, late[desk].Tier)
			}
		}
	}
}

// The occupant is the first in id order who has the desk and stays.
func TestADesksOccupantIsTheFirstWhoStays(t *testing.T) {
	s := officeOf(t)
	north := facingDesk(t, s, art.North)
	leaving, first, second, elsewhere := atDesk(1, north, agent.RunningActivity(nil)), atDesk(2, north, agent.RunningActivity(nil)),
		atDesk(3, north, agent.RunningActivity(nil)), atDesk(0, north+1, agent.IdleActivity())
	leaving.ExitingAt, leaving.TokensUsed = new(rigNow), firstTier*64
	first.TokensUsed, second.TokensUsed = firstTier, firstTier*8
	in := inputOf(t, s, rigNow, clock.Full, second, leaving, first, elsewhere)
	at := func() DeskProps { return Desks(in)[north] }
	if got := at(); got.Tier != 1 || got.Screen == nil {
		t.Errorf("%+v", got)
	}
	first.ExitingAt = new(rigNow)
	if got := at(); got.Tier != 2 || got.Screen == nil {
		t.Errorf("%+v", got)
	}
	second.ExitingAt = new(rigNow)
	if got := at(); !reflect.DeepEqual(got, DeskProps{Scanline: got.Scanline}) {
		t.Errorf("they have all left and it shows %+v", got)
	}
}

// Ports of S/pixel_painter/drawable.rs, of what stands where: nothing is painted.

// A frame per tier, two rows a tier and three wide, the full tower a column wider
// for its teeter.
func TestThe1xTokenArtIsTheClassicsStack(t *testing.T) {
	pack := bundled(t)
	tower := pack.Piece(art.TokenTower).Frames()
	if len(tower) != 3 {
		t.Fatalf("%d tiers", len(tower))
	}
	for i, f := range tower {
		tier := i + 1
		if f.W() != 4 || f.H() != 2*tier {
			t.Errorf("tier %d is %dx%d", tier, f.W(), f.H())
		}
		for y := range f.H() {
			west := 0
			if tier == 3 && y == 0 {
				west = 1
			}
			for x := range f.W() {
				if px, _ := f.Get(x, y); px.Opaque != (x >= west && x < west+3) {
					t.Errorf("tier %d at (%d, %d): opaque %v", tier, x, y, px.Opaque)
				}
			}
		}
	}
	if f := pack.Piece(art.TokenSheet).FrameAt(0); f.W() != 3 || f.H() != 1 {
		t.Errorf("a sheet is %dx%d", f.W(), f.H())
	}
}

// papersAt is what stands on the desk at p facing f whose occupant has spent
// tokens, and delta of them ms ago.
func papersAt(t *testing.T, p layout.Point, f art.Facing, tokens, delta uint64, ms int) []Prop {
	t.Helper()
	slot := atDesk(1, 0, agent.IdleActivity())
	slot.TokensUsed = tokens
	slot.LastUsage = &agent.UsageObservation{Delta: delta, SeenAt: rigNow.Add(-time.Duration(ms) * time.Millisecond)}
	return Desks(inputOf(t, oneDesk(p, f, bareOffice), rigNow, clock.Full, slot))[0].Papers
}

// Nor has a desk of tier 0 a sheet in mid-fall: a big early reading can clear the
// sheet's minimum before the usage reaches the first tier.
func TestTierZeroDeskPaintsNoPaper(t *testing.T) {
	for _, f := range facings {
		for _, delta := range []uint64{0, bigSpend} {
			if got := papersAt(t, layout.Point{X: 40, Y: 30}, f, firstTier-1, delta, 320); got != nil {
				t.Errorf("facing %d: %+v", f, got)
			}
		}
	}
}

// The tower's foot is on the row the desk's mark names, whatever its tier, at the
// mark's column or, mirrored, up to it.
func TestTokenStackGrowsTwoPxPerTierWithAT3Teeter(t *testing.T) {
	for tier, tokens := range []uint64{0, firstTier, firstTier * 8, firstTier * 64} {
		if tier == 0 {
			continue
		}
		for _, c := range []struct {
			facing   art.Facing
			x        int
			mirrored bool
		}{{art.South, 51, false}, {art.East, 51, false}, {art.West, 51, false}, {art.North, 39, true}} {
			got := papersAt(t, layout.Point{X: 40, Y: 30}, c.facing, tokens, 0, 0)
			want := []Prop{{Piece: art.TokenTower, Frame: tier - 1, At: layout.Point{X: c.x, Y: 34 - 2*tier}, Mirrored: c.mirrored}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("tier %d, facing %d: %+v, want %+v", tier, c.facing, got, want)
			}
		}
	}
}

// The sheet falls onto the tower from six rows over its top, as wide as the tower
// and mirrored with it.
func TestFallingSheetPaintsAboveTheStackAndLandsSilently(t *testing.T) {
	for tier, tokens := range []uint64{0, firstTier, firstTier * 8, firstTier * 64} {
		if tier == 0 {
			continue
		}
		for _, c := range []struct {
			facing       art.Facing
			tower, sheet int
			mirrored     bool
		}{{art.South, 51, 51, false}, {art.North, 39, 40, true}} {
			for ms, fell := range map[int]int{0: 0, 224: 0, 225: 1, 318: 2, 389: 3, 450: 4, 503: 5, 549: 5} {
				got := papersAt(t, layout.Point{X: 40, Y: 30}, c.facing, tokens, bigSpend, ms)
				top := 34 - 2*tier
				want := []Prop{
					{Piece: art.TokenTower, Frame: tier - 1, At: layout.Point{X: c.tower, Y: top}, Mirrored: c.mirrored},
					{Piece: art.TokenSheet, At: layout.Point{X: c.sheet, Y: top - (6 - fell)}, Mirrored: c.mirrored},
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("tier %d, facing %d, %d ms: %+v, want %+v", tier, c.facing, ms, got, want)
				}
			}
			if got := papersAt(t, layout.Point{X: 40, Y: 30}, c.facing, tokens, bigSpend, fallMS); len(got) != 1 {
				t.Errorf("tier %d, facing %d: a landed sheet lingers: %+v", tier, c.facing, got)
			}
		}
	}
	// at its full fall it is gone, though no clock shows it so
	full := papers(bundled(t), layout.HomeDesk{At: layout.Point{X: 40, Y: 30}, Facing: art.South}, 1, new(6))
	if len(full) != 1 {
		t.Errorf("a landed sheet lingers: %+v", full)
	}
	if past := papers(bundled(t), layout.HomeDesk{At: layout.Point{X: 40, Y: 30}, Facing: art.South}, 1, new(7)); len(past) != 1 {
		t.Errorf("a sheet under its tower's top: %+v", past)
	}
}

// What would stand off the canvas is not drawn: a sheet above its top, a tower
// above it, and one west of it, with the sheet it would have caught.
func TestASheetAboveTheCanvasIsNotDrawn(t *testing.T) {
	// the art of a desk on the canvas's first rows is held to its top
	for y, towerTop := range map[int]int{0: 3, 1: 3, 2: 4, 3: 5, 5: 7} {
		// tier 1, foot at max(y-1, 0)+5
		for ms, fell := range map[int]int{0: 0, 225: 1, 318: 2, 389: 3, 450: 4, 503: 5} {
			got := papersAt(t, layout.Point{X: 40, Y: y}, art.South, firstTier, bigSpend, ms)
			want := []Prop{{Piece: art.TokenTower, At: layout.Point{X: 51, Y: towerTop}}}
			if sheet := towerTop - (6 - fell); sheet >= 0 {
				want = append(want, Prop{Piece: art.TokenSheet, At: layout.Point{X: 51, Y: sheet}})
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("desk row %d, %d ms: %+v, want %+v", y, ms, got, want)
			}
		}
	}
	if got := papersAt(t, layout.Point{X: 40}, art.South, firstTier*64, bigSpend, 0); got != nil {
		t.Errorf("a full tower of six rows on five: %+v", got)
	}
	if got := papersAt(t, layout.Point{Y: 30}, art.North, firstTier, bigSpend, 0); got != nil {
		t.Errorf("a tower a column west of the canvas: %+v", got)
	}
	if got := papersAt(t, layout.Point{X: 1, Y: 30}, art.North, firstTier, 0, 0); len(got) != 1 || got[0].At.X != 0 {
		t.Errorf("a tower on the canvas's first column: %+v", got)
	}
}

// Ports of S/pack/mod.rs.

// Every back-turned desk a layout places leaves its mirrored tower the room.
func TestEveryBackTurnedDeskHasRoomForItsTeeter(t *testing.T) {
	pack := bundled(t)
	desks := 0
	for _, size := range [][2]int{{60, 40}, {100, 60}, {160, 96}, {240, 144}, {400, 240}} {
		for floor := range 4 {
			s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(size[0], size[1]), nil, layout.FloorSeed(floor))
			if !ok {
				continue
			}
			for _, d := range s.HomeDesks {
				if d.Facing != art.North {
					continue
				}
				desks++
				got := papers(pack, d, 3, nil)
				if len(got) != 1 || !got[0].Mirrored || got[0].At.X != d.At.X-1 {
					t.Errorf("%v floor %d: the desk at %v shows %+v", size, floor, d.At, got)
				}
			}
		}
	}
	if desks == 0 {
		t.Error("the sample must place back-turned desks")
	}
}

// A desk's front is its own art, cut down, so that a desk with nothing before it
// looks as it always did.
func TestADeskFrontIsItsDeskCutDown(t *testing.T) {
	pack := bundled(t)
	desk, front := pack.Piece(art.Desk).FrameAt(0), pack.Piece(art.DeskFront).FrameAt(0)
	if front.W() != desk.W() || front.H() != desk.H() {
		t.Fatalf("the front is %dx%d, its desk %dx%d", front.W(), front.H(), desk.W(), desk.H())
	}
	drawn := 0
	for i, px := range front.Cells() {
		if !px.Opaque {
			continue
		}
		drawn++
		if px != desk.Cells()[i] {
			t.Errorf("pixel %d of the front is %v, its desk's %v", i, px, desk.Cells()[i])
		}
	}
	if drawn == 0 {
		t.Error("the front draws nothing")
	}
}

func TestTheDeskPropsDrawTheKeysTheThemeRecolors(t *testing.T) {
	pack, f := bundled(t), officeFurniture()
	for p, keys := range map[art.Piece][]rune{
		art.DeskCup: {f.CupKey, f.CupShadeKey}, art.TokenTower: {f.PaperKey, f.PaperShadeKey}, art.TokenSheet: {f.PaperKey},
	} {
		for _, key := range keys {
			for i := range pack.Piece(p).Frames() {
				if !recolors(pack.Piece(p), i, key) {
					t.Errorf("%s frame %d draws nothing in %q", p.Name(), i, key)
				}
			}
		}
	}
}

// Every tier shows on each facing of an office that is laid out, and no desk's
// papers are another's.
func TestEveryDesksPapersAreItsOccupants(t *testing.T) {
	s := officeOf(t)
	tiers := []uint64{0, firstTier, firstTier * 8, firstTier * 64}
	slots := everyDesk(s, agent.IdleActivity())
	for i, sl := range slots {
		sl.TokensUsed = tiers[i%4]
	}
	in := inputOf(t, s, rigNow, clock.Full, slots...)
	for i, d := range Desks(in) {
		if d.Tier != i%4 || d.Sheet != nil {
			t.Errorf("desk %d: %+v", i, d)
		}
		if want := papers(in.Pack, s.HomeDesks[i], i%4, nil); !reflect.DeepEqual(d.Papers, want) || (len(want) == 1) != (i%4 > 0) {
			t.Errorf("desk %d: %+v, want %+v", i, d.Papers, want)
		}
	}
}
