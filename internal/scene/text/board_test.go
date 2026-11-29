package text

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// paintFrameMS is a frame of the terminal's 30 a second, in whole ms.
const paintFrameMS = 1000 / 30

func counts(running, requiresAction, idle int) tally.Counts {
	return tally.Counts{Running: running, RequiresAction: requiresAction, Idle: idle, Total: running + requiresAction + idle}
}

func textOf(segs []Segment) string {
	var b strings.Builder
	for _, s := range segs {
		b.WriteString(s.Glyphs())
	}
	return b.String()
}

func moodText(c tally.Counts) string { return textOf(boardMoodSegments(c, true, officeBoardW())) }

// spansText is what a terminal writes of spans.
func spansText(spans []Span) string {
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Glyphs())
	}
	return b.String()
}

func personaOf(t *testing.T, c tally.Counts) []Segment {
	t.Helper()
	segs, ok := boardPersonaSegments(tally.MoodOf(c), 0, true, officeBoardW())
	if !ok {
		t.Fatalf("%+v has no persona line", c)
	}
	return segs
}

// rollMS is how long the roll between c's tally and its first persona line takes.
func rollMS(t *testing.T, c tally.Counts) uint64 {
	t.Helper()
	tallyChars := utf8.RuneCountInString(textOf(boardMoodSegments(c, true, officeBoardW())))
	personaChars := utf8.RuneCountInString(textOf(personaOf(t, c)))
	return flapRollMS(max(tallyChars, personaChars))
}

// epochBeat is Full's beat at ms past the epoch.
func epochBeat(ms uint64) clock.Beat { return clock.Full.Beat(time.UnixMilli(int64(ms))) }

// Every face L2 can show (tally, persona, each drum glyph mid-roll) is one cell per
// char inside the sign's interior, or a roll shoves the row.
func TestEveryL2FaceIsOneCellPerChar(t *testing.T) {
	const aMinuteMS = 60_000
	for _, c := range []tally.Counts{counts(0, 0, 0), counts(0, 0, 3), counts(4, 0, 6), counts(4, 2, 6), counts(1, 1, 0)} {
		for ms := uint64(0); ms < aMinuteMS; ms += paintFrameMS {
			b := BuildBoard(c, 0, Place{}, "", epochBeat(ms), officeBoardW())
			l2 := textOf(b.Mood)
			n := Cells(l2)
			if n != utf8.RuneCountInString(l2) || n > officeBoardW() {
				t.Fatalf("%q at %d ms takes %d cells", l2, ms, n)
			}
		}
	}
}

// The brand is ours and carries no version, so a release changes no still.
func TestTheBrandCarriesNoVersionSoAReleaseCannotDriftCommittedMedia(t *testing.T) {
	if BoardBrand != "tuios-agent-floor" {
		t.Errorf("the brand is %q", BoardBrand)
	}
	if strings.ContainsFunc(BoardBrand, unicode.IsDigit) {
		t.Errorf("the brand %q carries a number", BoardBrand)
	}
	b := BuildBoard(counts(1, 0, 0), 0, Place{}, "", epochBeat(0), officeBoardW())
	if b.Brand.Text != BoardBrand || b.Brand.Tone != ToneBrand {
		t.Errorf("the brand reads %+v", b.Brand)
	}
}

