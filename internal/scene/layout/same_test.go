package layout

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tuios-office/internal/scene/art"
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
	noPiece := computedFloor(t)
	noPiece.Waypoints[0].Piece = nil
	if d := Differences(noPiece, full); len(d) == 0 {
		t.Error("a waypoint without a piece is not a difference")
	}
}

func TestADifferenceIsNamed(t *testing.T) {
	fixture := func(i int, mutate func(f *Fixture)) func(*Scene) {
		return func(s *Scene) {
			fs := s.Fixtures()
			mutate(&fs[i])
			s.built = fs
		}
	}
	cases := []struct {
		name   string
		part   string
		mutate func(*Scene)
	}{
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
		{"the lane", "Lane", func(s *Scene) { s.Lane.X++ }},
		{"a wall piece's run", "wall piece 0", func(s *Scene) { s.WallPieces[0].End++ }},
		{"a mask cell", "mask", func(s *Scene) { s.Walkable = maskWithCellFlipped(s.Walkable, 40, 60) }},
		{"a fixture's Visual", "fixture 3", fixture(3, func(f *Fixture) { f.Visual.X++ })},
		{"a fixture's SortRow", "fixture 3", fixture(3, func(f *Fixture) { f.SortRow++ })},
		{"a fixture's Tie", "fixture 3", fixture(3, func(f *Fixture) { f.Tie = FixtureOver - f.Tie })},
		{"a fixture's Flipped", "fixture 3", fixture(3, func(f *Fixture) { f.Flipped = !f.Flipped })},
		{"a fixture's Furniture", "fixture 3", fixture(3, func(f *Fixture) { f.Furniture += "x" })},
		{"two fixtures swapped", "fixture 3", func(s *Scene) {
			fs := s.Fixtures()
			fs[3], fs[4] = fs[4], fs[3]
			s.built = fs
		}},
		{"a fixture removed", "fixture count", func(s *Scene) {
			fs := s.Fixtures()
			s.built = slices.Delete(fs, 3, 4)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			base, mutated := computedFloor(t), computedFloor(t)
			c.mutate(mutated)
			d := Differences(base, mutated)
			if len(d) == 0 {
				t.Fatal("no difference seen")
			}
			if d[0].Part != c.part {
				t.Errorf("first difference is %q, want %q; all: %v", d[0].Part, c.part, d)
			}
			if strings.HasPrefix(c.part, "fixture") && !strings.HasPrefix(c.name, "two") && !strings.HasSuffix(c.name, "removed") && len(d) != 1 {
				t.Errorf("want one difference, got %v", d)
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
	d := Differences(a, b)
	if len(d) != maxDifferences+1 {
		t.Fatalf("got %d differences, want the cap %d and a count", len(d), maxDifferences)
	}
	if last := d[len(d)-1]; last.Part != "more" || !strings.Contains(last.Got, "more differences") {
		t.Errorf("last entry is %v", last)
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
	pick := func() *Scene {
		for {
			v := goldenViewports[intn(len(goldenViewports))]
			if s, ok := Compute(v, nil, FloorSeed(intn(goldenFloors))); ok {
				return s
			}
		}
	}
	same := 0
	for range 200 {
		a, b := pick(), pick()
		if digest(a) == digest(b) {
			same++
			if d := Differences(a, b); d != nil {
				t.Fatalf("equal digests, yet %v", d)
			}
		}
	}
	// A pair drawn from nine viewports and ten floors meets itself now and then;
	// the other direction is a probe, not a bound.
	t.Logf("%d of 200 pairs had equal digests", same)
}
