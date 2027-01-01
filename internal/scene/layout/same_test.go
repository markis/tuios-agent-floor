package layout

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func TestAnOfficeIsTheSameAsItself(t *testing.T) {
	for _, v := range goldenViewports() {
		for floor := range goldenFloors {
			s, ok := Compute(worldtest.Office().Pack, v, nil, FloorSeed(floor))
			if !ok {
				continue
			}
			again, _ := Compute(worldtest.Office().Pack, v, nil, FloorSeed(floor))
			if d := Differences(s, s); d != nil {
				t.Fatalf("%v floor %d differs from itself: %v", v, floor, d)
			}
			if d := Differences(s, again); d != nil {
				t.Fatalf("%v floor %d differs from its recomputation: %v", v, floor, d)
			}
		}
	}
}

func TestDifferencesCopeWithHalfBuiltScenes(t *testing.T) {
	full := computedFloor(t)
	half := computedFloor(t)
	half.Walkable, half.Reachable = nil, nil
	// A scene has its pack (Scene.Room); two empty ones with it are alike.
	empty, alsoEmpty := (&Scene{}).WithPack(worldtest.Office().Pack), (&Scene{}).WithPack(worldtest.Office().Pack)
	if d := Differences(empty, alsoEmpty); d != nil {
		t.Errorf("two empty scenes differ: %v", d)
	}
	if d := Differences(half, half); d != nil {
		t.Errorf("a half-built scene differs from itself: %v", d)
	}
	if d := Differences(nil, nil); d != nil {
		t.Errorf("two nil scenes differ: %v", d)
	}
	for name, d := range map[string][]Difference{
		"nil against a scene":  Differences(nil, full),
		"a scene against nil":  Differences(full, nil),
		"no mask against one":  Differences(half, full),
		"a mask against none":  Differences(full, half),
		"empty against a full": Differences(&Scene{}, full),
	} {
		if len(d) == 0 {
			t.Errorf("%s: no difference", name)
		}
	}
	// Fixtures cannot be listed for a scene with a waypoint that has no piece.
	// Where both are so, they are still not the same office: nothing about
	// their fixtures was compared.
	noPiece, alsoNoPiece := computedFloor(t), computedFloor(t)
	noPiece.Waypoints[0].Piece = nil
	alsoNoPiece.Waypoints[0].Piece = nil
	for name, d := range map[string][]Difference{
		"one scene without a piece":   Differences(noPiece, full),
		"both scenes without a piece": Differences(noPiece, alsoNoPiece),
	} {
		if !slices.ContainsFunc(d, func(x Difference) bool {
			return x.Part == "fixtures" && strings.Contains(x.Got+x.Want, "unreadable: waypoint 0 has no piece")
		}) {
			t.Errorf("%s: no difference says the fixtures are unreadable: %v", name, d)
		}
	}
}

// mutation is one change to a scene and the Part a Difference must name for it,
// "" for a change Differences must not see. Where count is above 0, it is how
// many differences the change gives. Where both is set, it is done to both
// scenes first, so the change starts from a scene both share.
type mutation struct {
	name   string
	part   string
	count  int
	both   func(*Scene)
	mutate func(*Scene)
}

// withFixtures is a mutation of s's fixtures: Fixtures() is rebuilt from the
// scene unless built is set, so the change is kept in built.
func withFixtures(change func(fs []Fixture)) func(*Scene) {
	return func(s *Scene) {
		fixtures := s.Fixtures()
		change(fixtures)
		s.built = fixtures
	}
}

// bumped changes the value of v a little: a number up, a flag over, a name
// longer, a struct in its first field.
func bumped(v reflect.Value) {
	switch v.Kind() { //nolint:exhaustive // the kinds Fixture's fields have; any other panics below
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(v.Int() + 1)
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.String:
		v.SetString(v.String() + "x")
	case reflect.Struct:
		bumped(v.Field(0))
	default:
		panic("bumped: no rule for " + v.Kind().String())
	}
}

// reachWithACellOut is a copy of r with its first reachable coarse cell cut.
func reachWithACellOut(r *ReachSet) *ReachSet {
	grid := pix.NewGrid(r.grid.W(), r.grid.H(), false)
	copy(grid.Cells(), r.grid.Cells())
	for i, on := range grid.Cells() {
		if on {
			grid.Set(i%grid.W(), i/grid.W(), false)
			break
		}
	}
	return &ReachSet{grid: grid, origin: r.origin}
}