func TestL2HoldsTheTallyThenThePersonaAndRollsOnlyBetweenThem(t *testing.T) {
	c := counts(4, 2, 6)
	mood := tally.MoodOf(c)
	// Each face as ms shows its requires-action lamp, which blinks underneath.
	tallyAt := func(ms uint64) []Segment { return boardMoodSegments(c, lampLit(ms), officeBoardW()) }
	personaAt := func(ms uint64) []Segment {
		segs, _ := boardPersonaSegments(mood, 0, lampLit(ms), officeBoardW())
		return segs
	}
	at := func(ms uint64) []Segment { return boardMoodAt(c, ms, officeBoardW()) }
	if slices.Equal(tallyAt(0), personaAt(0)) {
		t.Fatal("premise: the two faces differ")
	}
	rollStarts := flapHalfMS - rollMS(t, c)
	for _, tc := range []struct {
		name string
		ms   uint64
		want []Segment
		same bool
	}{
		{"an even half opens on the settled tally", 0, tallyAt(0), true},
		{"held until the roll", rollStarts - 1, tallyAt(rollStarts - 1), true},
		{"rolling", rollStarts + flapTickMS, tallyAt(rollStarts + flapTickMS), false},
		{"last column still rolling", flapHalfMS - 1, personaAt(flapHalfMS - 1), false},
		{"the roll ends on the hand-over", flapHalfMS, personaAt(flapHalfMS), true},
		{"held until the roll back", flapHalfMS + rollStarts - 1, personaAt(flapHalfMS + rollStarts - 1), true},
		{"last column still rolling back", 2*flapHalfMS - 1, tallyAt(2*flapHalfMS - 1), false},
		{"the next pair opens settled", 2 * flapHalfMS, tallyAt(2 * flapHalfMS), true},
	} {
		if got := at(tc.ms); slices.Equal(got, tc.want) != tc.same {
			t.Errorf("%s (%d ms): %q against %q", tc.name, tc.ms, textOf(got), textOf(tc.want))
		}
	}
}

func TestThePersonaPoolRotatesOncePerPairOfHalves(t *testing.T) {
	c := counts(4, 0, 6)
	shownIn := func(pair uint64) []Segment { return boardMoodAt(c, (2*pair+1)*flapHalfMS, officeBoardW()) }
	for pair := range uint64(2) {
		want, _ := boardPersonaSegments(tally.MoodOf(c), pair, true, officeBoardW())
		if got := shownIn(pair); !slices.Equal(got, want) {
			t.Errorf("pair %d shows %q, want %q", pair, textOf(got), textOf(want))
		}
	}
	if slices.Equal(shownIn(0), shownIn(1)) {
		t.Error("the pool did not rotate")
	}
}

func TestARollSettlesLeftToRightInDimAndNeverOutgrowsThePanel(t *testing.T) {
	c := counts(4, 2, 6)
	persona := []rune(textOf(personaOf(t, c)))
	mid := flapHalfMS - rollMS(t, c)/2
	type cell struct {
		ch   rune
		tone Tone
	}
	var cells []cell
	for _, s := range boardMoodAt(c, mid, officeBoardW()) {
		for _, ch := range s.Glyphs() {
			cells = append(cells, cell{ch, s.Tone})
		}
	}
	settled := 0
	for settled < len(persona) && settled < len(cells) && persona[settled] == cells[settled].ch {
		settled++
	}
	if settled == 0 || settled >= len(persona) {
		t.Fatalf("mid-roll the left has landed and the right has not: %d", settled)
	}
	first := cells[settled]
	if first.tone != ToneDim {
		t.Errorf("a rolling flap is in tone %d", first.tone)
	}
	if !strings.ContainsRune(flapDrum, first.ch) {
		t.Errorf("a rolling flap shows %q, not a drum glyph", first.ch)
	}
	for ms := uint64(0); ms < 2*flapHalfMS; ms += flapTickMS / 2 {
		if w := utf8.RuneCountInString(textOf(boardMoodAt(c, ms, officeBoardW()))); w > officeBoardW() {
			t.Errorf("%d cols at %d ms", w, ms)
		}
	}
}

func TestTheLastFlipBeforeALetterLandsIsItsDrumPredecessor(t *testing.T) {
	c := counts(0, 0, 3)
	persona := []rune(textOf(personaOf(t, c)))
	col := slices.IndexFunc(persona, func(r rune) bool { return r < utf8.RuneSelf && unicode.IsLetter(r) })
	if col < 0 {
		t.Fatal("a persona line has a letter")
	}
	target := persona[col]
	justBefore := flapHalfMS - rollMS(t, c) + flapSettleMS(uint64(col)) - 1
	got := []rune(textOf(boardMoodAt(c, justBefore, officeBoardW())))
	if col >= len(got) {
		t.Fatalf("column %d is missing mid-roll: %q", col, string(got))
	}
	home := strings.IndexRune(flapDrum, unicode.ToUpper(target))
	if home < 0 {
		t.Fatalf("%q is not on the drum", target)
	}
	predecessor := rune(flapDrum[(home+len(flapDrum)-1)%len(flapDrum)])
	if got[col] != predecessor {
		t.Errorf("%q lands after %q, not %q", target, predecessor, got[col])
	}
}

