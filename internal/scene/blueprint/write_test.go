package blueprint

import (
	"fmt"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// writePanes is the panes a written floor is held to: the three reference
// panes and 192x158, where Dense lays out its two meeting rooms.
var writePanes = []layout.Viewport{layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148), layout.Full(192, 158)}

// todaysSweep is the panes layout's golden sweep lays today's office out on:
// widths from the least by 7 to 320, crossed with heights from the least by 11
// to 220.
func todaysSweep() []layout.Viewport {
	least := layout.MinSize(worldtest.Office().Pack)
	var vs []layout.Viewport
	for w := least.W; w <= 320; w += 7 {
		for h := least.H; h <= 220; h += 11 {
			vs = append(vs, layout.Full(w, h))
		}
	}
	return vs
}

// todays is today's office of floor at v, failing t where it doesn't lay out.
func todays(t *testing.T, v layout.Viewport, floor int) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
	if !ok {
		t.Fatalf("today's office doesn't lay out floor %d at %v", floor, v.Size)
	}
	return s
}

// readBack is text read as the layout called name and resolved at v under
// maxDesks, failing t where it doesn't parse or resolve.
func readBack(t *testing.T, name, text string, v layout.Viewport, maxDesks *int) *layout.Floor {
	t.Helper()
	f, err := Parse(name, []byte(text), worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("the written file doesn't parse: %v", err)
	}
	fl, err := f.Resolve(v, maxDesks)
	if err != nil {
		t.Fatalf("the written file doesn't resolve: %v", err)
	}
	return fl
}

// writesBack writes today's floor at v as a file, reads it back and builds it,
// failing t unless it reads back as the floor written and builds into today's
// office; it reports whether it wrote one, which it does not where today's
// office doesn't lay out or Write refuses the floor.
func writesBack(t *testing.T, floor int, v layout.Viewport) bool {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(floor))
	if !ok {
		return false
	}
	f := layout.Lift(s)
	text, err := Write("gen", f)
	if err != nil {
		t.Errorf("floor %d at %v: %v", floor, v.Size, err)
		return false
	}
	g := readBack(t, "gen", text, v, nil)
	if d := floorDifference(f, g); d != "" {
		t.Errorf("floor %d at %v reads back other than written: %s", floor, v.Size, d)
		return true
	}
	built, err := layout.Build(g)
	if err != nil {
		t.Errorf("floor %d at %v: Build: %v", floor, v.Size, err)
		return true
	}
	if d := layout.Differences(s, built); len(d) > 0 {
		t.Errorf("floor %d at %v builds another office: %s: want %s, got %s", floor, v.Size, d[0].Part, d[0].Want, d[0].Got)
	}
	return true
}

// Floors 0 to 4 on every pane, each of which lays today's office out, are
// written, read back and built: 20 floors under -short, 3060 without it.
func TestAWrittenFloorReadsBackTheSame(t *testing.T) {
	panes := writePanes
	if !testing.Short() {
		panes = append(slices.Clone(panes), todaysSweep()...)
	}
	written := 0
	for floor := range 5 {
		for _, v := range panes {
			if writesBack(t, floor, v) {
				written++
			}
		}
	}
	if want := 5 * len(panes); written != want {
		t.Errorf("%d floors written; want all %d", written, want)
	}
}

// legendRank is where a meaning comes in a written legend: floor, blocked
// floor, desks, pieces, regions, then finishes.
func legendRank(m *Meaning) int {
	switch {
	case m.Kind == Piece && m.Desk:
		return 2
	case m.Kind == Piece:
		return 3
	case m.Kind == Region:
		return 4
	case m.Kind == Finish:
		return 5
	}
	return int(m.Kind) // Floor 0, Blocked 1
}