// fixtureFieldMutations is mutations of every exported field of Fixture, two a
// field: on a fixture the painter reads it of (PainterReads), which Differences
// must name, and on one it does not, which it must not; the third fixture, a
// doormat, where it is either, else the first catalog piece that is (the
// engine's are matched by their kind). The five fields it never reads, and
// HasPiece, have no first; Kind is read of a desk, Waypoint of a busy piece,
// Facing of a desk, Piece of a steaming counter and At of a piece pinned by its
// middle. A moved box or another entry leaves the fixture matching none on
// either side: two differences.
func fixtureFieldMutations(t *testing.T) []mutation {
	t.Helper()
	fixtures := computedFloor(t).Fixtures()
	var out []mutation
	for _, field := range reflect.VisibleFields(reflect.TypeFor[Fixture]()) {
		if !field.IsExported() {
			continue
		}
		name := field.Name
		for _, read := range []bool{true, false} {
			i := 3
			if PainterReads(worldtest.Office().Pack, &fixtures[i], name) != read {
				i = slices.IndexFunc(fixtures, func(f Fixture) bool {
					return f.Furniture != "" && PainterReads(worldtest.Office().Pack, &f, name) == read
				})
			}
			if i < 0 {
				continue
			}
			m := mutation{name: fmt.Sprintf("fixture field %s, read %t", name, read), count: 1}
			if read {
				m.part = fmt.Sprintf("fixture %d", i)
			}
			if name == "Visual" || name == "Furniture" {
				m.count = 2
			}
			m.mutate = withFixtures(func(fs []Fixture) {
				f := reflect.ValueOf(&fs[i]).Elem().FieldByName(name)
				if name == "Kind" {
					f.SetInt(int64(FixtureLoungeRug))
					return
				}
				bumped(f)
			})
			out = append(out, m)
		}
	}
	return out
}

// couchBesideTable is the index of the lounge couch among fixtures, which
// today's roster lists straight before its side table; it panics where there is
// no such couch.
func couchBesideTable(fixtures []Fixture) int {
	couch := slices.IndexFunc(fixtures, func(f Fixture) bool { return f.Furniture == loungeCouchEntry })
	if couch < 0 || couch+1 >= len(fixtures) || fixtures[couch+1].Furniture != CatalogName(LoungeSideTable) {
		panic("no lounge couch with its side table after it")
	}
	return couch
}

// orderMutations are changes to the fixtures' order. Two fixtures swapped are
// another office where they overlap and tie, as the painter then draws them in
// list order, and two backdrops swapped are; two that do not overlap, swapped,
// are the same office. On computedFloor the couch and its side table are side
// by side and sort on one row; the first two backdrops are the pantry's mat and
// the island's. The indices are found, not kept: the fixtures before them move
// as the office does.
func orderMutations(t *testing.T) []mutation {
	t.Helper()
	base := computedFloor(t).Fixtures()
	c := couchBesideTable(base)
	backdrop := func() (int, int) {
		first := -1
		for i := range base {
			if !base[i].Backdrop {
				continue
			}
			if first < 0 {
				first = i
				continue
			}
			return first, i
		}
		t.Fatal("computedFloor has fewer than two backdrops")
		return 0, 0
	}
	firstBackdrop, secondBackdrop := backdrop()
	swap := func(list []Fixture) {
		ci := couchBesideTable(list)
		s := ci + 1
		list[ci], list[s] = list[s], list[ci]
	}
	// overlapping moves the side table onto the couch, on its row and tie.
	overlapping := func(list []Fixture) {
		ci := couchBesideTable(list)
		s := ci + 1
		couch := list[ci].Visual
		list[s].Visual = Bounds{couch.X + 2, couch.Y + 1, list[s].Visual.W, list[s].Visual.H}
		list[s].SortRow, list[s].Tie = list[ci].SortRow, list[ci].Tie
	}
	backdrops := func(list []Fixture) {
		list[firstBackdrop], list[secondBackdrop] = list[secondBackdrop], list[firstBackdrop]
	}
	return []mutation{
		{
			name: "two fixtures that overlap and tie, swapped",
			part: fmt.Sprintf("paint order of fixtures %d and %d", c, c+1), count: 1,
			both: withFixtures(overlapping), mutate: withFixtures(swap),
		},
		{name: "two fixtures that do not overlap, swapped", mutate: withFixtures(swap)},
		{
			name:  "two backdrops swapped",
			part:  fmt.Sprintf("paint order of fixtures %d and %d", firstBackdrop, secondBackdrop),
			count: 1, mutate: withFixtures(backdrops),
		},
	}
}

