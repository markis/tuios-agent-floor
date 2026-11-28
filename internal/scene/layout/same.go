package layout

import (
	"fmt"
	"reflect"
	"strings"

	"tuios-office/internal/scene/art"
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
// can see, in a fixed order; nil where they are the same office. It compares
// what digest prints, except the fixture fields nothing outside layout reads
// (see sameFixture), and copes with a half-built scene.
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
	n := c.length("fixture count", len(fa), len(fb))
	for i := range n {
		d := fixtureDiff(&fa[i], &fb[i])
		c.add(fmt.Sprintf("fixture %d", i), d.want, d.got)
	}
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

// kindsThePainterReads are the fixture kinds something outside layout tells
// apart; no other kind is compared.
var kindsThePainterReads = map[FixtureKind]bool{FixtureDesk: true, FixtureDoor: true, FixtureNeonSign: true, FixtureClock: true}

// fixtureDiff is the fields of the two fixtures that differ, each as name=value,
// among those a reader outside layout uses: all but Kind, Station, Room, Item,
// Seat and FacesAway; Kind where either is a kind the painter reads; Waypoint
// where either's catalog entry is busy. Two equal fixtures give an empty verdict.
func fixtureDiff(x, y *Fixture) verdict {
	fx, fy := fixtureFields(x), fixtureFields(y)
	busy := isBusy(x.Furniture) || isBusy(y.Furniture)
	kind := kindsThePainterReads[x.Kind] || kindsThePainterReads[y.Kind]
	var wants, gots []string
	for i := range fx {
		name := fx[i].name
		switch name {
		case "Station", "Room", "Item", "Seat", "FacesAway":
			continue
		case "Kind":
			if !kind {
				continue
			}
		case "Waypoint":
			if !busy {
				continue
			}
		}
		if fx[i].text != fy[i].text {
			wants = append(wants, name+"="+fx[i].text)
			gots = append(gots, name+"="+fy[i].text)
		}
	}
	return verdict{strings.Join(wants, " "), strings.Join(gots, " ")}
}

// isBusy is whether the catalog entry named furniture has the busy trait; the
// engine's own fixtures (no name) have no entry.
func isBusy(furniture string) bool {
	f := art.BundledFurniture()[furniture]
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
