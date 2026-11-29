package layout

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// liftIsComplete says a lifted floor builds back into today's office on every
// floor and pane the measuring test sweeps, so that test fails on any floor
// that does not; false, it logs its table and skips.
const liftIsComplete = true

// liftCase is one of today's offices the lift tests take: its pane, floor and
// desk cap (nil, none).
type liftCase struct {
	v        Viewport
	floor    int
	maxDesks *int
}

func (c liftCase) String() string {
	s := fmt.Sprintf("%dx%d", c.v.Size.W, c.v.Size.H)
	if c.v.Insets != (Insets{}) {
		s += fmt.Sprintf(" insets %v", c.v.Insets)
	}
	s = fmt.Sprintf("%s floor %d", s, c.floor)
	if c.maxDesks != nil {
		s += fmt.Sprintf(" at most %d desks", *c.maxDesks)
	}
	return s
}

// The lift sweep's own reach past the golden sweep's grid, in the full form:
// widths from a step past sweepMaxW to liftMaxW by the grid's heights carried on
// to liftMaxH, and the heights past sweepMaxH by the grid's widths, in the
// grid's steps; five inset panes at each of liftInsetSizes; and each of
// liftDeskCaps on the golden panes.
const liftMaxW, liftMaxH = 400, 300

var (
	liftInsets = []Insets{
		{Top: 3},
		{Right: 5},
		{Bottom: 4},
		{Left: 6},
		{Top: 3, Right: 5, Bottom: 4, Left: 6},
	}
	liftInsetSizes = []Size{{168, 116}, {226, 150}, {300, 200}}
	liftDeskCaps   = []int{1, 5, 12}
)

// The floors the measuring test must measure at the least, in each form: every
// floor of every case liftCases gives, all of which lay out.
const liftFloorsShort, liftFloorsFull = 1310, 12290

// liftCases is the panes and caps the lift tests sweep: the golden panes, then
// the sweep's, every fifth of those under -short or the race detector, all
// uncapped. The full form adds the sizes past the sweep's up to liftMaxW by
// liftMaxH, the inset panes and the golden panes under each desk cap.
func liftCases() []liftCase {
	var cs []liftCase
	add := func(v Viewport, maxDesks *int) {
		for floor := range goldenFloors {
			cs = append(cs, liftCase{v, floor, maxDesks})
		}
	}
	for _, v := range goldenViewports() {
		add(v, nil)
	}
	step := stride(1, 5)
	for i, v := range sweepViewports() {
		if i%step == 0 {
			add(v, nil)
		}
	}
	if step != 1 {
		return cs
	}
	least := MinSize(worldtest.Office().Pack)
	for w := sweepMaxW + sweepStepW; w <= liftMaxW; w += sweepStepW {
		for h := least.H; h <= liftMaxH; h += sweepStepH {
			add(Full(w, h), nil)
		}
	}
	for w := least.W; w <= sweepMaxW; w += sweepStepW {
		for h := sweepMaxH + 1; h <= liftMaxH; h += sweepStepH {
			add(Full(w, h), nil)
		}
	}
	for _, size := range liftInsetSizes {
		for _, in := range liftInsets {
			add(Viewport{Size: size, Insets: in}, nil)
		}
	}
	for _, n := range liftDeskCaps {
		for _, v := range goldenViewports() {
			add(v, &n)
		}
	}
	return cs
}

// eachComputedFloor calls do with today's office of each of liftCases where it
// lays one out.
func eachComputedFloor(do func(c liftCase, s *Scene)) {
	for _, c := range liftCases() {
		if s, ok := Compute(worldtest.Office().Pack, c.v, c.maxDesks, FloorSeed(c.floor)); ok {
			do(c, s)
		}
	}
}

func TestLiftNeverPanics(t *testing.T) {
	lift := func(name string, s *Scene) {
		t.Helper()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s: Lift panicked: %v", name, r)
			}
		}()
		_ = Lift(s).Check()
	}
	lift("an empty scene", &Scene{})
	lift("no scene", nil)
	eachComputedFloor(func(c liftCase, s *Scene) { lift(c.String(), s) })
}