func scalarMutations() []mutation {
	return []mutation{
		{name: "BufW", part: "BufW", mutate: func(s *Scene) { s.BufW++ }},
		{name: "BufH", part: "BufH", mutate: func(s *Scene) { s.BufH++ }},
		{name: "Inner", part: "Inner", mutate: func(s *Scene) { s.Inner.W++ }},
		{name: "TopMargin", part: "TopMargin", mutate: func(s *Scene) { s.TopMargin++ }},
		{name: "Door", part: "Door", mutate: func(s *Scene) { s.Door.X++ }},
		{name: "DoorThreshold", part: "DoorThreshold", mutate: func(s *Scene) { s.DoorThreshold.X++ }},
		{name: "the lane", part: "Lane", mutate: func(s *Scene) { s.Lane.X++ }},
	}
}

func sceneMutations(t *testing.T) []mutation {
	t.Helper()
	n := len(computedFloor(t).Fixtures())
	return []mutation{
		{name: "a desk moved", part: "desk 0", mutate: func(s *Scene) { s.HomeDesks[0].At.X++ }},
		{name: "a desk turned", part: "desk 0", mutate: func(s *Scene) {
			if s.HomeDesks[0].Facing == art.South {
				s.HomeDesks[0].Facing = art.North
			} else {
				s.HomeDesks[0].Facing = art.South
			}
		}},
		{name: "a waypoint moved", part: "waypoint 0", mutate: func(s *Scene) { s.Waypoints[0].Pos.X++ }},
		{name: "a waypoint's piece swapped", part: "waypoint 0", mutate: func(s *Scene) { s.Waypoints[0].Piece = otherPiece(s, 0) }},
		{name: "a waypoint's group", part: "waypoint 0", mutate: func(s *Scene) { s.Waypoints[0].Group++ }},
		{name: "a wander weight", part: "wander zone 0", mutate: func(s *Scene) { s.WanderZones[0].Weight++ }},
		{name: "a lamp", part: "lamp 0", mutate: func(s *Scene) { s.Lamps[0].X++ }},
		{name: "a wall piece's run", part: "wall piece 0", mutate: func(s *Scene) { s.WallPieces[0].End++ }},
		{name: "a mask cell", part: "mask", mutate: func(s *Scene) { s.Walkable = maskWithCellFlipped(s.Walkable, 40, 60) }},
		{name: "the reach set alone", part: "reach set", mutate: func(s *Scene) { s.Reachable = reachWithACellOut(s.Reachable) }},
		{name: "the routing graph alone", part: "routing graph", mutate: func(s *Scene) { s.Walkable = sameOpenOtherRouted(s.Walkable) }},
		{name: "a fixture removed", part: "fixture 3", count: 2, mutate: func(s *Scene) { s.built = slices.Delete(s.Fixtures(), 3, 4) }},
		{name: "a fixture added", part: fmt.Sprintf("extra fixture %d", n), count: 2, mutate: func(s *Scene) {
			fixtures := s.Fixtures()
			s.built = slices.Concat(fixtures, fixtures[len(fixtures)-1:])
		}},
	}
}

func TestADifferenceIsNamed(t *testing.T) {
	cases := slices.Concat(scalarMutations(), sceneMutations(t), orderMutations(t), fixtureFieldMutations(t))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			base, mutated := computedFloor(t), computedFloor(t)
			if c.both != nil {
				c.both(base)
				c.both(mutated)
			}
			c.mutate(mutated)
			if digest(base) == digest(mutated) {
				t.Fatal("the digest does not see this change, so the case proves nothing")
			}
			d := Differences(base, mutated)
			parts := make([]string, len(d))
			for i := range d {
				parts[i] = d[i].Part
			}
			switch {
			case c.part == "":
				if d != nil {
					t.Errorf("a change the painter draws nothing of is compared: %v", d)
				}
			case !slices.Contains(parts, c.part):
				t.Errorf("no difference names %q: %v", c.part, d)
			case c.count > 0 && len(d) != c.count:
				t.Errorf("want %d differences, got %v", c.count, d)
			}
		})
	}
}

// maskWithCellFlipped is a copy of m with the pixel (x, y) the other way.
func maskWithCellFlipped(m *Mask, x, y int) *Mask {
	b := NewMaskBuilder(m.Width(), m.Height(), m.Routed())
	for py := range m.Height() {
		for px := range m.Width() {
			if m.Walkable(px, py) == (px == x && py == y) {
				b.MarkBlocked(px, py, 1, 1, 0)
			}
		}
	}
	return b.Freeze()
}

