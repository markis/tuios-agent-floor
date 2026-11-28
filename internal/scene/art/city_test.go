package art

import (
	"image"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"tuios-office/assets"
)

func bundled(t *testing.T) *Pack {
	t.Helper()
	pack, err := LoadBundled()
	if err != nil {
		t.Fatal(err)
	}
	return pack
}

// The bundled city's nine buildings, their sizes and planes read off
// the office theme's pack.toml and its sprites (notes §4).
func TestTheBundledCityHasItsNineBuildings(t *testing.T) {
	pack := bundled(t)
	names := make([]string, 0, len(pack.Buildings()))
	byName := map[string]*Building{}
	for _, b := range pack.Buildings() {
		names = append(names, b.Name)
		byName[b.Name] = b
	}
	if want := strings.Fields("curtain dome low setback sign slab spire twin walkup"); !slices.Equal(names, want) {
		t.Fatalf("buildings %v, want %v", names, want)
	}
	spire, slab, low := byName["spire"], byName["slab"], byName["low"]
	if !slices.Equal(spire.Planes, []CityPlane{NearPlane}) {
		t.Errorf("spire stands in %v, want only the near plane", spire.Planes)
	}
	if w, h := spire.Size(); w != 4 || h != 18 {
		t.Errorf("spire is %dx%d, want 4x18", w, h)
	}
	if !slab.StandsIn(MidPlane) || !slab.StandsIn(NearPlane) {
		t.Errorf("slab stands in %v, want both planes", slab.Planes)
	}
	if w, h := low.Size(); w != 6 || h != 6 {
		t.Errorf("low is %dx%d, want 6x6", w, h)
	}
	if !low.StandsIn(MidPlane) || low.StandsIn(NearPlane) {
		t.Errorf("low stands in %v, want only the middle plane", low.Planes)
	}
	if pack.CityKey(Glass) != '0' || pack.CityKey(Sign) != '=' {
		t.Errorf("glass in %q and sign in %q, want '0' and '='", pack.CityKey(Glass), pack.CityKey(Sign))
	}
	if i := slices.IndexFunc(pack.loaded, func(name string) bool { return strings.Contains(name, "@") }); i >= 0 {
		t.Errorf("loaded %q", pack.loaded[i])
	}
}

func TestEveryMaterialHasItsCityName(t *testing.T) {
	names := make([]string, 0, len(Materials))
	for _, m := range Materials {
		names = append(names, m.Name())
	}
	if want := strings.Fields("facade shade roof glass mullion detail sign"); !slices.Equal(names, want) {
		t.Errorf("materials %v, want %v", names, want)
	}
}

// pack/load.rs:398 runs_of; the premise read off the sprites (notes §4).
func TestABuildingsWindowsAreItsGlassRuns(t *testing.T) {
	pack := bundled(t)
	for _, c := range []struct {
		name  string
		count int
		first image.Point
	}{{"slab", 24, image.Pt(1, 3)}, {"spire", 4, image.Pt(1, 9)}} {
		i := slices.IndexFunc(pack.Buildings(), func(b *Building) bool { return b.Name == c.name })
		if i < 0 {
			t.Fatalf("no %s", c.name)
		}
		windows := pack.Buildings()[i].Windows
		if len(windows) != c.count {
			t.Fatalf("%s has %d windows, want %d", c.name, len(windows), c.count)
		}
		for j, w := range windows {
			if len(w) != 1 {
				t.Errorf("%s window %d is %v, want one cell", c.name, j, w)
			}
		}
		if !slices.Equal(windows[0], []image.Point{c.first}) {
			t.Errorf("%s's first window is %v, want [%v]", c.name, windows[0], c.first)
		}
	}
}

// pack/load.rs:398 runs_of: a run grows 4-connected, its cells sorted by x then
// y, the runs in the raster order of their first cells.
func TestAWindowIsAFourConnectedRunSortedByColumn(t *testing.T) {
	s, err := ParseSprite("@frame 0\nA A . A\n. A . A\nA . . .\n", miniPalette()) //nolint:dupword // sprite rows, not prose
	if err != nil {
		t.Fatal(err)
	}
	glass, _ := s.palette.IndexOf('A')
	got := runsOf(s.indexed[0], glass)
	want := [][]image.Point{
		{image.Pt(0, 0), image.Pt(1, 0), image.Pt(1, 1)},
		{image.Pt(3, 0), image.Pt(3, 1)},
		{image.Pt(0, 2)},
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("runs %v, want %v", got, want)
	}
}