func TestAColumnBlankOnBothSidesStaysBlankThroughTheRoll(t *testing.T) {
	c := counts(4, 2, 6)
	tallyText, persona := []rune(moodText(c)), []rune(textOf(personaOf(t, c)))
	cellAt := func(text []rune, col int) rune {
		if col < len(text) {
			return text[col]
		}
		return ' '
	}
	cols := max(len(tallyText), len(persona))
	// Not the last column: a roll's trailing blanks are trimmed, which would pass
	// this vacuously.
	col := -1
	for i := range cols - 1 {
		if cellAt(tallyText, i) == ' ' && cellAt(persona, i) == ' ' {
			col = i
			break
		}
	}
	if col < 0 {
		t.Fatal("the fixture pair shares an interior blank column")
	}
	whileItWouldRoll := flapHalfMS - rollMS(t, c) + flapSettleMS(uint64(col))/2
	if got := []rune(textOf(boardMoodAt(c, whileItWouldRoll, officeBoardW()))); col >= len(got) || got[col] != ' ' {
		t.Errorf("column %d of %q is not blank", col, string(got))
	}
}

func TestAPersonaLineFitsThePanelOrIsWithheld(t *testing.T) {
	for _, n := range []int{1, 2, 999, math.MaxInt} {
		for _, mood := range []tally.Mood{{Kind: tally.MoodAlert, Agents: n}, {Kind: tally.MoodRunning, Agents: n}, {Kind: tally.MoodCalm}} {
			for pick := range uint64(8) {
				segs, ok := boardPersonaSegments(mood, pick, true, officeBoardW())
				if !ok {
					continue
				}
				if line := textOf(segs); utf8.RuneCountInString(line) > officeBoardW() {
					t.Errorf("%+v/%d: %q", mood, pick, line)
				}
			}
		}
	}
	if _, ok := boardPersonaSegments(tally.Mood{Kind: tally.MoodRunning, Agents: 999}, 1, true, officeBoardW()); !ok {
		t.Error("999 brains running is withheld")
	}
	if segs, ok := boardPersonaSegments(tally.Mood{Kind: tally.MoodAlert, Agents: math.MaxInt}, 0, true, officeBoardW()); ok {
		t.Errorf("an absurd count is clipped, not withheld: %q", textOf(segs))
	}
}

func TestAnOfficeWithoutAPersonaNeverLeavesTheTally(t *testing.T) {
	absurd := tally.Counts{RequiresAction: math.MaxInt, Total: math.MaxInt}
	for _, c := range []tally.Counts{{}, absurd} {
		for ms := uint64(0); ms < 2*flapHalfMS; ms += flapTickMS {
			if got, want := boardMoodAt(c, ms, officeBoardW()), boardMoodSegments(c, lampLit(ms), officeBoardW()); !slices.Equal(got, want) {
				t.Errorf("%+v at %d ms: %q, want %q", c, ms, textOf(got), textOf(want))
			}
		}
	}
}

func TestACountedPersonaLineReadsGlyphCountText(t *testing.T) {
	for _, tc := range []struct {
		mood tally.Mood
		pick uint64
		want string
	}{
		{tally.Mood{Kind: tally.MoodAlert, Agents: 3}, 0, "▲ 3 agents need you!"},
		{tally.Mood{Kind: tally.MoodRunning, Agents: 12}, 1, "● 12 brains running"},
	} {
		segs, ok := boardPersonaSegments(tc.mood, tc.pick, true, officeBoardW())
		if got := textOf(segs); !ok || got != tc.want {
			t.Errorf("%+v/%d: %q, want %q", tc.mood, tc.pick, got, tc.want)
		}
	}
}

func TestOneAgentIsNeverPluralised(t *testing.T) {
	for pick := range uint64(8) {
		for _, mood := range []tally.Mood{{Kind: tally.MoodAlert, Agents: 1}, {Kind: tally.MoodRunning, Agents: 1}} {
			segs, ok := boardPersonaSegments(mood, pick, true, officeBoardW())
			if line := textOf(segs); !ok || strings.Contains(line, "1 ") {
				t.Errorf("%+v/%d: %q", mood, pick, line)
			}
		}
	}
}