func TestAWrittenFileIsReadable(t *testing.T) {
	for _, v := range writePanes {
		text, err := Write("floor-0", layout.Lift(todays(t, v, 0)))
		if err != nil {
			t.Fatalf("at %v: %v", v.Size, err)
		}
		lines := strings.Split(text, "\n")
		head := 0
		for head < len(lines) && strings.HasPrefix(lines[head], "#") {
			head++
		}
		header := strings.Join(lines[:head], "\n")
		pane := fmt.Sprintf("%dx%d", v.Size.W, v.Size.H)
		if !strings.Contains(lines[0], "floor-0") || !strings.Contains(header, pane) || !strings.Contains(header, "blueprint.Write") {
			t.Errorf("at %v: the file starts\n%s\nnot with comments naming the floor, the pane %s and the generator", v.Size, header, pane)
		}
		for i, l := range lines {
			if n := utf8.RuneCountInString(l); n > 400 {
				t.Errorf("at %v: line %d is %d columns", v.Size, i+1, n)
			}
		}
		f, err := Parse("floor-0", []byte(text), worldtest.Office().Pack)
		if err != nil {
			t.Fatalf("at %v: %v", v.Size, err)
		}
		// One character a meaning, but a finish: each finish is a box of its own.
		seen := map[Meaning]rune{}
		rank := 0
		for _, c := range f.Order {
			m := f.Legend[c]
			if r := legendRank(&m); r < rank {
				t.Errorf("at %v: %q comes after a meaning that comes later in a legend", v.Size, c)
			} else {
				rank = r
			}
			if o, twice := seen[m]; twice && m.Kind != Finish {
				t.Errorf("at %v: %q and %q mean the same", v.Size, o, c)
			}
			seen[m] = c
		}
	}
}

func TestWriteNeverPanics(t *testing.T) {
	written := 0
	try := func(name string, f *layout.Floor) {
		t.Helper()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s: Write panicked: %v\n%s", name, r, debug.Stack())
			}
		}()
		text, err := Write("gen", f)
		if (text == "") == (err == nil) {
			t.Errorf("%s: %d bytes and error %v; want one of the two", name, len(text), err)
		}
		if err == nil {
			written++
		}
	}
	try("nil", nil)
	try("an empty floor", &layout.Floor{})
	for seed := range uint64(300) {
		try(fmt.Sprintf("random floor %d", seed), layouttest.RandomFloor(seed))
	}
	asIs := written
	// The random floors name rooms with a space, and now and then give a piece
	// or a region a rank or a share below 0, which no file can say: said as a
	// file can, more of them are written.
	for seed := range uint64(300) {
		try(fmt.Sprintf("random floor %d, sayable", seed), sayable(layouttest.RandomFloor(seed)))
	}
	t.Logf("of 300 random floors, %d are written as they are and %d once sayable", asIs, written-asIs)
	if written-asIs < 150 {
		t.Errorf("only %d sayable random floors are written: too few to test Write", written-asIs)
	}
}

// sayable is f as a file can say it: its regions' names one word, no rank or
// share below 0.
func sayable(f *layout.Floor) *layout.Floor {
	g := cloneFloor(f)
	for i := range g.Regions {
		g.Regions[i].Name = strings.ReplaceAll(g.Regions[i].Name, " ", "-")
		g.Regions[i].Wander = max(g.Regions[i].Wander, 0)
	}
	for i := range g.Walls {
		g.Walls[i].Region = strings.ReplaceAll(g.Walls[i].Region, " ", "-")
	}
	for i := range g.Pieces {
		g.Pieces[i].Optional = max(g.Pieces[i].Optional, 0)
	}
	return g
}

func TestOpenFloorWritesAndReadsBack(t *testing.T) {
	f, ok := Named(worldtest.Office().Pack, "open-floor")
	if !ok {
		t.Fatal("no open-floor")
	}
	v := layout.Full(168, 116)
	fl, err := f.Resolve(v, nil)
	if err != nil {
		t.Fatal(err)
	}
	text, err := Write("open-floor", fl)
	if err != nil {
		t.Fatal(err)
	}
	if d := floorDifference(fl, readBack(t, "open-floor", text, v, nil)); d != "" {
		t.Errorf("open-floor reads back other than written: %s", d)
	}
}

func TestACapIsNoPartOfTheFile(t *testing.T) {
	v := layout.Full(168, 116)
	f := layout.Lift(todays(t, v, 0))
	f.MaxDesks = new(3)
	text, err := Write("gen", f)
	if err != nil {
		t.Fatal(err)
	}
	if d := floorDifference(f, readBack(t, "gen", text, v, new(3))); d != "" {
		t.Errorf("read back under the same cap: %s", d)
	}
}