// liftedAsAPiece reports whether f, a fixture of today's office, is a piece a
// lifted floor places: not the engine's (the neon sign, the clock, the door and
// the exit sign over it, which Build hangs itself), no desk, filing cabinet or
// desk chair (Build makes them from the desks) and no finish.
func liftedAsAPiece(f *Fixture) bool {
	e := worldtest.Office().Pack.Catalog()[f.Furniture]
	switch {
	case e == nil, e.Name == CatalogName(ExitSign):
		return false
	case e.Has(art.TraitDesk), e.Has(art.TraitArea), e.Name == CatalogName(FilingCabinet), e.Name == CatalogName(DeskChair):
		return false
	}
	return true
}

// drawsAs reports whether p, standing on a floor whose first row is topMargin,
// is the piece today's fixture f draws: its entry, its art's box.
func drawsAs(p Placed, topMargin int, f *Fixture) bool {
	if p.Piece == nil || p.Piece.Name != f.Furniture {
		return false
	}
	hung := p
	hung.At = p.standsAt(officeRoom(), topMargin)
	return hung.visualBox() == f.Visual
}

func TestALiftedFloorHasTodaysDesksAndPieces(t *testing.T) {
	pack := worldtest.Office().Pack
	eachComputedFloor(func(c liftCase, s *Scene) {
		f := Lift(s)
		liftedPaneAndDesks(t, c, s, f)
		drawn := make([]int, len(f.Pieces))
		for i, fx := range s.Fixtures() {
			if !liftedAsAPiece(&fx) {
				continue
			}
			var by []int
			for k, p := range f.Pieces {
				if drawsAs(p, s.TopMargin, &fx) {
					by = append(by, k)
					drawn[k]++
				}
			}
			if len(by) != 1 {
				t.Errorf("%v: fixture %d %s at %v is drawn by lifted pieces %v; want exactly one", c, i, fx.Furniture, fx.Visual, by)
			}
		}
		for k, n := range drawn {
			if n != 1 {
				t.Errorf("%v: lifted piece %d %s draws %d of today's fixtures; want one", c, k, f.Pieces[k].Piece.Name, n)
			}
		}
		for i, w := range s.Waypoints {
			var by []int
			for k, p := range f.Pieces {
				if slices.ContainsFunc(p.rests(pack, s.TopMargin), func(r Waypoint) bool { return r.Pos == w.Pos && r.Piece == w.Piece }) {
					by = append(by, k)
				}
			}
			if len(by) != 1 {
				t.Errorf("%v: waypoint %d %s at %v is a rest of lifted pieces %v; want exactly one", c, i, w.Piece.Name, w.Pos, by)
			}
		}
	})
}

// liftedPaneAndDesks fails t unless f, lifted out of s, today's office of case
// c, has c's pane and s's desks, which under a cap are already cut to it.
func liftedPaneAndDesks(t *testing.T, c liftCase, s *Scene, f *Floor) {
	t.Helper()
	if f.Viewport != c.v {
		t.Errorf("%v: lifted pane %v; want %v", c, f.Viewport, c.v)
	}
	if !slices.Equal(f.Desks, s.HomeDesks) {
		t.Errorf("%v: lifted desks %v; want today's %v", c, f.Desks, s.HomeDesks)
	}
	if c.maxDesks != nil && (len(f.Desks) > *c.maxDesks || f.MaxDesks != nil) {
		t.Errorf("%v: lifted %d desks, MaxDesks %v; want at most %d, all seated", c, len(f.Desks), f.MaxDesks, *c.maxDesks)
	}
}

// A floor lifted out of today's office builds back into it, on every floor and
// pane swept, and the sweep measures at least the floors it lays out in its
// form. Where one does not build back, the table says how: every Check or Build
// error, every difference Differences finds, and the fixtures field by field,
// each kind with how many of the swept floors show it, the first that does and
// one example.
func TestALiftedFloorBuildsBackIntoTodaysOffice(t *testing.T) {
	start := time.Now()
	m := newLiftMeasure()
	eachComputedFloor(m.measure)
	table := m.table(time.Since(start))
	if !liftIsComplete {
		t.Log("\n" + table)
		t.Skip("liftIsComplete is false: Floor and Build cannot yet say all of today's office; the table above is what they lack")
	}
	least := liftFloorsShort
	if stride(1, 5) == 1 {
		least = liftFloorsFull
	}
	if m.floors < least {
		t.Errorf("%d floors measured; the sweep lays out %d at the least", m.floors, least)
	}
	if m.clean != m.floors {
		t.Error("\n" + table)
		return
	}
	t.Log(strings.SplitN(table, "\n", 2)[0])
}