// The second assertion of no_committed_frame_catches_l2_mid_roll; the first reads
// the reference's media manifest, which this repository has none of.
func TestAFrameOnTheHourGridShowsTheTally(t *testing.T) {
	got, want := boardMoodAt(counts(4, 2, 6), 0, officeBoardW()), boardMoodSegments(counts(4, 2, 6), true, officeBoardW())
	if !slices.Equal(got, want) {
		t.Errorf("on the hour grid: %q, want %q", textOf(got), textOf(want))
	}
	if clock.HourMS%(2*flapHalfMS) != 0 {
		t.Error("an hour is not a whole number of flap pairs")
	}
	if clock.HourMS%(2*blinkHalfMS) != 0 {
		t.Error("an hour is not a whole number of blinks")
	}
}

func TestUptimeIsTheOldestInSceneAgentInWholeSeconds(t *testing.T) {
	epoch := time.Unix(0, 0)
	at := func(secs int64) *agent.Slot {
		s := named("l", time.Duration(secs).String())
		s.CreatedAt = epoch.Add(time.Duration(secs) * time.Second)
		return s
	}
	now := epoch.Add(100 * time.Second)
	scene := agent.UniformScene(16)
	for _, s := range []*agent.Slot{at(40), at(10)} {
		scene.Agents[s.ID] = s
	}
	if got := sceneUptimeSecs(scene, now); got != 90 {
		t.Errorf("uptime %d s, want 90", got)
	}
	if got := sceneUptimeSecs(agent.UniformScene(16), now); got != 0 {
		t.Errorf("an empty office's uptime is %d s", got)
	}
}

// Whole seconds, cut; one leaving still counts, and one created after now does not.
func TestUptimeCountsTheLeavingAndNotTheFuture(t *testing.T) {
	epoch := time.Unix(0, 0)
	now := epoch.Add(100 * time.Second)
	leaving, future := named("l", "leaving"), named("l", "future")
	leaving.CreatedAt, leaving.ExitingAt = epoch.Add(30*time.Second+999*time.Millisecond), new(now)
	future.CreatedAt = now.Add(time.Hour)
	scene := agent.UniformScene(16)
	scene.Agents[leaving.ID], scene.Agents[future.ID] = leaving, future
	if got := sceneUptimeSecs(scene, now); got != 69 {
		t.Errorf("uptime %d s, want 69", got)
	}
	if got := sceneUptimeSecs(nil, now); got != 0 {
		t.Errorf("nobody's uptime is %d s", got)
	}
}

func TestCompactHMS(t *testing.T) {
	for secs, want := range map[uint64]string{0: "<1m", 59: "<1m", 60: "1m", 3599: "59m", 3600: "1h0m", 3661: "1h1m", 90061: "25h1m"} {
		if got := compactHMS(secs); got != want {
			t.Errorf("%d s: %q, want %q", secs, got, want)
		}
	}
}

func TestMoodEchoesCountsWithRequiresActionBeaconLeading(t *testing.T) {
	c := tally.Counts{Running: 3, RequiresAction: 2, Idle: 5, Exiting: 1, Total: 11}
	segs, text := boardMoodSegments(c, true, officeBoardW()), moodText(c)
	for _, want := range []string{"▲2 req", "●3 run", "○5 idle"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q lacks %q", text, want)
		}
	}
	if strings.Contains(text, "exit") {
		t.Errorf("exiting on the mood: %q", text)
	}
	if strings.Index(text, "▲") > strings.Index(text, "●") {
		t.Errorf("requires-action does not lead running: %q", text)
	}
	toneAt := func(icon Icon) Tone {
		for _, s := range segs {
			if s.Icon == icon {
				return s.Tone
			}
		}
		return ToneBrand
	}
	for icon, want := range map[Icon]Tone{Alert: ToneRequiresAction, Running: ToneRunning, Idle: ToneIdle} {
		if got := toneAt(icon); got != want {
			t.Errorf("lamp %q in tone %d, want %d", icon.Glyph(), got, want)
		}
	}
}