// The comments Write is given open the file, each a line after "# ", before its
// own, and the size cap and the read-back hold them with the rest: one that
// just fits is written, one byte more is refused, and so is one holding a
// control character, which would end its line.
func TestWriteOpensTheFileWithItsComments(t *testing.T) {
	f := liftedAt(t)
	text, err := Write("gen", f, "first", "second, # and all")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "# first\n# second, # and all\n# gen: a floor written") {
		t.Errorf("the file opens %q", text[:min(len(text), 80)])
	}
	plain, err := Write("gen", f)
	if err != nil {
		t.Fatal(err)
	}
	fits := strings.Repeat("x", maxFileSize-len(plain)-len("# \n"))
	if text, err := Write("gen", f, fits); err != nil || len(text) != maxFileSize {
		t.Errorf("a comment that just fits: %d bytes, error %v; want %d bytes", len(text), err, maxFileSize)
	}
	for _, c := range []struct{ name, comment, want string }{
		{"a comment a byte too long", fits + "x", "KiB"},
		{"a comment holding a newline", "one\n@desks drawn", "control character"},
		{"a comment holding a tab", "one\ttwo", "control character"},
	} {
		if text, err := Write("gen", f, c.comment); err == nil || text != "" || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %d bytes, error %v; want an error naming %s", c.name, len(text), err, c.want)
		}
	}
}

// liftedAt is today's floor 0 at 226x148, lifted.
func liftedAt(t *testing.T) *layout.Floor {
	t.Helper()
	return layout.Lift(todays(t, layout.Full(226, 148), 0))
}

func TestWriteRefusesWhatItCannotWrite(t *testing.T) {
	big := layout.Full(1000, 798)
	box, _ := layout.FloorBoxIn(worldtest.Office().Pack.Room(), big)
	tank := worldtest.Office().Pack.Catalog()["fish_tank"]
	for _, c := range []struct {
		name, layout string
		floor        func(t *testing.T) *layout.Floor
		want         string
	}{
		{"no floor", "gen", func(*testing.T) *layout.Floor { return nil }, "nil"},
		{"a floor Check refuses", "gen", func(t *testing.T) *layout.Floor {
			t.Helper()
			f := liftedAt(t)
			f.Lane = "nowhere"
			return f
		}, `lane "nowhere"`},
		{"a name no layout can have", "Floor 0", liftedAt, `"Floor 0"`},
		{"a region name holding a control character", "gen", func(t *testing.T) *layout.Floor {
			t.Helper()
			f := liftedAt(t)
			f.Regions[slices.IndexFunc(f.Regions, func(r layout.Region) bool { return r.Name == "window" })].Name = "win\x1bdow"
			return f
		}, "control character"},
		{"a region name holding an invisible character", "gen", func(t *testing.T) *layout.Floor {
			t.Helper()
			f := liftedAt(t)
			f.Regions[slices.IndexFunc(f.Regions, func(r layout.Region) bool { return r.Name == "window" })].Name = "win\u200bdow"
			return f
		}, "control character"},
		{"more meanings than characters", "gen", func(t *testing.T) *layout.Floor {
			t.Helper()
			f := liftedAt(t)
			fb, _ := layout.FloorBoxIn(worldtest.Office().Pack.Room(), f.Viewport)
			for i := range 400 {
				at := layout.Bounds{X: fb.X + i%200, Y: fb.Bottom() - 1 - i/200, W: 1, H: 1}
				f.Regions = append(f.Regions, layout.Region{Name: fmt.Sprintf("r%d", i), Bounds: at})
			}
			return f
		}, "characters"},
		{"a piece standing above the apron", "gen", func(t *testing.T) *layout.Floor {
			t.Helper()
			f := liftedAt(t)
			fb, _ := layout.FloorBoxIn(worldtest.Office().Pack.Room(), f.Viewport)
			// Its art's foot on the floor's first row, its middle five rows above it.
			f.Pieces = append(f.Pieces, layout.Placed{Piece: tank, At: layout.Point{X: fb.X + 40, Y: fb.Y - 5}, Facing: art.South})
			return f
		}, "fish_tank"},
		{"a file over the size a layout holds", "gen", func(*testing.T) *layout.Floor {
			desk := layout.HomeDesk{At: layout.Point{X: box.X + 2, Y: box.Y + 2}, Facing: art.South}
			f := &layout.Floor{Pack: worldtest.Office().Pack, Viewport: big, Lane: "lane", Desks: []layout.HomeDesk{desk}}
			for i := range 9 {
				f.Regions = append(f.Regions, layout.Region{Name: fmt.Sprintf("r%d", i), Bounds: box})
			}
			f.Regions[0].Name = "lane"
			return f
		}, "KiB"},
	} {
		f := c.floor(t)
		if f != nil {
			if err := f.Check(); err != nil && !strings.Contains(c.name, "Check") {
				t.Fatalf("%s: the floor is invalid: %v", c.name, err)
			}
		}
		text, err := Write(c.layout, f)
		if err == nil || text != "" || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %d bytes, error %v; want an error naming %s", c.name, len(text), err, c.want)
		}
	}
}