// Every field the painter reads of no fixture, and every field of a fixture it
// does not read of that one, changed on every fixture at once, leaves the same
// office; so does the order of fixtures that neither overlap nor are backdrops.
func TestWhatTheComparisonIgnoresIsIgnored(t *testing.T) {
	a, b := computedFloor(t), computedFloor(t)
	fa, fb := a.Fixtures(), b.Fixtures()
	changed := map[string]int{}
	for i := range fb {
		f := &fb[i]
		f.Room++
		f.Item++
		f.Seat++
		f.Station++
		f.FacesAway = !f.FacesAway
		f.HasPiece = !f.HasPiece
		if !PainterReads(worldtest.Office().Pack, f, "Kind") {
			f.Kind = FixtureLoungeRug
			if fa[i].Kind == FixtureLoungeRug {
				f.Kind = FixtureLoungeCouch
			}
		}
		for field, change := range map[string]func(){
			"Waypoint": func() { f.Waypoint += 7 },
			"Facing":   func() { f.Facing = (f.Facing + 1) % 4 },
			"Piece":    func() { f.Piece = (f.Piece + 1) % art.Piece(5) },
			"At":       func() { f.At = Point{f.At.X + 3, f.At.Y - 2} },
		} {
			if !PainterReads(worldtest.Office().Pack, &fa[i], field) {
				change()
				changed[field]++
			}
		}
	}
	// The desk chairs, last and side by side, overlap none of each other.
	chairs := slices.IndexFunc(fa, func(f Fixture) bool { return f.Kind == FixtureDeskChair })
	if chairs < 0 || slices.ContainsFunc(fa[chairs:], func(f Fixture) bool { return f.Kind != FixtureDeskChair }) {
		t.Fatal("premise: the desk chairs come last")
	}
	slices.Reverse(fb[chairs:])
	b.built = fb
	for _, field := range []string{"Waypoint", "Facing", "Piece", "At"} {
		if changed[field] == 0 {
			t.Errorf("premise: no fixture's %s goes unread, so none was changed", field)
		}
	}
	if d := Differences(a, b); d != nil {
		t.Errorf("what the painter draws nothing of is compared: %v", d[:min(len(d), 5)])
	}
	fb[0].Kind = FixtureDoor
	if fa[0].Kind != FixtureDoor && len(Differences(a, b)) == 0 {
		t.Error("a Kind the painter reads is not compared")
	}
}

// Two fixtures that tie paint in list order, so swapped they are another office
// where what the painter draws of them meets, though their art boxes do not:
// a fixture in the steam over the pantry counter, which rises to 16 rows over
// its box's middle, or in the light of a desk's lamp, which reaches 3 columns
// east of a desk facing north. One just past that reach, swapped, is the same
// office. The fixture is the side table, moved next to the other in the list
// and given its row and tie, so a swap changes the order of those two alone.
func TestFixturesWhosePaintMeetsAreOrdered(t *testing.T) {
	steams := func(f Fixture) bool {
		e := worldtest.Office().Pack.Catalog()[f.Furniture]
		return e != nil && e.Has(art.TraitSteam)
	}
	northDesk := func(f Fixture) bool { return f.Kind == FixtureDesk && f.Facing == art.North }
	// overCounter is a box 5 wide over the counter's middle, its bottom row up.
	overCounter := func(up int) func(Bounds) Bounds {
		return func(b Bounds) Bounds {
			mid := Point{b.X + b.W/2, b.Y + b.H/2}
			return Bounds{mid.X - 2, mid.Y - up - 1, 5, 2}
		}
	}
	// eastOfDesk is a box as tall as the desk's, its west column right of it.
	eastOfDesk := func(right int) func(Bounds) Bounds {
		return func(b Bounds) Bounds { return Bounds{b.Right() + right, b.Y, 3, b.H} }
	}
	for _, c := range []struct {
		name  string
		by    func(Fixture) bool
		box   func(Bounds) Bounds
		meets bool
	}{
		{"in the counter's steam, over its box", steams, overCounter(10), true},
		{"over the counter's steam", steams, overCounter(17), false},
		{"in a desk's lamp light, east of its box", northDesk, eastOfDesk(0), true},
		{"east of a desk's lamp light", northDesk, eastOfDesk(3), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var at int
			besideIt := func(fs []Fixture) []Fixture {
				side := couchBesideTable(fs) + 1
				moved := fs[side]
				fs = slices.Delete(fs, side, side+1)
				at = slices.IndexFunc(fs, c.by)
				if at < 0 {
					t.Fatal("premise: the floor has the fixture")
				}
				moved.Visual = c.box(fs[at].Visual)
				moved.SortRow, moved.Tie = fs[at].SortRow, fs[at].Tie
				return slices.Insert(fs, at+1, moved)
			}
			a, b := computedFloor(t), computedFloor(t)
			a.built = besideIt(a.Fixtures())
			if a.built[at].Visual.Overlaps(a.built[at+1].Visual) {
				t.Fatal("premise: the two art boxes do not meet")
			}
			fb := besideIt(b.Fixtures())
			fb[at], fb[at+1] = fb[at+1], fb[at]
			b.built = fb
			d := Differences(a, b)
			part := fmt.Sprintf("paint order of fixtures %d and %d", at, at+1)
			switch {
			case c.meets && (len(d) != 1 || d[0].Part != part):
				t.Errorf("want one difference, %q: %v", part, d)
			case !c.meets && d != nil:
				t.Errorf("fixtures whose paint does not meet are ordered: %v", d)
			}
		})
	}
}

