package main

import (
	"errors"
	"image"
	"image/color"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
)

// grid builds a grid from rows: '.' is transparent, a digit is a color of
// colors.
func grid(colors map[byte]RGB, rows ...string) *Grid {
	g := NewGrid(len(rows[0]), len(rows))
	for y, row := range rows {
		for x := range len(row) {
			if c, ok := colors[row[x]]; ok {
				g.set(x, y, Cell{C: c, Opaque: true})
			}
		}
	}
	return g
}

func opaqueCount(g *Grid) int {
	n := 0
	for _, p := range g.Px {
		if p.Opaque {
			n++
		}
	}
	return n
}

var (
	black = RGB{0, 0, 0}
	skin  = RGB{245, 222, 194}
	skin2 = RGB{244, 222, 193}
	red   = RGB{200, 30, 30}
	blue  = RGB{30, 30, 200}
)

func TestHalvingKeepsAClosedOutline(t *testing.T) {
	ring := grid(map[byte]RGB{'#': black},
		"########",
		"#......#",
		"#......#",
		"#......#",
		"#......#",
		"#......#",
		"#......#",
		"########",
	)
	h := Halve(ring)
	if h.W != 4 || h.H != 4 {
		t.Fatalf("halved to %dx%d, want 4x4", h.W, h.H)
	}
	for y := range 4 {
		for x := range 4 {
			onRing := x == 0 || y == 0 || x == 3 || y == 3
			if h.At(x, y).Opaque != onRing {
				t.Errorf("cell %d,%d opaque=%v, want %v", x, y, h.At(x, y).Opaque, onRing)
			}
		}
	}
}

func TestTheDarkestColourWinsATieAndTheMostCommonWinsOtherwise(t *testing.T) {
	cs := map[byte]RGB{'k': black, 'r': red, 'b': blue}
	tie := Halve(grid(cs, "kr", ".."))
	if tie.At(0, 0).C != black {
		t.Errorf("tie of black and red gave %v, want black", tie.At(0, 0).C)
	}
	common := Halve(grid(cs, "kr", "rr"))
	if common.At(0, 0).C != red {
		t.Errorf("three red to one black gave %v, want red", common.At(0, 0).C)
	}
	if empty := Halve(grid(cs, "..", "..")); empty.At(0, 0).Opaque {
		t.Error("a block of no opaque pixel became opaque")
	}
}

func TestCutCountsColumnThenRowFromOne(t *testing.T) {
	cols := [2][2]color.NRGBA{
		{{R: 10, A: 255}, {R: 20, A: 255}}, // row 1: columns 1, 2
		{{R: 30, A: 255}, {R: 40, A: 255}}, // row 2
	}
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			img.SetNRGBA(x, y, cols[y/4][x/4])
		}
	}
	for _, tc := range []struct {
		col, row int
		red      uint8
	}{{1, 1, 10}, {2, 1, 20}, {1, 2, 30}, {2, 2, 40}} {
		g, err := Cut(img, 4, 4, tc.col, tc.row)
		if err != nil {
			t.Fatal(err)
		}
		if g.W != 4 || g.H != 4 || g.At(0, 0).C[0] != tc.red || g.At(3, 3).C[0] != tc.red {
			t.Errorf("cell %d,%d has red %d, want %d", tc.col, tc.row, g.At(0, 0).C[0], tc.red)
		}
	}
	for _, bad := range [][2]int{{0, 1}, {1, 0}, {3, 1}, {1, 3}} {
		if _, err := Cut(img, 4, 4, bad[0], bad[1]); err == nil {
			t.Errorf("cell %d,%d was accepted", bad[0], bad[1])
		}
	}
}

func TestATieOfEqualDarknessDoesNotDependOnMapOrder(t *testing.T) {
	a, b := RGB{10, 20, 30}, RGB{30, 20, 10}
	cs := map[byte]RGB{'a': a, 'b': b}
	for range 50 {
		if got := Halve(grid(cs, "ab", "..")).At(0, 0).C; got != a {
			t.Fatalf("tie gave %v, want the lesser %v", got, a)
		}
	}
}