// cloneFloor is a copy of f that shares no slice with it.
func cloneFloor(f *layout.Floor) *layout.Floor {
	g := *f
	g.Desks = slices.Clone(f.Desks)
	g.Pieces = slices.Clone(f.Pieces)
	g.Regions = slices.Clone(f.Regions)
	g.Finishes = slices.Clone(f.Finishes)
	g.Blocked = slices.Clone(f.Blocked)
	g.Walls = slices.Clone(f.Walls)
	for i := range g.Walls {
		g.Walls[i].Doors = slices.Clone(f.Walls[i].Doors)
	}
	return &g
}

// pieceWhere is the index of f's first piece that is, failing t where none is.
func pieceWhere(t *testing.T, f *layout.Floor, is func(layout.Placed) bool) int {
	t.Helper()
	i := slices.IndexFunc(f.Pieces, is)
	if i < 0 {
		t.Fatal("the floor has no such piece")
	}
	return i
}

func TestAFloorDifferenceNamesTheFirstFieldThatDiffers(t *testing.T) {
	base := liftedAt(t)
	if d := floorDifference(base, cloneFloor(base)); d != "" {
		t.Fatalf("a floor differs from its copy: %s", d)
	}
	onFloor := pieceWhere(t, base, func(p layout.Placed) bool { return !p.OnWall && !p.OnBand })
	onWall := pieceWhere(t, base, func(p layout.Placed) bool { return p.OnWall })
	onBand := pieceWhere(t, base, func(p layout.Placed) bool { return p.OnBand })
	couch := pieceWhere(t, base, func(p layout.Placed) bool { return p.SortSouth })
	sorted := slices.IndexFunc(base.Finishes, func(f layout.Finish) bool { return f.Lead > 0 })
	walled := slices.IndexFunc(base.Walls, func(w layout.WallEdge) bool { return len(w.Doors) > 0 })
	if sorted < 0 || walled < 0 || len(base.Blocked) == 0 {
		t.Fatal("the floor has no sorted finish with a lead, no wall with a door or no blocked box")
	}
	plant := worldtest.Office().Pack.Catalog()["plant"]
	p := func(i int, field string) string { return fmt.Sprintf("piece %d %s", i, field) }
	for _, c := range []struct {
		edit func(f *layout.Floor)
		want string
	}{
		{func(f *layout.Floor) { f.Viewport.Insets.Left = 1 }, "Viewport"},
		{func(f *layout.Floor) { f.Desks = f.Desks[1:] }, "Desks"},
		{func(f *layout.Floor) { f.Desks[2].At.Y++ }, "desk 2"},
		{func(f *layout.Floor) { f.Desks[0].Facing = art.North + art.South - f.Desks[0].Facing }, "desk 0"},
		{func(f *layout.Floor) { f.Pieces = f.Pieces[1:] }, "Pieces"},
		{func(f *layout.Floor) { f.Pieces[onFloor].Piece = plant }, p(onFloor, "Piece")},
		{func(f *layout.Floor) { f.Pieces[onFloor].At.X++ }, p(onFloor, "At")},
		{func(f *layout.Floor) { f.Pieces[onFloor].At.Y-- }, p(onFloor, "At")},
		{func(f *layout.Floor) { f.Pieces[onWall].At.X++ }, p(onWall, "At")},
		{func(f *layout.Floor) { f.Pieces[onFloor].Facing = art.West }, p(onFloor, "Facing")},
		{func(f *layout.Floor) { f.Pieces[onFloor].Optional = 7 }, p(onFloor, "Optional")},
		{func(f *layout.Floor) { f.Pieces[onWall].OnWall = false }, p(onWall, "OnWall")},
		{func(f *layout.Floor) { f.Pieces[onBand].OnBand = false }, p(onBand, "OnBand")},
		{func(f *layout.Floor) { f.Pieces[couch].SortSouth = false }, p(couch, "SortSouth")},
		{func(f *layout.Floor) { f.Regions = f.Regions[1:] }, "Regions"},
		{func(f *layout.Floor) { f.Regions[1].Name = "elsewhere" }, "region 1"},
		{func(f *layout.Floor) { f.Regions[1].Bounds.W-- }, "region 1"},
		{func(f *layout.Floor) { f.Regions[0].Gather = !f.Regions[0].Gather }, "region 0"},
		{func(f *layout.Floor) { f.Regions[0].Wander++ }, "region 0"},
		{func(f *layout.Floor) { f.Walls = f.Walls[1:] }, "Walls"},
		{func(f *layout.Floor) { f.Walls[walled].Side = art.West - f.Walls[walled].Side }, fmt.Sprintf("wall %d", walled)},
		{func(f *layout.Floor) { f.Walls[walled].Doors = nil }, fmt.Sprintf("wall %d", walled)},
		{func(f *layout.Floor) { f.Finishes = f.Finishes[1:] }, "Finishes"},
		{func(f *layout.Floor) { f.Finishes[0].Bounds.H++ }, "finish 0"},
		{func(f *layout.Floor) { f.Finishes[0].Piece = worldtest.Office().Pack.Catalog()["doormat"] }, "finish 0"},
		{func(f *layout.Floor) { f.Finishes[sorted].Sorted = false }, fmt.Sprintf("finish %d", sorted)},
		{func(f *layout.Floor) { f.Finishes[sorted].Lead++ }, fmt.Sprintf("finish %d", sorted)},
		{func(f *layout.Floor) { f.Blocked[0].X-- }, "Blocked"},
		{func(f *layout.Floor) { f.Blocked = f.Blocked[1:] }, "Blocked"},
		{func(f *layout.Floor) { f.Lane = "desks" }, "Lane"},
		{func(f *layout.Floor) { f.MaxDesks = new(3) }, "MaxDesks"},
	} {
		got := cloneFloor(base)
		c.edit(got)
		if d := floorDifference(base, got); !strings.HasPrefix(d, c.want) {
			t.Errorf("%q, want it to name %s", d, c.want)
		}
	}
}