func TestADifferenceListIsBounded(t *testing.T) {
	defer func(old int) { maxDifferences = old }(maxDifferences)
	maxDifferences = 5
	a, b := computedFloor(t), computedFloor(t)
	fixtures := b.Fixtures()
	for i := range fixtures {
		fixtures[i].SortRow++
	}
	b.built = fixtures
	for i := range b.Lamps {
		b.Lamps[i].X++
	}
	for i := range b.Waypoints {
		b.Waypoints[i].Group++
		b.Waypoints[i].Pos.X++
	}
	for i := range b.HomeDesks {
		b.HomeDesks[i].At.Y++
	}
	b.Walkable = maskWithCellFlipped(b.Walkable, 40, 60)
	d := Differences(a, b)
	if len(d) > 6*(maxDifferences+1) {
		t.Fatalf("got %d differences", len(d))
	}
	more := 0
	for _, x := range d {
		if strings.HasPrefix(x.Part, "more ") && strings.Contains(x.Got, "more differences") {
			more++
		}
	}
	if more == 0 {
		t.Error("no section hit its cap, so the case proves nothing")
	}
	for _, part := range []string{"mask", "fixture 0", "waypoint 0", "desk 0", "lamp 0"} {
		if !slices.ContainsFunc(d, func(x Difference) bool { return x.Part == part }) {
			t.Errorf("%q is lost behind a cap", part)
		}
	}
}

// layoutPackage is the import path of this package.
const layoutPackage = "tuios-agent-floor/internal/scene/layout"

// moduleRoot is the directory with go.mod above this package's.
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the package")
		}
		dir = parent
	}
}

// fixtureKindNames are the constants of layout's FixtureKind.
func fixtureKindNames(t *testing.T) map[string]bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "fixtures.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.CONST || !declaresKind(d) {
			continue
		}
		for _, spec := range d.Specs {
			for _, n := range spec.(*ast.ValueSpec).Names {
				kinds[n.Name] = true
			}
		}
	}
	if !kinds["FixtureDesk"] || !kinds["FixtureClock"] {
		t.Fatalf("found no FixtureKind enum: %v", kinds)
	}
	return kinds
}

func declaresKind(d *ast.GenDecl) bool {
	for _, spec := range d.Specs {
		if id, ok := spec.(*ast.ValueSpec).Type.(*ast.Ident); ok && id.Name == "FixtureKind" {
			return true
		}
	}
	return false
}

// fixtureFieldsLeftOut are the Fixture fields Differences compares of no
// fixture and the scan holds every reader outside layout off. HasPiece is
// compared of none either, but the painter names an entry's HasPiece, which a
// scan by name cannot tell from a fixture's; the paint package's test holds it
// to the pixels instead.
var fixtureFieldsLeftOut = map[string]bool{"Station": true, "Room": true, "Item": true, "Seat": true, "FacesAway": true}

// kindsComparedOutside are the FixtureKind constants Differences compares and
// so a reader outside layout may name.
var kindsComparedOutside = map[string]bool{"FixtureDesk": true, "FixtureDoor": true, "FixtureClock": true}

// A selector of a left-out field is only told to be a Fixture's by the file it is
// in: one that imports layout and handles fixtures (layout.Fixture or a
// .Fixtures() call). A call is no field read, so a method of that name, the
// scene's Room(), is not one, nor is a name another package exports, art.Room.
// No such file today selects one of the names from anything else but a
// Fixture, so there is no exception to list.
func TestWhatTheComparisonLeavesOutNobodyReads(t *testing.T) {
	kinds := fixtureKindNames(t)
	files, handlers := 0, 0
	walkSources(t, func(rel string, fset *token.FileSet, f *ast.File) {
		files++
		reads, handles := fixtureReads(f, kinds)
		if handles {
			handlers++
		}
		for _, sel := range reads {
			t.Errorf("%s:%d reads %s, which Differences leaves out", rel, fset.Position(sel.Pos()).Line, sel.Sel.Name)
		}
	})
	if files == 0 || handlers == 0 {
		t.Fatalf("parsed %d files, %d of them handling fixtures: the scan finds nothing", files, handlers)
	}
}