// The measure records what it finds: an error by its kind, a Part that differs
// and a fixture field with the entry it shows on, each counted once a floor.
func TestTheLiftMeasureRecordsWhatItFinds(t *testing.T) {
	m := newLiftMeasure()
	c := liftCase{Full(226, 150), 0, nil}
	// Today's couch hiding its sitters, which nothing Lift reads says.
	hiding := computedFloor(t)
	withFixtures(func(fs []Fixture) {
		fs[slices.IndexFunc(fs, func(f Fixture) bool { return f.Furniture == loungeCouchEntry })].Tie = FixtureOver
	})(hiding)
	m.measure(c, hiding)
	refused := computedFloor(t)
	refused.HomeDesks[0].At.Y = refused.Inner.Bottom() // lifted, the desk lies past the floor
	m.measure(c, refused)
	table := m.table(0)
	for _, want := range []string{
		"2 floors measured",
		"0 build back with nothing recorded",
		"- Check: desk # at (#,#): lies outside the floor | floors 1 | first 226x150 floor 0",
		"- fixture # | floors 1 |",
		"- Tie | floors 1 |",
		"    lounge_couch | floors 1 | first 226x150 floor 0 | want Tie=1 | got Tie=0",
	} {
		if !strings.Contains(table, want) {
			t.Errorf("the table lacks %q:\n%s", want, table)
		}
	}
}

// liftGap is one kind of way a lifted floor fails to build back into today's
// office: how many floors show it, the first that does and its example, and
// for a fixture's, the same for each entry it shows on.
type liftGap struct {
	section, kind string
	liftShown
	entries map[string]*liftShown
}

// liftShown is how many floors show a gap, the first that does and what it
// showed there.
type liftShown struct {
	floors    int
	first     liftCase
	want, got string
}

// liftMeasure is what the measuring test has found so far.
type liftMeasure struct {
	gaps   map[string]*liftGap
	floors int // floors measured
	clean  int // floors that build back with nothing recorded
}

func newLiftMeasure() *liftMeasure { return &liftMeasure{gaps: map[string]*liftGap{}} }

// The table's sections, in the order it prints them.
const (
	sectionError   = "Check and Build errors"
	sectionPart    = "Differences, by Part"
	sectionFixture = "Fixtures, field by field (matched by entry and art box), with the entries each shows on"
)

var sections = []string{sectionError, sectionPart, sectionFixture}

// measure lifts s, today's office of case c, builds the floor and records how
// the result differs from s. A kind, and a kind on one entry, counts once a
// floor.
func (m *liftMeasure) measure(c liftCase, s *Scene) {
	m.floors++
	seen := map[string]bool{}
	record := func(section, kind, entry, want, got string) {
		key := section + "\x00" + kind
		g := m.gaps[key]
		if g == nil {
			g = &liftGap{section: section, kind: kind, entries: map[string]*liftShown{}}
			g.first, g.want, g.got = c, want, got
			m.gaps[key] = g
		}
		if !seen[key] {
			seen[key] = true
			g.floors++
		}
		if entry == "" || seen[key+"\x00"+entry] {
			return
		}
		seen[key+"\x00"+entry] = true
		e := g.entries[entry]
		if e == nil {
			e = &liftShown{first: c, want: want, got: got}
			g.entries[entry] = e
		}
		e.floors++
	}
	b, err := liftAndBuild(s)
	if err != nil {
		record(sectionError, errorKind(err), "", "an office", err.Error())
	}
	if b != nil {
		for _, d := range Differences(s, b) {
			record(sectionPart, partKind(d.Part), "", d.Part+": "+d.Want, d.Got)
		}
		for _, d := range fixtureGaps(s.Fixtures(), b.Fixtures(), s.WallPieces) {
			record(sectionFixture, d.kind, d.entry, d.want, d.got)
		}
	}
	if len(seen) == 0 {
		m.clean++
	}
}

