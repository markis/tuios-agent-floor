package scene

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot is the module root, seen from this package's directory.
var repoRoot = filepath.Join("..", "..")

// layoutImport is the package whose office nothing else may read.
const layoutImport = "tuios-agent-floor/internal/scene/layout"

// todaysOffice are the fields, methods and types that name a room or a rule of
// today's office: a floor read from a file has none of them, so nothing
// outside layout may select them.
var todaysOffice = map[string]bool{
	"CubicleBand": true, "CubicleAisle": true, "Corridor": true, "Pantry": true, "Lounge": true,
	"MeetingRooms": true, "PodDecor": true, "Plants": true, "WallDecor": true, "RoomWalls": true,
	"Doorways": true, "MeetingRoomBounds": true, "FloorLampBase": true, "CoffeeMachine": true,
	"PantryCounterSize": true, "StandPoint": true, "ApproachPoint": true, "SeatedFootCell": true,
}

// notTodaysOffice are hits on a name above that the syntax can't clear but that
// select no field of layout's: one entry per file and name, each saying what it
// really is. None today: every such name outside layout is selected from
// another package by name.
var notTodaysOffice = map[[2]string]bool{}

func TestNothingOutsideLayoutReadsTodaysOffice(t *testing.T) {
	kinds := furnitureKinds(t)
	fset := token.NewFileSet()
	files := 0
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(repoRoot, p)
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
			files++
			for _, sel := range todaysOfficeReads(f, rel, kinds) {
				t.Errorf("%s:%d reads %s", rel, fset.Position(sel.Pos()).Line, sel.Sel.Name)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files == 0 {
		t.Fatal("parsed no file")
	}
}

// todaysOfficeNames are the names of layout that lay out today's office, the
// original, procedural one: Compute, and MinSize, the smallest pane it lays out
// on. The program never lays it out, so only the tests and the developer
// commands may name them.
var todaysOfficeNames = map[string]bool{"Compute": true, "MinSize": true}

// layoutDir is layout's own directory, from the module root.
const layoutDir = "internal/scene/layout"

// todaysOfficeUsers are the packages, outside layout's own files, whose non-test
// files may name today's office: the tests' helpers and the developer commands,
// which measure the office files against it and write it as a file.
var todaysOfficeUsers = map[string]bool{
	"internal/scene/layout/layouttest": true,
	"cmd/layoutgen":                    true,
	"cmd/layoutdiff":                   true,
}

// Outside package layout's own files (whose test holds them), only _test.go
// files and todaysOfficeUsers name layout.Compute or layout.MinSize: no package
// of the program does, so the program does not link today's office
// (TestTheProgramLinksNoneOfTodaysOffice reads the binaries).
func TestOnlyTheTestsAndToolsNameTodaysOffice(t *testing.T) {
	allowed := map[string]bool{}
	files := eachSourceOutsideLayout(t, func(rel string, fset *token.FileSet, f *ast.File) {
		for _, sel := range layoutSelections(f, todaysOfficeNames) {
			if todaysOfficeUsers[path.Dir(rel)] {
				allowed[path.Dir(rel)] = true
				continue
			}
			t.Errorf("%s:%d names layout.%s, today's office", rel, fset.Position(sel.Pos()).Line, sel.Sel.Name)
		}
	})
	if files == 0 || !allowed["cmd/layoutgen"] || !allowed["cmd/layoutdiff"] {
		t.Fatalf("premise: the scan of %d files finds the developer commands' own uses only in %v", files, allowed)
	}
}

// eachSourceOutsideLayout parses every non-test Go file under internal and cmd
// but layout's own (testdata left out) and hands it to visit with its path from
// the module root; it returns how many it parsed.
func eachSourceOutsideLayout(t *testing.T, visit func(rel string, fset *token.FileSet, f *ast.File)) int {
	t.Helper()
	fset := token.NewFileSet()
	files := 0
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(repoRoot, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			switch {
			case d.IsDir() && d.Name() == "testdata":
				return filepath.SkipDir
			case d.IsDir() || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go"):
				return nil
			case path.Dir(rel) == layoutDir:
				return nil
			}
			f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			files++
			visit(rel, fset, f)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// layoutSelections is every selector in f that selects one of names from
// layout, under whatever name f imports it.
func layoutSelections(f *ast.File, names map[string]bool) []*ast.SelectorExpr {
	local := ""
	for _, spec := range f.Imports {
		if strings.Trim(spec.Path.Value, "\"`") == layoutImport {
			local = path.Base(layoutImport)
			if spec.Name != nil {
				local = spec.Name.Name
			}
		}
	}
	if local == "" {
		return nil
	}
	var hits []*ast.SelectorExpr
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && names[sel.Sel.Name] {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == local {
				hits = append(hits, sel)
			}
		}
		return true
	})
	return hits
}

// todaysOfficeReads is every selector in f that reads today's office: a name
// above not selected from another package, or, selected from layout, its
// furniture table (Def), a FurnitureKind or a waypoint kind.
func todaysOfficeReads(f *ast.File, file string, kinds map[string]bool) []*ast.SelectorExpr {
	imports := map[string]string{}
	for _, spec := range f.Imports {
		p := strings.Trim(spec.Path.Value, "\"`")
		name := path.Base(p)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports[name] = p
	}
	var hits []*ast.SelectorExpr
	ast.Inspect(f, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		name := sel.Sel.Name
		pkg := ""
		if x, ok := sel.X.(*ast.Ident); ok {
			pkg = imports[x.Name]
		}
		switch {
		case pkg == layoutImport && (name == "Def" || kinds[name] || waypointKind(name)):
			hits = append(hits, sel)
		case pkg != "" && pkg != layoutImport:
			// Another package's name, as art.Pantry, a sprite, is.
		case todaysOffice[name] && !notTodaysOffice[[2]string{file, name}]:
			hits = append(hits, sel)
		}
		return true
	})
	return hits
}

// waypointKind reports whether name is layout's WaypointKind, its list or one
// of its constants (PantryWaypoint and its like), not the Waypoint itself.
func waypointKind(name string) bool {
	return strings.HasPrefix(name, "WaypointKind") || name != "Waypoint" && strings.HasSuffix(name, "Waypoint")
}

// furnitureKinds is every FurnitureKind constant layout declares, read off its
// source so a kind added later is banned with the rest.
func furnitureKinds(t *testing.T) map[string]bool {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(repoRoot, "internal", "scene", "layout", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			if d, ok := decl.(*ast.GenDecl); ok && d.Tok == token.CONST && declaresType(d, "FurnitureKind") {
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok {
						for _, n := range v.Names {
							kinds[n.Name] = true
						}
					}
				}
			}
		}
	}
	if !kinds["Desk"] || !kinds["FishTank"] {
		t.Fatalf("found no FurnitureKind enum in layout: %v", kinds)
	}
	return kinds
}

// declaresType reports whether a spec of the const block d is typed typ, as an
// iota enum's first spec is.
func declaresType(d *ast.GenDecl, typ string) bool {
	for _, spec := range d.Specs {
		if v, ok := spec.(*ast.ValueSpec); ok {
			if id, ok := v.Type.(*ast.Ident); ok && id.Name == typ {
				return true
			}
		}
	}
	return false
}