// walkSources parses every non-test Go file under internal/ and cmd/ outside
// this package and testdata, and calls visit with each.
func walkSources(t *testing.T, visit func(rel string, fset *token.FileSet, f *ast.File)) {
	t.Helper()
	root := moduleRoot(t)
	fset := token.NewFileSet()
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			switch {
			case d.IsDir() && (rel == "internal/scene/layout" || d.Name() == "testdata"):
				return filepath.SkipDir
			case d.IsDir() || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go"):
				return nil
			}
			f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			visit(rel, fset, f)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// layoutNameIn is the name f gives the layout package, "" where it does not
// import it.
func layoutNameIn(f *ast.File) string {
	for _, spec := range f.Imports {
		if strings.Trim(spec.Path.Value, "\"`") != layoutPackage {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name
		}
		return path.Base(layoutPackage)
	}
	return ""
}

// fixtureReads is every selector in f that reads what Differences leaves out of
// a fixture, and whether f handles fixtures at all.
func fixtureReads(f *ast.File, kinds map[string]bool) ([]*ast.SelectorExpr, bool) {
	layoutName := layoutNameIn(f)
	if layoutName == "" {
		return nil, false
	}
	sels, called := selectorsIn(f), calledIn(f)
	fromLayout := func(sel *ast.SelectorExpr) bool {
		x, ok := sel.X.(*ast.Ident)
		return ok && x.Name == layoutName
	}
	var reads []*ast.SelectorExpr
	handles := false
	for _, sel := range sels {
		if sel.Sel.Name == "Fixtures" || fromLayout(sel) && sel.Sel.Name == "Fixture" {
			handles = true
		}
	}
	for _, sel := range sels {
		name := sel.Sel.Name
		switch {
		case fromLayout(sel) && kinds[name] && !kindsComparedOutside[name]:
			reads = append(reads, sel)
		case handles && fixtureFieldsLeftOut[name] && !called[sel] && !fromAPackage(f, sel):
			reads = append(reads, sel)
		}
	}
	return reads, handles
}

// selectorsIn is every selector in f.
func selectorsIn(f *ast.File) []*ast.SelectorExpr {
	var sels []*ast.SelectorExpr
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			sels = append(sels, sel)
		}
		return true
	})
	return sels
}

// calledIn is the selectors in f a call calls: methods and functions, no field.
func calledIn(f *ast.File) map[*ast.SelectorExpr]bool {
	called := map[*ast.SelectorExpr]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
				called[sel] = true
			}
		}
		return true
	})
	return called
}

// fromAPackage reports whether sel names what a package f imports exports.
func fromAPackage(f *ast.File, sel *ast.SelectorExpr) bool {
	x, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	for _, spec := range f.Imports {
		name := path.Base(strings.Trim(spec.Path.Value, "\"`"))
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name == x.Name {
			return true
		}
	}
	return false
}

func TestTheScanSeesWhatItLooksFor(t *testing.T) {
	src := `package p
import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)
func g(*art.Room) {}
func f(s *layout.Scene) bool {
	for _, fx := range s.Fixtures() {
		if fx.Room > 0 || fx.Kind == layout.FixtureStation || fx.Kind == layout.FixtureDoor || s.Room().TrimH > 0 {
			return true
		}
	}
	return false
}`
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	reads, handles := fixtureReads(f, fixtureKindNames(t))
	if !handles || len(reads) != 2 {
		t.Errorf("handles %t, reads %d selectors, want true and 2 (Room, FixtureStation; not the call Room() nor art.Room)", handles, len(reads))
	}
}

// fixtureLister is the one package outside layout that may list an office's
// fixtures.
const fixtureLister = "internal/scene/paint"

