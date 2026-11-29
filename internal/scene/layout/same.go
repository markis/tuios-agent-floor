package layout

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"tuios-agent-floor/internal/scene/art"
)

// Difference is one way two offices differ.
type Difference struct {
	Part string // "desk 3", "waypoint 5", "fixture 12", "mask", "wall piece 2", ...
	Want string // the first office's value, as text
	Got  string // the second's
}

// maxDifferences caps what each section of Differences lists; a last entry counts the rest.
// Per section, so one flood cannot hide another part; a test lowers it.
var maxDifferences = 200

// Differences is every way b differs from a in what a reader outside layout
// can see, in a fixed order; nil where they are the same office. It copes with
// a half-built scene, one with its pack and without its masks or lists.
//
// It compares what digest prints, but for the fixtures, which it holds to what
// the painter draws, their only reader. They are a set: each fixture of a is
// matched to one of b of its catalog entry over the same art box (the engine's
// own, with no entry, of its kind), and one of either that matches none is a
// difference. A matched pair differs in a field the painter reads of either
// (PainterReads). Across the set, two fixtures the painter could draw over one
// another must come in one order in both: the backdrops, which it paints in
// list order, and any two others whose PaintBoxes overlap, which it paints by
// sort row, then tie, then list order (paintsBefore).
func Differences(a, b *Scene) []Difference {
	c := &comparison{}
	switch {
	case a == nil && b == nil:
		return nil
	case a == nil || b == nil:
		c.add("scene", presence(a != nil), presence(b != nil))
		return c.out
	}
	for _, sec := range []struct {
		name string
		do   func(a, b *Scene)
	}{
		{"scalars", c.scalars},
		{"desks", c.desks},
		{"waypoints", c.waypoints},
		{"lists", c.lists},
		{"grids", c.grids},
		{"fixtures", c.fixtures},
	} {
		c.section = sec.name
		sec.do(a, b)
		c.flush()
	}
	return c.out
}

func presence(ok bool) string {
	if ok {
		return "present"
	}
	return "nil"
}

// comparison collects differences; each section (scalars, desks, waypoints,
// lists, grids, fixtures) has its own cap, so a flood in one cannot hide a
// difference in another.
type comparison struct {
	out     []Difference
	section string
	n, more int
}

// flush ends a section, saying how many of its differences the cap held back.
func (c *comparison) flush() {
	if c.more > 0 {
		c.out = append(c.out, Difference{Part: "more " + c.section, Got: fmt.Sprintf("%d more differences not listed", c.more)})
	}
	c.n, c.more = 0, 0
}

// add records a difference where the two texts differ.
func (c *comparison) add(part, want, got string) {
	if want == got {
		return
	}
	c.force(part, want, got)
}

// force records a difference whatever the texts say.
func (c *comparison) force(part, want, got string) {
	if c.n >= maxDifferences {
		c.more++
		return
	}
	c.n++
	c.out = append(c.out, Difference{part, want, got})
}

// value compares two values by their text.
func (c *comparison) value(part string, want, got any) {
	c.add(part, fmt.Sprint(want), fmt.Sprint(got))
}

// length notes lists of unequal length and returns the common prefix's size.
func (c *comparison) length(part string, a, b int) int {
	c.value(part, a, b)
	return min(a, b)
}

func (c *comparison) scalars(a, b *Scene) {
	c.value("BufW", a.BufW, b.BufW)
	c.value("BufH", a.BufH, b.BufH)
	c.value("Inner", a.Inner, b.Inner)
	c.value("TopMargin", a.TopMargin, b.TopMargin)
	c.value("Door", a.Door, b.Door)
	c.value("DoorThreshold", a.DoorThreshold, b.DoorThreshold)
	c.value("Lane", a.Lane, b.Lane)
}

func (c *comparison) desks(a, b *Scene) {
	n := c.length("desk count", len(a.HomeDesks), len(b.HomeDesks))
	for i := range n {
		da, db := a.HomeDesks[i], b.HomeDesks[i]
		part := fmt.Sprintf("desk %d", i)
		c.add(part, deskFacts(da), deskFacts(db))
		c.add(part+" approach", deskApproachText(a, da), deskApproachText(b, db))
	}
}

func deskFacts(d HomeDesk) string { return fmt.Sprintf("at %v facing %v", d.At, d.Facing) }

// deskApproachText is the desk's approach cell, or says there is none to route.
func deskApproachText(s *Scene, d HomeDesk) string {
	if !routable(s) {
		return "unroutable"
	}
	return fmt.Sprint(s.DeskApproach(d))
}