func TestAFloorDifferenceIsWhatBuildReads(t *testing.T) {
	// A piece on the wall or the band hangs at the column its At gives, its row
	// ignored; blocked floor blocks its cells, however they are cut into boxes;
	// a cap is its value. Two floors floorDifference finds alike build the same
	// office.
	base := liftedAt(t)
	base.MaxDesks = new(5)
	same := cloneFloor(base)
	same.Pieces[pieceWhere(t, same, func(p layout.Placed) bool { return p.OnWall })].At.Y += 9
	same.Pieces[pieceWhere(t, same, func(p layout.Placed) bool { return p.OnBand })].At.Y -= 3
	b := same.Blocked[0]
	west, east := layout.Bounds{X: b.X, Y: b.Y, W: 1, H: b.H}, layout.Bounds{X: b.X + 1, Y: b.Y, W: b.W - 1, H: b.H}
	same.Blocked = append(same.Blocked[1:], west, east, b)
	same.MaxDesks = new(5)
	if d := floorDifference(base, same); d != "" {
		t.Errorf("%s, where Build reads the two floors alike", d)
	}
	baseOffice, err := layout.Build(base)
	if err != nil {
		t.Fatal(err)
	}
	sameOffice, err := layout.Build(same)
	if err != nil {
		t.Fatal(err)
	}
	if d := layout.Differences(baseOffice, sameOffice); d != nil {
		t.Errorf("the two floors build two offices: %s: want %s, got %s", d[0].Part, d[0].Want, d[0].Got)
	}
}

func TestAFloorDifferenceKnowsEveryField(t *testing.T) {
	for _, c := range []struct {
		v      any
		fields int
	}{
		{layout.Floor{}, 10},
		{layout.Placed{}, 7},
		{layout.HomeDesk{}, 2},
		{layout.Region{}, 4},
		{layout.WallEdge{}, 3},
		{layout.Finish{}, 4},
	} {
		if n := reflect.TypeOf(c.v).NumField(); n != c.fields {
			t.Errorf("%T has %d fields, and floorDifference compares %d: compare the new one", c.v, n, c.fields)
		}
	}
}

func TestEveryWritingCharacterIsALegendCharacter(t *testing.T) {
	seen := map[rune]bool{floorChar: true}
	for _, c := range writeChars {
		if !isLegendChar(c) || seen[c] {
			t.Errorf("%q is no legend character, or comes twice", c)
		}
		seen[c] = true
	}
}