// bundledManifest is the office theme's pack.toml text.
func bundledManifest(t *testing.T) string {
	t.Helper()
	b, err := fs.ReadFile(assets.FS, officeDir+"/"+manifestName)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// pack/load.rs:107-185 and 352-396: each refusal names what is wrong.
func TestABadCityIsRefused(t *testing.T) {
	const spire = "sprite = \"building_spire.sprite\"\nplanes = [\"near\"]\n"
	src := bundledManifest(t)
	for _, c := range []struct {
		name, from, to string
		files          packFiles
		want           string
	}{
		{
			"no material", "sign = \"=\"\n", "sign = \"=\"\nneon = \"=\"\n", nil,
			`[city] names "neon", which is no material`,
		},
		{
			"a material missing", "glass = \"0\"\n", "", nil,
			"[city] names no key for glass",
		},
		{
			"a long key", "glass = \"0\"\n", "glass = \"00\"\n", nil,
			`[city] glass "00" must be exactly one character`,
		},
		{
			"a clear key", "glass = \"0\"\n", "glass = \".\"\n", nil,
			`[city] glass '.' is not an opaque key of [palette]`,
		},
		{
			"a shared key", "shade = \"-\"\n", "shade = \"+\"\n", nil,
			`[city] draws two materials in '+': facade and shade`,
		},
		{
			"no planes", spire, "sprite = \"building_spire.sprite\"\n", nil,
			`building "spire" names no planes to stand in`,
		},
		{
			"no such plane", spire, "sprite = \"building_spire.sprite\"\nplanes = [\"far\"]\n", nil,
			`building "spire" stands in "far": the planes are "mid" and "near"`,
		},
		{
			"two frames", spire, "sprite = \"two.sprite\"\nplanes = [\"near\"]\n",
			packFiles{"two.sprite": "@frame 0\n+\n@frame 1\n+\n"},
			"building two.sprite has 2 frames; it must have exactly one",
		},
		{
			"another key", spire, "sprite = \"off.sprite\"\nplanes = [\"near\"]\n",
			packFiles{"off.sprite": "@frame 0\n+ + .\n+ n +\n"},
			"building off.sprite draws (1, 1) outside its [city] materials",
		},
		{
			"no density", "[buildings.\"spire@4x\"]", "[buildings.\"spire@1x\"]", nil,
			`[buildings] key "spire@1x" names no density`,
		},
	} {
		edited := strings.Replace(src, c.from, c.to, 1)
		if edited == src {
			t.Fatalf("%s: the manifest holds no %q", c.name, c.from)
		}
		_, err := loadPackOver(nil, manifestName, edited, func(name string) (string, error) {
			if s, ok := c.files[name]; ok {
				return s, nil
			}
			b, err := fs.ReadFile(assets.FS, officeDir+"/"+spritesDir+"/"+name)
			if err != nil {
				return "", &missingFrameError{name}
			}
			return string(b), nil
		})
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: got %v, want %s", c.name, err, c.want)
		}
	}
}

// A pack needs its [city]: without one no material has a key.
func TestAPackWithoutACityIsRefused(t *testing.T) {
	const want = "[city] names no key for facade"
	m, files := filledManifest("")
	pack, err := loadPackOver(nil, manifestName, m, lookupIn(files))
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.Buildings()) != 0 {
		t.Errorf("%d buildings", len(pack.Buildings()))
	}
	if got := pack.CityKey(Glass); got != '{' {
		t.Errorf("CityKey(Glass) = %q", got)
	}
	cut := func(extra string) error {
		m, files := filledManifest(extra)
		_, err := loadPackOver(nil, manifestName, strings.Replace(m, fillerCityTable, "", 1), lookupIn(files))
		return err
	}
	if err := cut(""); err == nil || err.Error() != want {
		t.Errorf("no city: got %v", err)
	}
	if err := cut("[buildings.box]\nsprite = \"filler.sprite\"\nplanes = [\"mid\"]\n"); err == nil || err.Error() != want {
		t.Errorf("buildings without a city: got %v", err)
	}
}