// routable is whether s has what approach geometry reads: a mask and a reach set.
func routable(s *Scene) bool { return s.Walkable != nil && s.Reachable != nil }

func (c *comparison) waypoints(a, b *Scene) {
	n := c.length("waypoint count", len(a.Waypoints), len(b.Waypoints))
	oa, ob := deskOrigins(a), deskOrigins(b)
	for i := range n {
		wa, wb := &a.Waypoints[i], &b.Waypoints[i]
		part := fmt.Sprintf("waypoint %d", i)
		c.add(part, waypointFacts(wa), waypointFacts(wb))
		c.add(part+" seat foot", seatFootText(a, wa), seatFootText(b, wb))
		for k := range min(len(oa), len(ob)) {
			c.add(fmt.Sprintf("%s from desk origin %d", part, k), reachFacts(a, wa, oa[k]), reachFacts(b, wb, ob[k]))
		}
	}
}

func pieceName(w *Waypoint) string {
	if w.Piece == nil {
		return "<none>"
	}
	return w.Piece.Name
}

func waypointFacts(w *Waypoint) string {
	return fmt.Sprintf("pos %v facing %v piece %s group %d hasgroup %t", w.Pos, w.Facing, pieceName(w), w.Group, w.HasGroup)
}

func seatFootText(s *Scene, w *Waypoint) string {
	if w.Piece == nil {
		return "no piece"
	}
	foot, ok := s.SeatFoot(w)
	return fmt.Sprintf("%v %t", foot, ok)
}

// reachFacts is where an agent starting at origin stands and heads for at w.
func reachFacts(s *Scene, w *Waypoint, origin Point) string {
	if !routable(s) || w.Piece == nil {
		return "unroutable"
	}
	return fmt.Sprintf("stand %v approach %v", s.Stand(w, origin), s.Approach(w, origin))
}

func (c *comparison) lists(a, b *Scene) {
	n := c.length("wander zone count", len(a.WanderZones), len(b.WanderZones))
	for i := range n {
		za, zb := a.WanderZones[i], b.WanderZones[i]
		want := fmt.Sprintf("%v weight %d", za.Bounds, za.Weight)
		got := fmt.Sprintf("%v weight %d", zb.Bounds, zb.Weight)
		c.add(fmt.Sprintf("wander zone %d", i), want, got)
	}
	n = c.length("lamp count", len(a.Lamps), len(b.Lamps))
	for i := range n {
		c.value(fmt.Sprintf("lamp %d", i), a.Lamps[i], b.Lamps[i])
	}
	n = c.length("wall piece count", len(a.WallPieces), len(b.WallPieces))
	for i := range n {
		c.add(fmt.Sprintf("wall piece %d", i), wallFacts(a.WallPieces[i]), wallFacts(b.WallPieces[i]))
	}
}

// wallFacts is what a reader outside layout sees of a wall piece.
func wallFacts(p WallPiece) string {
	return fmt.Sprintf("axis %v visual %v clearrun %v jambs %v sortbands %v", p.Axis, p.Visual(), p.ClearRun(), p.Jambs(), p.SortBands())
}

// grids compares the mask, the reach set and the routing graph, each as one
// difference naming the first line (cell, for a grid) that differs.
func (c *comparison) grids(a, b *Scene) {
	switch {
	case (a.Walkable == nil) != (b.Walkable == nil):
		c.add("mask", presence(a.Walkable != nil), presence(b.Walkable != nil))
	case a.Walkable != nil:
		wa := fmt.Sprintf("%dx%d", a.Walkable.Width(), a.Walkable.Height())
		wb := fmt.Sprintf("%dx%d", b.Walkable.Width(), b.Walkable.Height())
		d := gridDiff(maskGrid(a), maskGrid(b))
		if wa != wb {
			d = verdict{"size " + wa, "size " + wb}
		}
		c.add("mask", d.want, d.got)
	}
	switch {
	case (a.Reachable == nil) != (b.Reachable == nil):
		c.add("reach set", presence(a.Reachable != nil), presence(b.Reachable != nil))
	case a.Walkable != nil && a.Reachable != nil:
		d := gridDiff(reachGrid(a), reachGrid(b))
		c.add("reach set", d.want, d.got)
	}
	if a.Walkable != nil && b.Walkable != nil {
		d := gridDiff(routedAndCoarse(a), routedAndCoarse(b))
		c.add("routing graph", d.want, d.got)
	}
}