// A lamp re-inked mid-roll shows its new tone at once: a roll never holds a blink.
func TestALampBlinksThroughARoll(t *testing.T) {
	rolled := flapRoll([]flap{{icon: Alert, tone: ToneRequiresAction}}, []flap{{icon: Alert, tone: ToneDim}}, 0)
	if want := []Segment{{Icon: Alert, Tone: ToneDim}}; !slices.Equal(rolled, want) {
		t.Errorf("rolled to %+v, want %+v", rolled, want)
	}
}

// The requires-action lamp blinks, dim while it is off; the others hold.
func TestTheRequiresActionLampBlinks(t *testing.T) {
	c := counts(1, 1, 1)
	lamps := func(ms uint64) []Tone {
		var tones []Tone
		for _, s := range boardMoodAt(c, ms, officeBoardW()) {
			if s.Icon != NoIcon {
				tones = append(tones, s.Tone)
			}
		}
		return tones
	}
	lit, dark := []Tone{ToneRequiresAction, ToneRunning, ToneIdle}, []Tone{ToneDim, ToneRunning, ToneIdle}
	for ms, want := range map[uint64][]Tone{0: lit, blinkHalfMS: dark, 2 * blinkHalfMS: lit} {
		if got := lamps(ms); !slices.Equal(got, want) {
			t.Errorf("%d ms: %v, want %v", ms, got, want)
		}
	}
}

func TestMoodCalmOfficeDropsTheBeacon(t *testing.T) {
	text := moodText(tally.Counts{Running: 1, Idle: 2, Total: 3})
	if strings.Contains(text, "▲") {
		t.Errorf("a beacon with nobody waiting: %q", text)
	}
	if !strings.Contains(text, "●1 run") || !strings.Contains(text, "○2 idle") {
		t.Errorf("%q", text)
	}
}

func TestMoodEmptyOfficeReadsPlainlyAndIsDim(t *testing.T) {
	segs := boardMoodSegments(tally.Counts{}, true, officeBoardW())
	if want := []Segment{{Text: "— office empty —", Tone: ToneDim}}; !slices.Equal(segs, want) {
		t.Errorf("%+v, want %+v", segs, want)
	}
}

func TestMoodBigOfficeAbbreviatesToFitThePanelInterior(t *testing.T) {
	text := moodText(tally.Counts{Running: 150, RequiresAction: 150, Idle: 150, Total: 450})
	if w := utf8.RuneCountInString(text); w > officeBoardW() {
		t.Errorf("%q is %d wide", text, w)
	}
	if !strings.Contains(text, "▲150 rq") {
		t.Errorf("not abbreviated: %q", text)
	}
	if got := moodText(counts(4, 2, 6)); got != "▲2 req  ●4 run  ○6 idle" {
		t.Errorf("a small office reads %q", got)
	}
}

// Without the reference's star and gateway chip.
func TestBuildBoardAssemblesAllThreeRows(t *testing.T) {
	c := tally.Counts{Running: 2, Idle: 1, Total: 3}
	b := BuildBoard(c, 3661, Place{}, "", epochBeat(0), officeBoardW())
	if b.Brand.Tone != ToneBrand {
		t.Errorf("the brand is in tone %d", b.Brand.Tone)
	}
	if !slices.Equal(b.Mood, boardMoodSegments(c, true, officeBoardW())) {
		t.Errorf("the epoch is a whole hour, yet L2 reads %q", textOf(b.Mood))
	}
	if want := []Segment{{Text: "up 1h1m", Tone: ToneDim}}; !slices.Equal(b.Context, want) {
		t.Errorf("context %+v, want %+v", b.Context, want)
	}
	b2 := BuildBoard(c, 30, Place{Index: 1, Floors: 3}, "", epochBeat(0), officeBoardW())
	if got := textOf(b2.Context); got != "up <1m  F2/3" {
		t.Errorf("context %q", got)
	}
	for _, s := range b2.Context {
		if s.Tone != ToneDim {
			t.Errorf("%q in tone %d", s.Glyphs(), s.Tone)
		}
	}
}