func TestNearDuplicateColoursMergeIntoOneKey(t *testing.T) {
	for _, tc := range []struct{ merge, keys int }{{6, 1}, {0, 2}} {
		g := grid(map[byte]RGB{'a': skin, 'b': skin2}, "aab")
		Merge([]*Grid{g}, tc.merge)
		_, added, err := Assign([]*Grid{g}, NewPalette(), []rune("xyz"))
		if err != nil {
			t.Fatal(err)
		}
		if len(added) != tc.keys {
			t.Errorf("--merge %d gave %d keys, want %d", tc.merge, len(added), tc.keys)
		}
	}
}

func TestMergeTakesTheMoreFrequentColour(t *testing.T) {
	g := grid(map[byte]RGB{'a': skin, 'b': skin2}, "abb")
	Merge([]*Grid{g}, 6)
	for x := range 3 {
		if g.At(x, 0).C != skin2 {
			t.Errorf("pixel %d is %v, want the more frequent %v", x, g.At(x, 0).C, skin2)
		}
	}
}

func TestAColourThePaletteHasKeepsItsKey(t *testing.T) {
	pal := NewPalette()
	pal.Read("[palette]\n\"Q\" = \"#c81e1e\"   # red\n\"R\" = \"#1e1ec8\"\n[ramps]\n\"S\" = { of = \"Q\", level = 1 }\n")
	g := grid(map[byte]RGB{'r': red, 'b': blue, 's': skin}, "rbs")
	of, added, err := Assign([]*Grid{g}, pal, []rune("QRSTU"))
	if err != nil {
		t.Fatal(err)
	}
	if of[red] != 'Q' || of[blue] != 'R' {
		t.Errorf("red got %q and blue %q, want Q and R", of[red], of[blue])
	}
	if len(added) != 1 || added[0].C != skin || added[0].Key != 'T' {
		t.Errorf("new keys %v, want skin as T (Q, R and the ramp's S are used)", added)
	}
	if got, want := added[0].Line(), `"T" = "#f5dec2"`; got != want {
		t.Errorf("palette line %s, want %s", got, want)
	}
}

func TestNewKeysSkipThoseThePaletteUses(t *testing.T) {
	pal := NewPalette()
	pal.Read("[palette]\n\"a\" = \"#010101\"\n\"b\" = \"#020202\"\n")
	g := grid(map[byte]RGB{'r': red, 'b': blue}, "rb")
	_, added, err := Assign([]*Grid{g}, pal, []rune("abcd"))
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 2 || added[0].Key != 'c' || added[1].Key != 'd' {
		t.Errorf("new keys %v, want c then d", added)
	}
}

func TestRunningOutOfKeysIsAnError(t *testing.T) {
	g := grid(map[byte]RGB{'r': red, 'b': blue}, "rb")
	_, _, err := Assign([]*Grid{g}, NewPalette(), []rune("a"))
	if !errors.Is(err, ErrOutOfKeys) {
		t.Errorf("err = %v, want ErrOutOfKeys", err)
	}
}

func TestKeyRangesRunInOrder(t *testing.T) {
	keys, err := ParseKeys("U+1401-U+1403,U+1200")
	if err != nil {
		t.Fatal(err)
	}
	if string(keys) != "ᐁᐂᐃሀ" {
		t.Errorf("keys %q", string(keys))
	}
	if _, err := ParseKeys("1401"); err == nil {
		t.Error("a key without U+ was accepted")
	}
}

func TestTheFeetLandOnTheLastRow(t *testing.T) {
	cs := map[byte]RGB{'#': black}
	short := grid(cs, "......", "..##..", "..##..", "......", "......", "......")
	tall := grid(cs, ".####.", ".####.", ".####.", ".####.", "......", "......")
	out := Crop([]*Grid{short, tall}, 0, 0)
	if len(out) != 2 {
		t.Fatalf("%d frames, want 2", len(out))
	}
	if out[0].W != out[1].W || out[0].H != out[1].H {
		t.Fatalf("frames are %dx%d and %dx%d, want one box", out[0].W, out[0].H, out[1].W, out[1].H)
	}
	for i, g := range out {
		if b := OpaqueBox(g); b.Y1 != g.H-1 {
			t.Errorf("frame %d: lowest opaque row %d, want the last, %d", i, b.Y1, g.H-1)
		}
	}
	if out[0].H != 4 || out[0].W != 4 {
		t.Errorf("box %dx%d, want the union's 4x4", out[0].W, out[0].H)
	}
	if got := opaqueCount(out[0]); got != 4 {
		t.Errorf("the short frame lost pixels: %d opaque, want 4", got)
	}
}

