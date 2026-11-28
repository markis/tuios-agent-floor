package layout

import (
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

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/rng"
)

func TestAnOfficeIsTheSameAsItself(t *testing.T) {
	for _, v := range goldenViewports {
		for floor := range goldenFloors {
			s, ok := Compute(v, nil, FloorSeed(floor))
			if !ok {
				continue
			}
			again, _ := Compute(v, nil, FloorSeed(floor))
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
	if d := Differences(&Scene{}, &Scene{}); d != nil {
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

// mutation is one change to a scene and the Part a Difference must name for it.
type mutation struct {
	name   string
	part   string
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

// fixtureFieldMutations is one mutation for every exported field of Fixture:
// the five Differences leaves out must name nothing; Kind is compared on a desk
// and Waypoint on a busy fixture; every other field, on any.
func fixtureFieldMutations(t *testing.T) []mutation {
	t.Helper()
	base := computedFloor(t)
	index := func(match func(f *Fixture) bool) int {
		fixtures := base.Fixtures()
		for i := range fixtures {
			if match(&fixtures[i]) {
				return i
			}
		}
		t.Fatal("no fixture of the kind wanted")
		return 0
	}
	desk := index(func(f *Fixture) bool { return f.Kind == FixtureDesk })
	busy := index(func(f *Fixture) bool { return isBusy(f.Furniture) })
	var out []mutation
	for _, field := range reflect.VisibleFields(reflect.TypeFor[Fixture]()) {
		if !field.IsExported() {
			continue
		}
		name, i, part := field.Name, 3, "fixture 3"
		switch {
		case fixtureFieldsLeftOut[name]:
			part = ""
		case name == "Kind":
			i = desk
		case name == "Waypoint":
			i = busy
		}
		if part != "" {
			part = fmt.Sprintf("fixture %d", i)
		}
		out = append(out, mutation{"fixture field " + name, part, withFixtures(func(fs []Fixture) {
			f := reflect.ValueOf(&fs[i]).Elem().FieldByName(name)
			if name == "Kind" {
				f.SetInt(int64(FixtureLoungeRug))
				return
			}
			bumped(f)
		})})
	}
	return out
}

func scalarMutations() []mutation {
	return []mutation{
		{"BufW", "BufW", func(s *Scene) { s.BufW++ }},
		{"BufH", "BufH", func(s *Scene) { s.BufH++ }},
		{"Inner", "Inner", func(s *Scene) { s.Inner.W++ }},
		{"TopMargin", "TopMargin", func(s *Scene) { s.TopMargin++ }},
		{"Door", "Door", func(s *Scene) { s.Door.X++ }},
		{"DoorThreshold", "DoorThreshold", func(s *Scene) { s.DoorThreshold.X++ }},
		{"the lane", "Lane", func(s *Scene) { s.Lane.X++ }},
	}
}

func sceneMutations() []mutation {
	return []mutation{
		{"a desk moved", "desk 0", func(s *Scene) { s.HomeDesks[0].At.X++ }},
		{"a desk turned", "desk 0", func(s *Scene) {
			if s.HomeDesks[0].Facing == art.South {
				s.HomeDesks[0].Facing = art.North
			} else {
				s.HomeDesks[0].Facing = art.South
			}
		}},
		{"a waypoint moved", "waypoint 0", func(s *Scene) { s.Waypoints[0].Pos.X++ }},
		{"a waypoint's piece swapped", "waypoint 0", func(s *Scene) { s.Waypoints[0].Piece = otherPiece(s, 0) }},
		{"a waypoint's group", "waypoint 0", func(s *Scene) { s.Waypoints[0].Group++ }},
		{"a wander weight", "wander zone 0", func(s *Scene) { s.WanderZones[0].Weight++ }},
		{"a lamp", "lamp 0", func(s *Scene) { s.Lamps[0].X++ }},
		{"a wall piece's run", "wall piece 0", func(s *Scene) { s.WallPieces[0].End++ }},
		{"a mask cell", "mask", func(s *Scene) { s.Walkable = maskWithCellFlipped(s.Walkable, 40, 60) }},
		{"the reach set alone", "reach set", func(s *Scene) { s.Reachable = reachWithACellOut(s.Reachable) }},
		{"the routing graph alone", "routing graph", func(s *Scene) { s.Walkable = sameOpenOtherRouted(s.Walkable) }},
		{"two fixtures swapped", "fixture 3", withFixtures(func(fs []Fixture) { fs[3], fs[4] = fs[4], fs[3] })},
		{"a fixture removed", "fixture count", func(s *Scene) { s.built = slices.Delete(s.Fixtures(), 3, 4) }},
	}
}

func TestADifferenceIsNamed(t *testing.T) {
	cases := slices.Concat(scalarMutations(), sceneMutations(), fixtureFieldMutations(t))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			base, mutated := computedFloor(t), computedFloor(t)
			c.mutate(mutated)
			d := Differences(base, mutated)
			parts := make([]string, len(d))
			for i := range d {
				parts[i] = d[i].Part
			}
			switch {
			case c.part == "":
				if d != nil {
					t.Errorf("a field nothing outside layout reads is compared: %v", d)
				}
				return
			case !slices.Contains(parts, c.part):
				t.Fatalf("no difference names %q: %v", c.part, d)
			case strings.HasPrefix(c.name, "fixture field") && len(d) != 1:
				t.Errorf("want one difference, got %v", d)
			}
			if digest(base) == digest(mutated) {
				t.Error("the digest does not see this change, so the case proves nothing")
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

func TestWhatTheComparisonIgnoresIsIgnored(t *testing.T) {
	a, b := computedFloor(t), computedFloor(t)
	fa, fb := a.Fixtures(), b.Fixtures()
	for i := range fb {
		fb[i].Room++
		fb[i].Item++
		fb[i].Seat++
		fb[i].Station++
		fb[i].FacesAway = !fb[i].FacesAway
		if !kindsThePainterReads[fb[i].Kind] {
			fb[i].Kind = FixtureLoungeRug
			if fa[i].Kind == FixtureLoungeRug {
				fb[i].Kind = FixtureLoungeCouch
			}
		}
		if !isBusy(fb[i].Furniture) {
			fb[i].Waypoint += 7
		}
	}
	b.built = fb
	if d := Differences(a, b); d != nil {
		t.Errorf("fields nothing outside layout reads are compared: %v", d[:min(len(d), 5)])
	}
	fb[0].Kind = FixtureDoor
	if fa[0].Kind != FixtureDoor && len(Differences(a, b)) == 0 {
		t.Error("a Kind the painter reads is not compared")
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
const layoutPackage = "tuios-office/internal/scene/layout"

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

// fixtureFieldsLeftOut are the Fixture fields Differences does not compare.
var fixtureFieldsLeftOut = map[string]bool{"Station": true, "Room": true, "Item": true, "Seat": true, "FacesAway": true}

// kindsComparedOutside are the FixtureKind constants Differences compares and
// so a reader outside layout may name.
var kindsComparedOutside = map[string]bool{"FixtureDesk": true, "FixtureDoor": true, "FixtureNeonSign": true, "FixtureClock": true}

// A selector of a left-out field is only told to be a Fixture's by the file it is
// in: one that imports layout and handles fixtures (layout.Fixture or a
// .Fixtures() call). No such file today selects one of the names from
// anything but a Fixture, so there is no exception to list.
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
	var sels []*ast.SelectorExpr
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			sels = append(sels, sel)
		}
		return true
	})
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
		case handles && fixtureFieldsLeftOut[name]:
			reads = append(reads, sel)
		}
	}
	return reads, handles
}

func TestTheScanSeesWhatItLooksFor(t *testing.T) {
	src := `package p
import "tuios-office/internal/scene/layout"
func f(s *layout.Scene) bool {
	for _, fx := range s.Fixtures() {
		if fx.Room > 0 || fx.Kind == layout.FixtureStation || fx.Kind == layout.FixtureDoor {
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
		t.Errorf("handles %t, reads %d selectors, want true and 2 (Room, FixtureStation)", handles, len(reads))
	}
}

func TestTheDigestAndTheComparisonAgree(t *testing.T) {
	r := rng.NewStream(20261128)
	intn := func(n int) int { return int(r.Draw() % uint64(n)) }
	// pick is a computed scene and a way to compute it again.
	pick := func() (*Scene, func() *Scene) {
		for {
			v, seed := goldenViewports[intn(len(goldenViewports))], FloorSeed(intn(goldenFloors))
			if s, ok := Compute(v, nil, seed); ok {
				return s, func() *Scene { again, _ := Compute(v, nil, seed); return again }
			}
		}
	}
	mutations := slices.Concat(scalarMutations(), sceneMutations(), fixtureFieldMutations(t))
	// check holds: no Difference means equal digests once what is left out is blanked.
	check := func(what string, a, b *Scene) bool {
		if d := Differences(a, b); d != nil {
			return false
		}
		blank := blankedLeftOut(a, b)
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

// blankedLeftOut is copies of a and b whose fixtures say nothing in the fields
// Differences leaves out: the five, Kind where neither is a kind the painter
// reads, Waypoint where neither entry is busy.
func blankedLeftOut(a, b *Scene) [2]*Scene {
	ca, cb := *a, *b
	fa, fb := a.Fixtures(), b.Fixtures()
	for i := range min(len(fa), len(fb)) {
		x, y := &fa[i], &fb[i]
		for _, f := range []*Fixture{x, y} {
			f.Station, f.Room, f.Item, f.Seat, f.FacesAway = 0, 0, 0, 0, false
		}
		if !kindsThePainterReads[x.Kind] && !kindsThePainterReads[y.Kind] {
			x.Kind, y.Kind = 0, 0
		}
		if !isBusy(x.Furniture) && !isBusy(y.Furniture) {
			x.Waypoint, y.Waypoint = 0, 0
		}
	}
	ca.built, cb.built = fa, fb
	return [2]*Scene{&ca, &cb}
}

func TestMasksOfNoCellsButOtherSizesDiffer(t *testing.T) {
	a := &Scene{Walkable: NewMaskBuilder(0, 0, Bounds{}).Freeze()}
	b := &Scene{Walkable: NewMaskBuilder(5, 0, Bounds{}).Freeze()}
	if d := Differences(a, b); !slices.ContainsFunc(d, func(x Difference) bool { return x.Part == "mask" }) {
		t.Errorf("a 0x0 and a 5x0 mask are the same: %v", d)
	}
}