func TestTodayFollowsTheFloorInTheDimOfItsNeighbours(t *testing.T) {
	ctx := BuildBoard(counts(1, 0, 0), 30, Place{Index: 1, Floors: 3}, "38 tool calls", epochBeat(0), officeBoardW()).Context
	if got := textOf(ctx); got != "up <1m  F2/3  38 tool calls" {
		t.Errorf("context %q", got)
	}
	if last := ctx[len(ctx)-1]; last.Tone != ToneDim {
		t.Errorf("today is in tone %d", last.Tone)
	}
}

// Both sides of the row's edge, from the panel's own width.
func TestTodayDropsFirstAndOnlyPastTheRowsEdge(t *testing.T) {
	contextWith := func(today string) []Segment {
		return BuildBoard(counts(1, 0, 0), 30, Place{Index: 1, Floors: 3}, today, epochBeat(0), officeBoardW()).Context
	}
	without := textOf(contextWith(""))
	room := officeBoardW() - Cells(without) - len("  ")
	fits := strings.Repeat("x", room)
	if row := textOf(contextWith(fits)); row != without+"  "+fits || Cells(row) != officeBoardW() {
		t.Errorf("a headline that fits: %q", row)
	}
	if row := textOf(contextWith(fits + "x")); row != without {
		t.Errorf("a headline a cell too long: %q, want %q", row, without)
	}
}

func TestTheWallBoardShowsTodaysHeadlineAndNeedsNoClockOfItsOwn(t *testing.T) {
	boardOf := func(today *agent.Today) string {
		scene := agent.UniformScene(16)
		scene.Today = today
		return textOf(WallBoard(scene, Place{Floors: 1}, clock.Full.Timing(time.Unix(0, 0)), officeBoardW()).Context)
	}
	day := agent.Day{Year: 2027, Month: 1, Dom: 15}
	if got := boardOf(&agent.Today{Day: day, Tokens: 1_200_000, ToolCalls: 38}); got != "up <1m  1.2M tokens" {
		t.Errorf("with a count: %q", got)
	}
	if got := boardOf(nil); got != "up <1m" {
		t.Errorf("without one: %q", got)
	}
}

// The wall board speaks for the floor it is given: its counts, its oldest agent and
// its place, nobody's when nobody is there.
func TestTheWallBoardReadsItsFloor(t *testing.T) {
	now := time.Unix(10_000, 0)
	waiting, leaving := named("a", "waiting"), named("b", "leaving")
	waiting.State, waiting.CreatedAt = agent.RequiresActionActivity(nil), now.Add(-2*time.Hour-5*time.Minute)
	leaving.ExitingAt, leaving.CreatedAt = new(now), now.Add(-3*time.Hour)
	scene := agent.UniformScene(16)
	scene.Agents[waiting.ID], scene.Agents[leaving.ID] = waiting, leaving
	b := WallBoard(scene, Place{Index: 0, Floors: 2}, clock.Still.Timing(now), officeBoardW())
	if got := textOf(b.Mood); got != "▲1 req" {
		t.Errorf("L2 reads %q", got)
	}
	if got := textOf(b.Context); got != "up 3h0m  F1/2" {
		t.Errorf("L3 reads %q", got)
	}
	empty := WallBoard(nil, Place{Floors: 1}, clock.Full.Timing(now), officeBoardW())
	if got := textOf(empty.Mood) + "|" + textOf(empty.Context); got != "— office empty —|up <1m" {
		t.Errorf("nobody's board reads %q", got)
	}
}