// errLiftPanicked is a Lift or Build that panicked, which the measure records.
var errLiftPanicked = errors.New("panicked")

// liftAndBuild is the office Build makes of Lift(s), or what stops it: Check's
// error, prefixed "Check:", else Build's, prefixed "Build:", or a panic.
func liftAndBuild(s *Scene) (*Scene, error) {
	var b *Scene
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				b, err = nil, fmt.Errorf("%w: %v", errLiftPanicked, r)
			}
		}()
		f := Lift(s)
		if err = f.Check(); err != nil {
			err = fmt.Errorf("Check: %w", err)
			return
		}
		if b, err = Build(f); err != nil {
			err = fmt.Errorf("Build: %w", err)
		}
	}()
	return b, err
}

var digits = regexp.MustCompile(`-?\d+`)

// errorKind is err's text with every number written #: the first words name its
// subject and the rest what is wrong, so errors of one kind on other floors and
// pieces read alike.
func errorKind(err error) string { return digits.ReplaceAllString(err.Error(), "#") }

// partKind is a Difference's Part with every number written #: "waypoint 5
// from desk origin 0" is "waypoint # from desk origin #".
func partKind(part string) string { return digits.ReplaceAllString(part, "#") }

// table is the measure as text: a summary line, then each section's kinds,
// most widespread first, each with its example, and where it shows on entries,
// each entry's count, first floor and example.
func (m *liftMeasure) table(took time.Duration) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d floors measured (of %d swept, those that lay out), %d build back with nothing recorded; took %v\n",
		m.floors, len(liftCases()), m.clean, took.Round(time.Second))
	mostFirst := func(x, y int, a, b string) int { return cmp.Or(cmp.Compare(y, x), cmp.Compare(a, b)) }
	for _, sec := range sections {
		var gaps []*liftGap
		for _, g := range m.gaps {
			if g.section == sec {
				gaps = append(gaps, g)
			}
		}
		slices.SortFunc(gaps, func(x, y *liftGap) int { return mostFirst(x.floors, y.floors, x.kind, y.kind) })
		fmt.Fprintf(&b, "\n## %s: %d kinds\n", sec, len(gaps))
		for _, g := range gaps {
			fmt.Fprintf(&b, "- %s | floors %d | first %v\n", g.kind, g.floors, g.first)
			if len(g.entries) == 0 {
				fmt.Fprintf(&b, "    want %s\n    got  %s\n", clip(g.want), clip(g.got))
				continue
			}
			names := slices.SortedFunc(maps.Keys(g.entries), func(x, y string) int {
				return mostFirst(g.entries[x].floors, g.entries[y].floors, x, y)
			})
			for _, name := range names {
				e := g.entries[name]
				fmt.Fprintf(&b, "    %s | floors %d | first %v | want %s | got %s\n", name, e.floors, e.first, clip(e.want), clip(e.got))
			}
		}
	}
	return b.String()
}

// clip is s cut to a line a reader can take in.
func clip(s string) string {
	const most = 160
	if len(s) <= most {
		return s
	}
	return s[:most] + "..."
}

// fixtureGap is one way a built fixture differs from today's: its kind, the
// entry it shows on (two, for a pair painted in the other order) and what
// today's and the built one show.
type fixtureGap struct{ kind, entry, want, got string }