type verdict struct{ want, got string }

// gridDiff compares two texts line by line: the first line that differs (the
// column too, where both lines are as long) and how many lines differ. Equal
// texts give two equal strings.
func gridDiff(want, got string) verdict {
	if want == got {
		return verdict{}
	}
	wl, gl := strings.Split(want, "\n"), strings.Split(got, "\n")
	first, count := -1, 0
	for i := range max(len(wl), len(gl)) {
		var x, y string
		if i < len(wl) {
			x = wl[i]
		}
		if i < len(gl) {
			y = gl[i]
		}
		if x == y {
			continue
		}
		if first < 0 {
			first = i
		}
		count++
	}
	at := func(lines []string) string {
		if first >= len(lines) {
			return "<missing>"
		}
		return lines[first]
	}
	x, y := at(wl), at(gl)
	if len(x) == len(y) {
		for col := range len(x) {
			if x[col] != y[col] {
				return verdict{
					fmt.Sprintf("%q at row %d col %d, of %d differing rows", x[col], first, col, count),
					fmt.Sprintf("%q", y[col]),
				}
			}
		}
	}
	return verdict{
		fmt.Sprintf("row %d: %s (of %d differing rows, %d rows)", first, x, count, len(wl)),
		fmt.Sprintf("row %d: %s (%d rows)", first, y, len(gl)),
	}
}

func (c *comparison) fixtures(a, b *Scene) {
	ra, rb := readFixtures(a), readFixtures(b)
	fa, fb := ra.fixtures, rb.fixtures
	if ra.problem != "" || rb.problem != "" {
		// An office whose fixtures can't be listed is never the same office,
		// even when both can't.
		c.force("fixtures", unreadable(ra.problem), unreadable(rb.problem))
		return
	}
	c.length("fixture count", len(fa), len(fb))
	pairs := pairFixtures(fa, fb)
	matched := make([]bool, len(fb))
	for i, j := range pairs {
		if j < 0 {
			c.force(fmt.Sprintf("fixture %d", i), fixtureSummary(&fa[i]), unmatched)
			continue
		}
		matched[j] = true
		d := fixtureDiff(a.pack, b.pack, &fa[i], &fb[j])
		c.add(fmt.Sprintf("fixture %d", i), d.want, d.got)
	}
	for j := range fb {
		if !matched[j] {
			c.force(fmt.Sprintf("extra fixture %d", j), unmatched, fixtureSummary(&fb[j]))
		}
	}
	c.paintOrder(a.pack, fa, fb, pairs)
}

// unmatched is what a fixture that matches none is matched to.
const unmatched = "no fixture of its entry over its box"

// fixtureSummary is what a fixture is matched by: its entry, or the engine's
// kind, and its art box.
func fixtureSummary(f *Fixture) string { return fmt.Sprintf("%s over %v", fixtureName(f), f.Visual) }

// fixtureName is the entry f draws, or the engine's own kind.
func fixtureName(f *Fixture) string {
	switch {
	case f.Furniture != "":
		return f.Furniture
	case f.Kind == FixtureDoor:
		return "door"
	case f.Kind == FixtureNeonSign:
		return "neon sign"
	case f.Kind == FixtureClock:
		return "clock"
	}
	return fmt.Sprintf("kind %d", f.Kind)
}

// fixtureKey is what matches two fixtures: one name (fixtureName) and one box.
type fixtureKey struct {
	name string
	box  Bounds
}

// pairFixtures is, for each of a, the index of the fixture of b it matches, or
// -1: the first of b not yet matched of its name over its box.
func pairFixtures(a, b []Fixture) []int {
	free := map[fixtureKey][]int{}
	for j := range b {
		k := fixtureKey{fixtureName(&b[j]), b[j].Visual}
		free[k] = append(free[k], j)
	}
	pairs := make([]int, len(a))
	for i := range a {
		k := fixtureKey{fixtureName(&a[i]), a[i].Visual}
		pairs[i] = -1
		if js := free[k]; len(js) > 0 {
			pairs[i], free[k] = js[0], js[1:]
		}
	}
	return pairs
}