// Differences compares two offices' fixtures by what the painter draws of them
// (PainterReads, PaintBox), which holds only while the painter is the one
// reader of the fixture list outside this package: no non-test file elsewhere
// calls Fixtures. Scene's is the one method of that name in the module, so a
// call of it by name, whatever it is called on, is a call of Scene's; a second
// one declared fails here too, as the scan could then no longer tell them
// apart.
func TestOnlyThePainterListsTheFixtures(t *testing.T) {
	painter := 0
	walkSources(t, func(rel string, fset *token.FileSet, f *ast.File) {
		calls, decls := fixturesCalls(f)
		for _, d := range decls {
			t.Errorf("%s:%d declares a method Fixtures, which the scan cannot tell from Scene's", rel, fset.Position(d.Pos()).Line)
		}
		for _, call := range calls {
			if path.Dir(rel) == fixtureLister {
				painter++
				continue
			}
			t.Errorf("%s:%d lists an office's fixtures, which only the painter may: Differences compares them by what it draws",
				rel, fset.Position(call.Pos()).Line)
		}
	})
	if painter == 0 {
		t.Fatal("the scan finds not even the painter's call")
	}
}

// fixturesCalls is every call in f of a method called Fixtures, with no
// arguments, and every method of that name f declares.
func fixturesCalls(f *ast.File) ([]*ast.CallExpr, []*ast.FuncDecl) {
	var calls []*ast.CallExpr
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Fixtures" && len(call.Args) == 0 {
				calls = append(calls, call)
			}
		}
		return true
	})
	var decls []*ast.FuncDecl
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil && fn.Name.Name == "Fixtures" {
			decls = append(decls, fn)
		}
	}
	return calls, decls
}

func TestTheFixturesScanSeesWhatItLooksFor(t *testing.T) {
	src := `package p
import "tuios-agent-floor/internal/scene/paint"
type office struct{}
func (office) Fixtures() int { return 0 }
func f(ctx *paint.Context) int {
	return len(ctx.Scene.Fixtures()) + len(scene().Fixtures())
}`
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if calls, decls := fixturesCalls(f); len(calls) != 2 || len(decls) != 1 {
		t.Errorf("found %d calls and %d declarations, want 2 and 1", len(calls), len(decls))
	}
}

func TestTheDigestAndTheComparisonAgree(t *testing.T) {
	r := rng.NewStream(20261128)
	intn := func(n int) int { return int(r.Draw() % uint64(n)) }
	// pick is a computed scene and a way to compute it again.
	pick := func() (*Scene, func() *Scene) {
		for {
			v, seed := goldenViewports()[intn(len(goldenViewports()))], FloorSeed(intn(goldenFloors))
			if s, ok := Compute(worldtest.Office().Pack, v, nil, seed); ok {
				return s, func() *Scene { again, _ := Compute(worldtest.Office().Pack, v, nil, seed); return again }
			}
		}
	}
	mutations := slices.Concat(scalarMutations(), sceneMutations(t), orderMutations(t), fixtureFieldMutations(t))
	// check holds: no Difference means b's fixtures are a's, reordered without
	// changing what paints over what, and equal digests once that order and what
	// is left out are blanked.
	check := func(what string, a, b *Scene) bool {
		if d := Differences(a, b); d != nil {
			return false
		}
		blank := blankedLeftOut(t, what, a, b)
		if digest(blank[0]) != digest(blank[1]) {
			t.Fatalf("%s: Differences says the same office, the digests differ", what)
		}
		return true
	}
	pairsSame, mutatedSame, mutated := 0, 0, 0
	for range 200 {
		a, _ := pick()
		b, _ := pick()
		if check("two floors", a, b) {
			pairsSame++
		}
	}
	for range 400 {
		m := mutations[intn(len(mutations))]
		a, again := pick()
		b := again()
		if m.both != nil && (!applied(a, m.both) || !applied(b, m.both)) {
			continue
		}
		if !applied(b, m.mutate) {
			continue
		}
		mutated++
		if check(m.name, a, b) {
			mutatedSame++
		}
	}
	t.Logf("%d of 200 pairs, %d of %d mutations left the offices the same", pairsSame, mutatedSame, mutated)
	if mutated < 100 {
		t.Errorf("only %d mutations applied", mutated)
	}
}

// applied runs mutate on s and says whether it could: a scene may lack what the
// change needs (no lamp to move).
func applied(s *Scene, mutate func(*Scene)) bool {
	ok := false
	func() {
		defer func() { _ = recover() }()
		mutate(s)
		ok = true
	}()
	return ok
}