// fixtureGaps is how the built fixtures got differ from today's want, each kind
// named as below. walls is today's wall pieces: one that differs in the built
// office is Differences' to report.
//
//   - "missing" or "extra": a fixture of one with no match in the other. A
//     fixture is matched to one of the same entry (the engine's, of the same
//     kind) and the same art box; else of the same entry whose box overlaps its
//     own, nearest first; else of the same entry in the same columns, nearest
//     first (a piece on the wall hung at another row); else of the same box
//     whatever its entry, where "Furniture" differs.
//   - "<Field>": a field of a matched pair that differs, among those the
//     painter reads of either (PainterReads), which Differences compares.
//   - "paint order: overlapping fixtures": two matched fixtures whose
//     PaintBoxes overlap, which paint draws in the other order.
//   - "paint order: a fixture and a wall band": a matched fixture whose art
//     overlaps a band of a room wall, which paint draws on the other side of it.
//   - "paint order: a fixture and a figure": a matched fixture that a figure
//     standing on some row it could overlap it from is drawn on the other side
//     of (the rows are in the example).
func fixtureGaps(want, got []Fixture, walls []WallPiece) []fixtureGap {
	pairs := matchFixtures(want, got)
	var out []fixtureGap
	matchedGot := make([]bool, len(got))
	for i, j := range pairs {
		name := fixtureName(&want[i])
		if j < 0 {
			out = append(out, fixtureGap{"missing", name, fmt.Sprintf("%d at %v", i, want[i].Visual), "none"})
			continue
		}
		matchedGot[j] = true
		for _, d := range fieldDiffs(&want[i], &got[j]) {
			out = append(out, fixtureGap{d.Part, name, d.Want, d.Got})
		}
	}
	for j := range got {
		if !matchedGot[j] {
			out = append(out, fixtureGap{"extra", fixtureName(&got[j]), "none", fmt.Sprintf("%d at %v", j, got[j].Visual)})
		}
	}
	out = append(out, paintOrderGaps(want, got, pairs, walls)...)
	return out
}

// matchFixtures is, for each of want, the index of the fixture of got it
// matches, or -1 (see fixtureGaps).
func matchFixtures(want, got []Fixture) []int {
	pairs := make([]int, len(want))
	for i := range pairs {
		pairs[i] = -1
	}
	taken := make([]bool, len(got))
	pass := func(fits func(w, g *Fixture) bool, nearest bool) {
		for i := range want {
			if pairs[i] >= 0 {
				continue
			}
			best, bestD := -1, 0
			for j := range got {
				if taken[j] || !fits(&want[i], &got[j]) {
					continue
				}
				d := squaredDistance(boxMiddle(want[i].Visual), boxMiddle(got[j].Visual))
				if best < 0 || nearest && d < bestD {
					best, bestD = j, d
				}
			}
			if best >= 0 {
				pairs[i], taken[best] = best, true
			}
		}
	}
	same := func(w, g *Fixture) bool { return fixtureName(w) == fixtureName(g) }
	pass(func(w, g *Fixture) bool { return same(w, g) && w.Visual == g.Visual }, false)
	pass(func(w, g *Fixture) bool { return same(w, g) && grown(w.Visual).Overlaps(grown(g.Visual)) }, true)
	pass(func(w, g *Fixture) bool { return same(w, g) && w.Visual.X == g.Visual.X && w.Visual.W == g.Visual.W }, true)
	pass(func(w, g *Fixture) bool { return w.Visual == g.Visual }, false)
	return pairs
}

// grown is b, at least one cell each way, so a box with no size still meets
// the one it lies in.
func grown(b Bounds) Bounds { return Bounds{b.X, b.Y, max(b.W, 1), max(b.H, 1)} }

func boxMiddle(b Bounds) Point { return Point{b.X + b.W/2, b.Y + b.H/2} }

// fieldDiffs is each field of the matched pair w, g that differs among those
// the painter reads of either (PainterReads), as Differences compares them.
func fieldDiffs(w, g *Fixture) []Difference {
	fw, fg := fixtureFields(w), fixtureFields(g)
	out := make([]Difference, 0, len(fw))
	for i := range fw {
		name := fw[i].name
		if fw[i].text == fg[i].text || !PainterReads(worldtest.Office().Pack, w, name) && !PainterReads(worldtest.Office().Pack, g, name) {
			continue
		}
		out = append(out, Difference{name, name + "=" + fw[i].text, name + "=" + fg[i].text})
	}
	return out
}

// figureOverFrom is the first row a figure standing on it is drawn over f
// from: f's sort row, past it where f is over the figures it ties with; a
// backdrop is under every figure.
func figureOverFrom(f *Fixture) int {
	switch {
	case f.Backdrop:
		return math.MinInt
	case f.Tie == FixtureOver:
		return f.SortRow + 1
	}
	return f.SortRow
}