// paintOrder notes each two matched fixtures the painter could draw over one
// another that come in the other order in b: two backdrops, or two others
// whose PaintBoxes, by a's pack, overlap. A pair whose Backdrop differs is a difference of
// its own, and a backdrop and another paint in one order in both.
func (c *comparison) paintOrder(pack *art.Pack, fa, fb []Fixture, pairs []int) {
	for i, j := range pairs {
		if j < 0 || fa[i].Backdrop != fb[j].Backdrop {
			continue
		}
		for k := i + 1; k < len(fa); k++ {
			l := pairs[k]
			x, y := &fa[i], &fa[k]
			if l < 0 || y.Backdrop != fb[l].Backdrop || x.Backdrop != y.Backdrop || !x.Backdrop && !PaintBox(pack, x).Overlaps(PaintBox(pack, y)) {
				continue
			}
			if paintsBefore(x, i, y, k) != paintsBefore(&fb[j], j, &fb[l], l) {
				c.force(fmt.Sprintf("paint order of fixtures %d and %d", i, k), drawnOver(x, i, y, k), drawnOver(&fb[j], j, &fb[l], l))
			}
		}
	}
}

// PaintBox is the box the painter may draw f in, at any beat and whoever sits
// at it: its art box, grown for a desk by deskReach, and for an entry that
// steams by the column its steam rises in. Differences judges which fixtures
// the painter can draw over one another by it; a test in package paint holds
// the painter to it.
func PaintBox(pack *art.Pack, f *Fixture) Bounds {
	v := f.Visual
	switch {
	case f.Kind == FixtureDesk:
		r := deskReachSouth
		if f.Facing == art.North {
			r = deskReachNorth
		}
		return Bounds{v.X - r.left, v.Y - r.up, v.W + r.left + r.right, v.H + r.up}
	case steams(pack, f):
		return v.Union(steamBox(f))
	}
	return v
}

// deskReach is how far past its art box the painter may draw a desk, over it
// and to each side (internal/scene/paint: paintDesk). Its art stands a bezel
// over its row, 3 rows facing north and 1 facing any other way; its lamp lights
// 3 rows over the box and 3 columns out on the side its bulb hangs, east facing
// north and west facing any other way; the papers on it stand a column out on
// the other side; and the steam over a fresh cup rises to 12 rows over the box
// facing north, 14 facing any other way.
type deskReach struct{ up, left, right int }

var (
	deskReachNorth = deskReach{up: 12, left: 1, right: 3}
	deskReachSouth = deskReach{up: 14, left: 3, right: 1}
)

// steams reports whether the painter draws steam over f: a catalog entry with
// the steam trait drawn from its art, not by a painter of its own.
func steams(pack *art.Pack, f *Fixture) bool {
	if kindsThePainterReads[f.Kind] {
		return false
	}
	e := entryNamed(pack, f.Furniture)
	return e != nil && e.Painter == "" && e.Has(art.TraitSteam)
}

// entryNamed is the entry called name in pack's catalog: nil where the catalog
// has none, or where there is no pack.
func entryNamed(pack *art.Pack, name string) *art.Furniture {
	if pack == nil {
		return nil
	}
	return pack.Catalog()[name]
}

// Steam as the painter draws it (internal/scene/paint: steamSpout, paintSteam):
// it rises from a spout steamSpoutUp rows over the middle of the art's box,
// steamDXLarge columns from it over the large pantry counter's art and
// steamDXSmall over any other, a puff in the spout's column or the one east of
// it as it wiggles, from steamLow rows over the spout to steamHigh, past which
// it is too faint to draw. Neither the spout nor a puff goes above row 0 or
// west of column 0.
const (
	steamSpoutUp               = 2
	steamDXLarge, steamDXSmall = -2, 1
	steamLow, steamHigh        = 2, 14
	steamW                     = 2
)

// steamBox is the box the steam over f rises in.
func steamBox(f *Fixture) Bounds {
	dx := steamDXSmall
	if f.Piece == art.Pantry {
		dx = steamDXLarge
	}
	v := f.Visual
	spout := Point{max(v.X+v.W/2+dx, 0), max(v.Y+v.H/2-steamSpoutUp, 0)}
	top, bottom := max(spout.Y-steamHigh, 0), max(spout.Y-steamLow, 0)
	return Bounds{spout.X, top, steamW, bottom - top + 1}
}

// paintsBefore reports whether the painter draws a, fixture i of an office,
// before b, fixture k of it (internal/scene/paint: queueFixtures,
// sortDrawables): the backdrops first, in list order, then the rest by sort
// row, a fixture under the figures before one over them, then in list order.
func paintsBefore(a *Fixture, i int, b *Fixture, k int) bool {
	if a.Backdrop != b.Backdrop {
		return a.Backdrop
	}
	if a.Backdrop {
		return i < k
	}
	return cmp.Or(cmp.Compare(a.SortRow, b.SortRow), cmp.Compare(overFigures(a), overFigures(b)), cmp.Compare(i, k)) < 0
}