// Under Still the board holds the tally, its lamp lit, at every instant; Calm rolls
// it four times slower than Full.
func TestTheMotionTiersPaceTheFlap(t *testing.T) {
	c := counts(1, 2, 0)
	settled := boardMoodSegments(c, true, officeBoardW())
	for ms := int64(0); ms < 4*2*flapHalfMS; ms += 125 {
		b := BuildBoard(c, 0, Place{}, "", clock.Still.Beat(time.UnixMilli(ms)), officeBoardW())
		if !slices.Equal(b.Mood, settled) {
			t.Fatalf("Still at %d ms: %q", ms, textOf(b.Mood))
		}
	}
	persona, _ := boardPersonaSegments(tally.MoodOf(c), 0, true, officeBoardW())
	full := BuildBoard(c, 0, Place{}, "", clock.Full.Beat(time.UnixMilli(flapHalfMS)), officeBoardW())
	calm := BuildBoard(c, 0, Place{}, "", clock.Calm.Beat(time.UnixMilli(flapHalfMS)), officeBoardW())
	calmLater := BuildBoard(c, 0, Place{}, "", clock.Calm.Beat(time.UnixMilli(4*flapHalfMS)), officeBoardW())
	if !slices.Equal(full.Mood, persona) || !slices.Equal(calmLater.Mood, persona) {
		t.Errorf("Full at a half shows %q, Calm at four %q", textOf(full.Mood), textOf(calmLater.Mood))
	}
	if slices.Equal(calm.Mood, persona) {
		t.Errorf("Calm reached the persona as soon as Full: %q", textOf(calm.Mood))
	}
}

// The board's lines land on the neon sign's interior: the brand leading L1, bold,
// the mood on L2 and the context on L3, each in its tone's ink and on no plate.
func TestTheBoardRunsLandOnTheSignsInterior(t *testing.T) {
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(120, 88), nil, layout.FloorSeed(0))
	if !ok {
		t.Fatal("too small")
	}
	board := s.Board()
	b := BuildBoard(tally.Counts{Running: 2, RequiresAction: 1, Idle: 1, Total: 4}, 0, Place{}, "", epochBeat(0), officeBoardW())
	runs := b.Runs(normal, board)
	if len(runs) != 3 {
		t.Fatalf("%d runs, want brand, mood and context", len(runs))
	}
	for i, r := range runs {
		line := spansText(r.Spans)
		col, row, cells := LineAt(r.At, r.Align, Cells(line), s.TextArea())
		if col != board.X || row != board.Y/layout.CellRows+i || col+cells > board.Right() {
			t.Errorf("line %d %q at (%d, %d) %d cells, off the interior %+v", i, line, col, row, cells, board)
		}
		if r.Plate != nil || r.Bold != (i == 0) {
			t.Errorf("line %d: plate %v, bold %v", i, r.Plate, r.Bold)
		}
	}
	if got := runs[0].Spans; !slices.Equal(got, []Span{{Text: "tuios-agent-floor", Ink: normal.UI.NeonBrand}}) {
		t.Errorf("L1 is %+v", got)
	}
	l2 := runs[1].Spans
	if l2[0] != (Span{Icon: Alert, Ink: normal.UI.LabelRequiresAction}) || l2[2] != (Span{Text: "  ", Ink: normal.UI.TooltipDim}) {
		t.Errorf("L2 is %+v", l2)
	}
	if got := spansText(l2); got != "▲1 req  ●2 run  ○1 idle" {
		t.Errorf("L2 reads %q", got)
	}
	if got := runs[2].Spans; !slices.Equal(got, []Span{{Text: "up <1m", Ink: normal.UI.TooltipDim}}) {
		t.Errorf("L3 is %+v", got)
	}
}

// The brand is the board's first line, whole, at the narrowest office there is:
// a cut brand reads as another name.
func TestTheNarrowestBoardShowsTheWholeBrand(t *testing.T) {
	narrowest := layout.MinSize(worldtest.Office().Pack)
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(narrowest.W, narrowest.H), nil, layout.FloorSeed(0))
	if !ok {
		t.Fatalf("the smallest office the layout allows, %+v, does not lay out", narrowest)
	}
	board := s.Board()
	b := BuildBoard(counts(1, 0, 0), 0, Place{}, "", epochBeat(0), officeBoardW())
	runs := b.Runs(normal, board)
	first := spansText(runs[0].Spans)
	_, _, cells := LineAt(runs[0].At, runs[0].Align, Cells(first), s.TextArea())
	if !strings.Contains(first, "tuios-agent-floor") || cells > board.W {
		t.Errorf("at %+v the first line is %q, %d cells, on a board %d cells wide", narrowest, first, cells, board.W)
	}
}

// officeBoardW is the office sign's dark interior's width, which its board fits
// its text to.
func officeBoardW() int { return officeRoom().NeonPanelInnerW() }