// paintOrderGaps is each matched fixture paint draws on the other side of
// another fixture, a wall band or a figure it overlaps (see fixtureGaps).
func paintOrderGaps(want, got []Fixture, pairs []int, walls []WallPiece) []fixtureGap {
	var out []fixtureGap
	for x, gx := range pairs {
		if gx < 0 {
			continue
		}
		out = append(out, overlapGaps(want, got, pairs, x)...)
		out = append(out, wallBandGaps(&want[x], &got[gx], walls)...)
		if g, ok := figureGap(&want[x], &got[gx]); ok {
			out = append(out, g)
		}
	}
	return out
}

// overlapGaps is each matched fixture after want[x] whose PaintBox overlaps its
// own, in either office, which paint draws on the other side of it.
func overlapGaps(want, got []Fixture, pairs []int, x int) []fixtureGap {
	var out []fixtureGap
	gx := pairs[x]
	wx, bx := &want[x], &got[gx]
	for y := x + 1; y < len(want); y++ {
		gy := pairs[y]
		pack := worldtest.Office().Pack
		if gy < 0 || !PaintBox(pack, wx).Overlaps(PaintBox(pack, &want[y])) && !PaintBox(pack, bx).Overlaps(PaintBox(pack, &got[gy])) {
			continue
		}
		first := paintsBefore(wx, x, &want[y], y)
		if first == paintsBefore(bx, gx, &got[gy], gy) {
			continue
		}
		over, under := fixtureName(wx), fixtureName(&want[y])
		if first {
			over, under = under, over
		}
		out = append(out, fixtureGap{
			"paint order: overlapping fixtures", over + " over " + under,
			drawnOver(wx, x, &want[y], y), drawnOver(bx, gx, &got[gy], gy),
		})
	}
	return out
}

// wallBandGaps is each band of walls whose rows the art of w, today's
// fixture, or of b, the built one, overlaps, which paint draws on the other
// side of it. Walls are queued after the fixtures, so a fixture on a band's
// row paints under it.
func wallBandGaps(w, b *Fixture, walls []WallPiece) []fixtureGap {
	var out []fixtureGap
	for _, piece := range walls {
		v := piece.Visual()
		for _, band := range piece.SortBands() {
			box := Bounds{v.TL.X, band.Rows.Start, v.Size.W, band.Rows.End - band.Rows.Start}
			under := func(f *Fixture) bool { return f.Backdrop || f.SortRow <= band.Depth }
			if !w.Visual.Overlaps(box) && !b.Visual.Overlaps(box) || under(w) == under(b) {
				continue
			}
			out = append(out, fixtureGap{
				"paint order: a fixture and a wall band", fixtureName(w),
				fmt.Sprintf("row %d, backdrop %t, under the wall band at %v, row %d: %t", w.SortRow, w.Backdrop, box, band.Depth, under(w)),
				fmt.Sprintf("row %d, backdrop %t: %t", b.SortRow, b.Backdrop, under(b)),
			})
		}
	}
	return out
}

// figureGap is how a figure standing where its sprite overlaps w, today's
// fixture, is drawn on the other side of b, the built one, from the rows it
// stands on; false where none is. A figure stands on a row and its sprite
// covers the WalkingYOff rows above it.
func figureGap(w, b *Fixture) (fixtureGap, bool) {
	lo, hi := figureOverFrom(w), figureOverFrom(b)
	if lo > hi {
		lo, hi = hi, lo
	}
	lo, hi = max(lo, w.Visual.Y), min(hi, w.Visual.Bottom()+WalkingYOff)
	if lo >= hi {
		return fixtureGap{}, false
	}
	return fixtureGap{
		"paint order: a fixture and a figure", fixtureName(w),
		fmt.Sprintf("at %v (row %d, backdrop %t, tie %d): a figure on rows %d-%d is drawn over it from row %d",
			w.Visual, w.SortRow, w.Backdrop, w.Tie, lo, hi-1, figureOverFrom(w)),
		fmt.Sprintf("row %d, backdrop %t, tie %d: from row %d", b.SortRow, b.Backdrop, b.Tie, figureOverFrom(b)),
	}, true
}