// blankedLeftOut is copies of a and b, which Differences finds the same office,
// whose fixtures say nothing of what it leaves out: b's in a's order, each with
// the one of a it matches (matchedIn), and of each pair the fields the painter
// reads of neither (PainterReads) zero. It fails t where b's fixtures are no
// reordering of a's, or where the reordering changes what paints over what
// (wantSamePaintOrder).
func blankedLeftOut(t *testing.T, what string, a, b *Scene) [2]*Scene {
	t.Helper()
	pack := worldtest.Office().Pack
	ca, cb := *a, *b
	fa, fb := a.Fixtures(), b.Fixtures()
	match := matchedIn(t, what, fa, fb)
	wantSamePaintOrder(t, what, fa, fb, match)
	ordered := make([]Fixture, len(fb))
	fields := reflect.VisibleFields(reflect.TypeFor[Fixture]())
	for i, j := range match {
		ordered[i] = fb[j]
		// Which fields go unread is asked of the fixtures as they are, before any
		// is zeroed: a zeroed Kind is a desk's.
		var unread []reflect.StructField
		for _, field := range fields {
			if field.IsExported() && !PainterReads(pack, &fa[i], field.Name) && !PainterReads(pack, &ordered[i], field.Name) {
				unread = append(unread, field)
			}
		}
		x, y := reflect.ValueOf(&fa[i]).Elem(), reflect.ValueOf(&ordered[i]).Elem()
		for _, field := range unread {
			x.FieldByIndex(field.Index).SetZero()
			y.FieldByIndex(field.Index).SetZero()
		}
	}
	ca.built, cb.built = fa, ordered
	return [2]*Scene{&ca, &cb}
}

// matchedIn is, for each of fa, the index of the fixture of fb it matches: the
// first not yet matched of its entry, or the engine's of its kind, over its box.
// It fails t where one of fa matches none or fb holds more.
func matchedIn(t *testing.T, what string, fa, fb []Fixture) []int {
	t.Helper()
	if len(fa) != len(fb) {
		t.Fatalf("%s: Differences says the same office, with %d fixtures and %d", what, len(fa), len(fb))
	}
	match := make([]int, len(fa))
	taken := make([]bool, len(fb))
	for i := range fa {
		x := &fa[i]
		match[i] = -1
		for j := range fb {
			if y := &fb[j]; !taken[j] && y.Furniture == x.Furniture && (x.Furniture != "" || y.Kind == x.Kind) && y.Visual == x.Visual {
				match[i] = j
				break
			}
		}
		if match[i] < 0 {
			t.Fatalf("%s: Differences says the same office, and fixture %d %s over %v matches none", what, i, fixtureName(x), x.Visual)
		}
		taken[match[i]] = true
	}
	return match
}

// wantSamePaintOrder fails t where two fixtures of fa the painter could draw
// over one another, two backdrops or two others whose PaintBoxes overlap, come
// out of its sort (paintPlaces) in the other order as fb's they match.
func wantSamePaintOrder(t *testing.T, what string, fa, fb []Fixture, match []int) {
	t.Helper()
	pa, pb := paintPlaces(fa), paintPlaces(fb)
	for i := range fa {
		for k := i + 1; k < len(fa); k++ {
			x, y := &fa[i], &fa[k]
			if x.Backdrop != y.Backdrop || !x.Backdrop && !PaintBox(worldtest.Office().Pack, x).Overlaps(PaintBox(worldtest.Office().Pack, y)) {
				continue
			}
			if pa[i] < pa[k] != (pb[match[i]] < pb[match[k]]) {
				t.Fatalf("%s: Differences says the same office, and fixtures %d %s and %d %s paint in the other order",
					what, i, fixtureName(x), k, fixtureName(y))
			}
		}
	}
}

// paintPlaces is where the painter paints each of fixtures, by its index: the
// backdrops first in list order, then the rest stably by sort row, those under
// the figures before those over them (internal/scene/paint: queueFixtures,
// sortDrawables).
func paintPlaces(fixtures []Fixture) []int {
	order := make([]int, len(fixtures))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, k int) int {
		x, y := &fixtures[i], &fixtures[k]
		if x.Backdrop || y.Backdrop {
			return cmp.Compare(boolRank(!x.Backdrop), boolRank(!y.Backdrop))
		}
		return cmp.Or(cmp.Compare(x.SortRow, y.SortRow), cmp.Compare(boolRank(x.Tie == FixtureOver), boolRank(y.Tie == FixtureOver)))
	})
	at := make([]int, len(fixtures))
	for place, i := range order {
		at[i] = place
	}
	return at
}

// boolRank is 1 for true, 0 for false.
func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestMasksOfNoCellsButOtherSizesDiffer(t *testing.T) {
	a := &Scene{Walkable: NewMaskBuilder(0, 0, Bounds{}).Freeze()}
	b := &Scene{Walkable: NewMaskBuilder(5, 0, Bounds{}).Freeze()}
	if d := Differences(a, b); !slices.ContainsFunc(d, func(x Difference) bool { return x.Part == "mask" }) {
		t.Errorf("a 0x0 and a 5x0 mask are the same: %v", d)
	}
}