// overFigures is 1 for a fixture the painter draws over the figures it ties
// with, 0 for one it draws under them.
func overFigures(f *Fixture) int {
	if f.Tie == FixtureOver {
		return 1
	}
	return 0
}

// drawnOver says which of two fixtures of an office the painter draws over the
// other.
func drawnOver(a *Fixture, i int, b *Fixture, k int) string {
	if paintsBefore(a, i, b, k) {
		a, i, b, k = b, k, a, i
	}
	return fmt.Sprintf("fixture %d %s (row %d) over fixture %d %s (row %d)", i, fixtureName(a), a.SortRow, k, fixtureName(b), b.SortRow)
}

func unreadable(problem string) string {
	if problem == "" {
		return "readable"
	}
	return "unreadable: " + problem
}

// fixturesProblem is why s's fixtures can't be listed, "" where they can: an
// office Build made lists what it placed; one Compute made is rostered from its
// waypoints, each of which must name a piece.
func fixturesProblem(s *Scene) string {
	if s.built != nil {
		return ""
	}
	for i := range s.Waypoints {
		if s.Waypoints[i].Piece == nil {
			return fmt.Sprintf("waypoint %d has no piece", i)
		}
	}
	return ""
}

// readFixtures is s's fixtures, or why they can't be listed. Fixtures is called
// only where fixturesProblem finds none; the recover is a last net, and says
// what it caught.
type fixtureList struct {
	fixtures []Fixture
	problem  string
}

func readFixtures(s *Scene) fixtureList {
	if p := fixturesProblem(s); p != "" {
		return fixtureList{problem: p}
	}
	var out []Fixture
	problem := ""
	func() {
		defer func() {
			if r := recover(); r != nil {
				out, problem = nil, fmt.Sprintf("Fixtures panicked: %v", r)
			}
		}()
		out = s.Fixtures()
	}()
	return fixtureList{out, problem}
}

// kindsThePainterReads are the fixture kinds the painter tells apart: it draws
// each its own way, and every other kind by its catalog entry.
var kindsThePainterReads = map[FixtureKind]bool{FixtureDesk: true, FixtureDoor: true, FixtureNeonSign: true, FixtureClock: true}

// PainterReads reports whether the painter may read field, the name of one of
// Fixture's exported fields, of f (internal/scene/paint: frame.go, fixtures.go,
// piece.go); Differences compares a field of two matched fixtures only where it
// does of either. It never reads Station, Room, Item, Seat, FacesAway or
// HasPiece (it asks the entry whether it has a sprite). It reads Kind of a
// desk, the door, the neon sign and the clock, which it draws each its own way,
// and Waypoint of a busy entry, whose stop it asks. It reads Facing of a desk
// and of the meeting chair's painter; Piece of the door, a steaming entry (the
// spout) and an entry with neither sprite nor painter; At of a sprite pinned by
// its middle or flipped and of the side table's, island's and fish tank's
// painters. Every other field it may read. A test in package paint holds each
// field this calls unread to the painter's pixels.
func PainterReads(pack *art.Pack, f *Fixture, field string) bool {
	switch field {
	case "Station", "Room", "Item", "Seat", "FacesAway", "HasPiece":
		return false
	case "Kind":
		return kindsThePainterReads[f.Kind]
	case "Waypoint":
		return isBusy(pack, f.Furniture)
	case fieldFacing, fieldPiece, fieldAt:
		return drawnFrom(pack, f, field)
	}
	return true
}

// The Fixture fields the painter reads of some fixtures and not of others, by
// how it draws them (drawnFrom).
const (
	fieldFacing = "Facing"
	fieldPiece  = "Piece"
	fieldAt     = "At"
)

// drawnFrom reports whether the painter reads field, Facing, Piece or At, of
// f: by its kind where it draws the kind its own way, else by its entry's art.
// It reads all three of a fixture whose entry the catalog lacks, which it
// cannot draw.
func drawnFrom(pack *art.Pack, f *Fixture, field string) bool {
	switch f.Kind { //nolint:exhaustive // every other kind is drawn by its entry, below
	case FixtureDesk:
		return field == fieldFacing
	case FixtureDoor:
		return field == fieldPiece
	case FixtureNeonSign, FixtureClock:
		return false
	}
	e := entryNamed(pack, f.Furniture)
	switch {
	case e == nil:
		return true
	case e.Painter != "":
		return field == fieldFacing && e.Painter == "meeting_chair" ||
			field == fieldAt && slices.Contains([]string{"side_table", "kitchen_island", "fish_tank"}, e.Painter)
	case field == fieldFacing:
		return false
	case field == fieldPiece:
		return e.Has(art.TraitSteam) || !e.HasPiece && !e.HasSprite
	}
	return f.Pivot == PivotCenter || f.Flipped
}