func TestASizeCentresOnTheUnionAndCutsWhatDoesNotFit(t *testing.T) {
	g := grid(map[byte]RGB{'#': black}, "..##..", "..##..", "..##..")
	out := Crop([]*Grid{g}, 6, 4)
	if out[0].W != 6 || out[0].H != 4 {
		t.Fatalf("box %dx%d, want 6x4", out[0].W, out[0].H)
	}
	if b := OpaqueBox(out[0]); b.X0 != 2 || b.X1 != 3 || b.Y1 != 3 {
		t.Errorf("art at %+v, want columns 2-3 and the last row", b)
	}
}

func TestTheWrittenSpriteDecodes(t *testing.T) {
	cs := map[byte]RGB{'#': black, 'r': red, 's': skin}
	a := grid(cs,
		"..ss..",
		".s##s.",
		".rrrr.",
		".r..r.",
	)
	b := grid(cs,
		"..ss..",
		".s##s.",
		".rrrr.",
		"..rr..",
	)
	grids := Crop([]*Grid{a, b}, 0, 0)
	// The office's pack is the host: its palette is read as a --palette file
	// would be, and the new lines and the sprite are added to a copy of it.
	office, err := fs.ReadFile(assets.FS, "themes/office/pack.toml")
	if err != nil {
		t.Fatal(err)
	}
	pal := NewPalette()
	pal.Read(string(office))
	of, added, err := Assign(grids, pal, []rune("ᐁᐂᐃᐄ"))
	if err != nil {
		t.Fatal(err)
	}
	text := Sprite(grids, of, "front", "A test figure.")
	sp := officePackWith(t, string(office), added, text).Sprite("fig")
	if sp == nil || len(sp.Frames()) != 2 {
		t.Fatalf("sprite %v, want 2 frames", sp)
	}
	f := sp.Frames()[1]
	if f.W() != 4 || f.H() != 4 {
		t.Fatalf("frame is %dx%d, want 4x4", f.W(), f.H())
	}
	for y, row := range []string{".ss.", "s##s", "rrrr", ".rr."} {
		for x := range len(row) {
			if !pixelIs(f, x, y, cs, row[x]) {
				t.Errorf("pixel %d,%d is wrong, want %q", x, y, row[x])
			}
		}
	}
	if p, view, ok := sp.Head(0); !ok || view != art.HeadFront || p.X != 1 || p.Y != 2 {
		t.Errorf("head mark %v %v %v, want front at 1,2", p, view, ok)
	}
}

// pixelIs is whether f's pixel at x, y is the color of want in colors, or
// transparent where colors has none.
func pixelIs(f *art.Frame, x, y int, colors map[byte]RGB, want byte) bool {
	c, opaque := colors[want]
	got, _ := f.Get(x, y)
	return got.Opaque == opaque && (!opaque || got.C == pix.RGB{R: c[0], G: c[1], B: c[2]})
}

// officePackWith loads a copy of the office's pack, in which the sprite file
// text is the art "fig" and the palette has the new keys added.
func officePackWith(t *testing.T, manifest string, added []NewKey, text string) *art.Pack {
	t.Helper()
	var lines strings.Builder
	for _, n := range added {
		lines.WriteString(n.Line() + "\n")
	}
	manifest = strings.Replace(manifest, "[palette]\n", "[palette]\n"+lines.String(), 1) +
		"\n[sprites.fig]\nframes = [\"fig.sprite\"]\nframe_ms = 100\n"
	fsys := fstest.MapFS{"themes/t/pack.toml": {Data: []byte(manifest)}}
	err := fs.WalkDir(assets.FS, "themes/office/sprites", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(assets.FS, path)
		fsys["themes/t/sprites/"+d.Name()] = &fstest.MapFile{Data: data}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	fsys["themes/t/sprites/fig.sprite"] = &fstest.MapFile{Data: []byte(text)}
	pack, err := art.LoadPack(fsys, "themes/t")
	if err != nil {
		t.Fatalf("the pack does not load: %v\n%s", err, text)
	}
	return pack
}