// fixtureDiff is the fields of the two fixtures that differ, each as name=value,
// among those the painter reads of either (PainterReads), x by packX's catalog
// and y by packY's. Two equal fixtures give an empty verdict.
func fixtureDiff(packX, packY *art.Pack, x, y *Fixture) verdict {
	fx, fy := fixtureFields(x), fixtureFields(y)
	var wants, gots []string
	for i := range fx {
		name := fx[i].name
		if !PainterReads(packX, x, name) && !PainterReads(packY, y, name) {
			continue
		}
		if fx[i].text != fy[i].text {
			wants = append(wants, name+"="+fx[i].text)
			gots = append(gots, name+"="+fy[i].text)
		}
	}
	return verdict{strings.Join(wants, " "), strings.Join(gots, " ")}
}

// isBusy is whether the entry named furniture in pack's catalog has the busy
// trait; the engine's own fixtures (no name) have no entry.
func isBusy(pack *art.Pack, furniture string) bool {
	f := entryNamed(pack, furniture)
	return f != nil && f.Has(art.TraitBusy)
}

type fixtureField struct{ name, text string }

// fixtureFields is every exported field of f, by name, in declaration order.
func fixtureFields(f *Fixture) []fixtureField {
	v := reflect.ValueOf(*f)
	t := v.Type()
	var out []fixtureField
	for i := range t.NumField() {
		if t.Field(i).IsExported() {
			out = append(out, fixtureField{t.Field(i).Name, fmt.Sprint(v.Field(i).Interface())})
		}
	}
	return out
}

// fixtureLine is every exported field of f, by name, as text.
func fixtureLine(f *Fixture) string {
	fields := fixtureFields(f)
	parts := make([]string, 0, len(fields))
	for _, p := range fields {
		parts = append(parts, p.name+"="+p.text)
	}
	return strings.Join(parts, " ")
}

// maskGrid is one line per mask row, '.' walkable and '#' blocked; nothing
// where s has no mask.
func maskGrid(s *Scene) string {
	m := s.Walkable
	if m == nil {
		return ""
	}
	var b strings.Builder
	for y := range m.Height() {
		for x := range m.Width() {
			c := byte('#')
			if m.Walkable(x, y) {
				c = '.'
			}
			b.WriteByte(c)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// reachGrid is one line per mask row, 'r' where Reachable reaches the pixel;
// nothing where s has no mask or no reach set.
func reachGrid(s *Scene) string {
	m, r := s.Walkable, s.Reachable
	if m == nil || r == nil {
		return ""
	}
	var b strings.Builder
	for y := range m.Height() {
		for x := range m.Width() {
			c := byte('.')
			if r.Reaches(Point{x, y}) {
				c = 'r'
			}
			b.WriteByte(c)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// routedAndCoarse is the mask's routed area and its coarse graph as route reads
// them: for every coarse cell, row by row, whether it is walkable, its anchor
// and its neighbors in step order. The graph's per-cell pixel pieces are
// unexported and not printed directly; the walkable flag and the anchor are
// derived from them. Nothing where s has no mask.
func routedAndCoarse(s *Scene) string {
	m := s.Walkable
	if m == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%v\n", m.Routed())
	dims := CellDims(m)
	fmt.Fprintf(&b, "Coarse %v\n", dims)
	for cy := range dims.H {
		for cx := range dims.W {
			fmt.Fprintf(&b, "cell %d,%d walkable %t anchor %v steps", cx, cy, CellWalkable(m, cx, cy), CellAnchor(m, cx, cy))
			for _, st := range m.Coarse().Neighbors(Cell{cx, cy}) {
				fmt.Fprintf(&b, " %d,%d,%t", st.Cell.X, st.Cell.Y, st.Diagonal)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// deskOrigins is the first, middle and last desk's top-left: where the digest
// asks Stand and Approach to start from.
func deskOrigins(s *Scene) []Point {
	n := len(s.HomeDesks)
	if n == 0 {
		return nil
	}
	return []Point{s.HomeDesks[0].At, s.HomeDesks[n/2].At, s.HomeDesks[n-1].At}
}
