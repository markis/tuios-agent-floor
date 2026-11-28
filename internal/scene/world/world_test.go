package world

import (
	"errors"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"tuios-office/assets"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/theme"
)

// officeFile is the office theme's theme.toml, as embedded.
func officeFile(tb testing.TB) string {
	tb.Helper()
	b, err := fs.ReadFile(assets.FS, "themes/office/theme.toml")
	if err != nil {
		tb.Fatal(err)
	}
	return string(b)
}

// officeFS is a copy of the embedded office theme, which a test adds themes
// to or changes.
func officeFS(tb testing.TB) fstest.MapFS {
	tb.Helper()
	fsys := fstest.MapFS{}
	err := fs.WalkDir(assets.FS, "themes/office", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(assets.FS, p)
		if err != nil {
			return err
		}
		fsys[p] = &fstest.MapFile{Data: b}
		return nil
	})
	if err != nil {
		tb.Fatal(err)
	}
	return fsys
}

// officePack is the embedded office pack, loaded once for every test.
var officePack = sync.OnceValues(func() (*art.Pack, error) { return art.LoadPack(assets.FS, "themes/office") })

// testLoader loads themes from fsys, the office's pack loaded once: a copy of
// the office in fsys leaves its pack as embedded, and parsing it again for
// each of hundreds of loads would only slow the tests.
func testLoader(fsys fs.FS) *loader {
	return &loader{fsys: fsys, pack: func(f fs.FS, dir string) (*art.Pack, error) {
		if dir == "themes/office" {
			return officePack()
		}
		return art.LoadPack(f, dir)
	}}
}

// lineIn is the 1-based line of src that is want, 0 where none is.
func lineIn(src, want string) int {
	for i, l := range strings.Split(src, "\n") {
		if l == want {
			return i + 1
		}
	}
	return 0
}

func TestTheOfficeThemeLoads(t *testing.T) {
	w, err := Load("office")
	if err != nil {
		t.Fatal(err)
	}
	if w.Name != "office" || w.Base != "" || w.Layout != "office" {
		t.Errorf("name %q, base %q, layout %q; want office, none, office", w.Name, w.Base, w.Layout)
	}
	if got, ok := w.Variant("nope"); ok || got != nil {
		t.Errorf("Variant(nope) = %v, %t; want none", got, ok)
	}
	embedded, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w.Pack, embedded) {
		t.Error("the office's pack is not its embedded pack, loaded")
	}
}

// The office's variants are its six files, parsed, in its order, and Variant
// finds each by name.
func TestTheOfficesVariantsAreItsFilesInItsOrder(t *testing.T) {
	w, err := Load("office")
	if err != nil {
		t.Fatal(err)
	}
	order := []string{"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"}
	if len(w.Variants) != len(order) {
		t.Fatalf("%d variants, want %d", len(w.Variants), len(order))
	}
	for i, name := range order {
		src, err := fs.ReadFile(assets.FS, "themes/office/variants/"+name+".toml")
		if err != nil {
			t.Fatal(err)
		}
		want, err := theme.Parse(name, src)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(w.Variants[i], want) {
			t.Errorf("variant %d is not %s's file, parsed", i, name)
		}
		if got, ok := w.Variant(name); !ok || got != w.Variants[i] {
			t.Errorf("Variant(%q) = %v, %t", name, got, ok)
		}
	}
}

func TestTheOfficesPartsAreOfTodaysKinds(t *testing.T) {
	w, err := Load("office")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{
		"floor": w.Parts.Floor.Kind, "wall": w.Parts.Wall.Kind, "window": w.Parts.Window.Kind,
		"view": w.Parts.View.Kind, "sign": w.Parts.Sign.Kind, "door": w.Parts.Door.Kind,
		"clock": w.Parts.Clock.Kind, "light": w.Parts.Light.Kind, "glass": w.Parts.Glass.Kind,
		"furniture": w.Parts.Furniture.Kind, "figures": w.Figures.Kind,
	}
	want := map[string]string{
		"floor": "speckle", "wall": "band", "window": "frame", "view": "city-sky", "sign": "neon",
		"door": "elevator", "clock": "dial", "light": "falloff", "glass": "see-through",
		"furniture": "recolour", "figures": "recolour",
	}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("kinds %v, want %v", kinds, want)
	}
	p := &w.Parts
	if p.Floor.Speckle == nil || p.Wall.Band == nil || p.Window.Frame == nil || p.View.CitySky == nil ||
		p.Sign.Neon == nil || p.Door.Elevator == nil || p.Clock.Dial == nil || p.Light.Falloff == nil ||
		p.Glass.SeeThrough == nil || p.Furniture.Recolour == nil || w.Figures.Recolour == nil {
		t.Error("a part of the office holds no values of its kind")
	}
	if w.Signals != (Signals{true, true, true, true, true, true, true}) {
		t.Errorf("signals %+v, want every one on", w.Signals)
	}
}

// Load parses afresh on every call: two loads share no part.
func TestEachLoadIsItsOwn(t *testing.T) {
	a, err := Load("office")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Load("office")
	if err != nil {
		t.Fatal(err)
	}
	if a == b || a.Parts.Floor.Speckle == b.Parts.Floor.Speckle {
		t.Error("two loads share their parts")
	}
	if !reflect.DeepEqual(a.Parts, b.Parts) || !reflect.DeepEqual(a.Figures, b.Figures) {
		t.Error("two loads of one theme differ")
	}
}

// Every part is a Kind and one pointer per kind it may take, each tagged with
// its kind's name, so that a later kind is one more pointer.
func TestEveryPartIsAKindAndItsKinds(t *testing.T) {
	parts := []reflect.Type{reflect.TypeFor[Figures]()}
	for f := range reflect.TypeFor[Parts]().Fields() {
		parts = append(parts, f.Type)
	}
	for _, p := range parts {
		k, ok := p.FieldByName("Kind")
		if !ok || k.Type.Kind() != reflect.String {
			t.Errorf("%s has no Kind string", p.Name())
			continue
		}
		var kinds []string
		for f := range p.Fields() {
			if f.Name == "Kind" {
				continue
			}
			name := f.Tag.Get("kind")
			if name == "" || f.Type.Kind() != reflect.Pointer || f.Type.Elem().Kind() != reflect.Struct {
				t.Errorf("%s.%s is not a pointer to a kind's values, tagged with its name", p.Name(), f.Name)
			}
			if slices.Contains(kinds, name) {
				t.Errorf("%s has two kinds called %q", p.Name(), name)
			}
			kinds = append(kinds, name)
		}
		if len(kinds) == 0 {
			t.Errorf("%s has no kind", p.Name())
		}
	}
}

func TestTheNamesAreTheEmbeddedThemes(t *testing.T) {
	if got := Names(); !slices.Contains(got, "office") {
		t.Errorf("Names() = %v, want office among them", got)
	}
	want := []string{"catppuccin", "cyberpunk", "dracula", "gruvbox", "normal", "tokyo-night"}
	if got := VariantNames("office"); !reflect.DeepEqual(got, want) {
		t.Errorf("VariantNames(office) = %v, want %v", got, want)
	}
	for _, bad := range []string{"", "nope", "..", "office/variants", "../themes/office"} {
		if got := VariantNames(bad); got != nil {
			t.Errorf("VariantNames(%q) = %v, want none", bad, got)
		}
		if w, err := Load(bad); err == nil || w != nil {
			t.Errorf("Load(%q) = %v, %v; want an error", bad, w, err)
		}
	}
}

// Names and VariantNames read directories alone: a theme whose files do not
// parse is still listed, with its variants.
func TestTheNamesParseNothing(t *testing.T) {
	fsys := officeFS(t)
	fsys["themes/broken/theme.toml"] = &fstest.MapFile{Data: []byte("[[[ this is no TOML")}
	fsys["themes/broken/variants/dusk.toml"] = &fstest.MapFile{Data: []byte("nor is this")}
	fsys["themes/broken/variants/notes.txt"] = &fstest.MapFile{Data: []byte("not a variant")}
	fsys["themes/empty/README"] = &fstest.MapFile{Data: []byte("a directory with no theme.toml")}
	fsys["themes/stray.toml"] = &fstest.MapFile{Data: []byte("a file, not a theme")}
	if got, want := names(fsys), []string{"broken", "office"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
	if got, want := variantNames(fsys, "broken"), []string{"dusk"}; !reflect.DeepEqual(got, want) {
		t.Errorf("variantNames(broken) = %v, want %v", got, want)
	}
	_, err := testLoader(fsys).load("broken")
	var we *Error
	if !errors.As(err, &we) || we.File != "themes/broken/theme.toml" || we.Line != 1 || !errors.Is(err, errSyntax) {
		t.Errorf("loading the broken theme: %v", err)
	}
}

// derivedFile is a theme on the office that sets its own floor and signals,
// and its own one variant.
const derivedFile = `base = "office"
variants = ["dusk"]

[parts.floor]
kind = "speckle"
period = 5
mix = [1, 2, 3, 4]
light_codes = [0]
dark_codes = [1]

[signals]
monitor_glow = false
idle_dim = false
halo = false
face_tint = false
token_tower = false
neon_alert = false
neon_dim = false
`

// A theme takes from its base every part it does not set, and a part it sets
// is its own whole.
func TestABaseLendsWhatAThemeLeavesOut(t *testing.T) {
	fsys := officeFS(t)
	fsys["themes/derived/theme.toml"] = &fstest.MapFile{Data: []byte(derivedFile)}
	fsys["themes/derived/variants/dusk.toml"] = fsys["themes/office/variants/dracula.toml"]
	l := testLoader(fsys)
	w, err := l.load("derived")
	if err != nil {
		t.Fatal(err)
	}
	office, err := l.load("office")
	if err != nil {
		t.Fatal(err)
	}
	if w.Name != "derived" || w.Base != "office" || w.Layout != "office" {
		t.Errorf("name %q, base %q, layout %q", w.Name, w.Base, w.Layout)
	}
	want := Speckle{Period: 5, Mix: [4]int{1, 2, 3, 4}, LightCodes: []int{0}, DarkCodes: []int{1}}
	if !reflect.DeepEqual(*w.Parts.Floor.Speckle, want) {
		t.Errorf("floor %+v, want %+v", *w.Parts.Floor.Speckle, want)
	}
	if w.Signals != (Signals{}) {
		t.Errorf("signals %+v, want none", w.Signals)
	}
	parts := w.Parts
	parts.Floor = office.Parts.Floor
	if !reflect.DeepEqual(parts, office.Parts) || !reflect.DeepEqual(w.Figures, office.Figures) {
		t.Error("the parts the theme leaves out are not its base's")
	}
	if w.Pack != office.Pack {
		t.Error("a theme with no pack of its own does not draw with its base's")
	}
	if len(w.Variants) != 1 || w.Variants[0].Name != "dusk" {
		t.Errorf("variants %v, want its own dusk alone", w.Variants)
	}
}

// loadErr loads the theme name from fsys, failing t unless the error is a
// theme file's naming file and line, and wraps want.
func loadErr(t *testing.T, fsys fs.FS, name string, want error, file string, line int) {
	t.Helper()
	w, err := testLoader(fsys).load(name)
	if err == nil || w != nil {
		t.Fatalf("loaded %q, want an error", name)
	}
	var we *Error
	if !errors.As(err, &we) || we.File != file || we.Line != line || !errors.Is(err, want) {
		t.Errorf("got %v, want %q at %s:%d", err, want, file, line)
	}
}

func TestABaseCycleIsALoadError(t *testing.T) {
	fsys := officeFS(t)
	fsys["themes/a/theme.toml"] = &fstest.MapFile{Data: []byte("# a\nbase = \"b\"\n")}
	fsys["themes/b/theme.toml"] = &fstest.MapFile{Data: []byte("\n\nbase = \"a\"\n")}
	loadErr(t, fsys, "a", errBaseCycle, "themes/b/theme.toml", 3)
	fsys["themes/self/theme.toml"] = &fstest.MapFile{Data: []byte("base = \"self\"\n")}
	loadErr(t, fsys, "self", errBaseCycle, "themes/self/theme.toml", 1)
	_, err := testLoader(fsys).load("a")
	if err == nil || !strings.Contains(err.Error(), "a -> b -> a") {
		t.Errorf("a cycle's error names no chain: %v", err)
	}
}

func TestAMissingBaseIsALoadError(t *testing.T) {
	fsys := officeFS(t)
	fsys["themes/a/theme.toml"] = &fstest.MapFile{Data: []byte("variants = [\"x\"]\nbase = \"nope\"\n")}
	loadErr(t, fsys, "a", errNoBase, "themes/a/theme.toml", 2)
	fsys["themes/a/theme.toml"] = &fstest.MapFile{Data: []byte("base = \"../office\"\n")}
	loadErr(t, fsys, "a", errName, "themes/a/theme.toml", 1)
}

func TestAnUnknownKindIsALoadError(t *testing.T) {
	src := officeFile(t)
	fsys := officeFS(t)
	fsys["themes/office/theme.toml"] = &fstest.MapFile{Data: []byte(strings.Replace(src, `kind = "speckle"`, `kind = "tiles"`, 1))}
	loadErr(t, fsys, "office", errUnknownKind, "themes/office/theme.toml", lineIn(src, `kind = "speckle"`))
	_, err := testLoader(fsys).load("office")
	if err == nil || !strings.Contains(err.Error(), `"tiles"`) || !strings.Contains(err.Error(), "speckle") {
		t.Errorf("an unknown kind's error names neither it nor the kinds there are: %v", err)
	}
}

// Each edit of the office's theme.toml is refused, naming the line it made.
func TestWhatIsWrongWithAThemeNamesItsLine(t *testing.T) {
	src := officeFile(t)
	const file = "themes/office/theme.toml"
	for _, c := range []struct {
		name, old, new string
		want           error
		line           string // the line of src the error names; "" is line 1
	}{
		{"an unknown key", "period = 17", "periods = 17\nperiod = 17", errUnknownKey, "period = 17"},
		{"a misspelled key", "period = 17", "perod = 17", errUnknownKey, "period = 17"},
		{"a missing key", "period = 17\n", "", errMissing, "[parts.floor]"},
		{"a zero period", "period = 17", "period = 0", errRange, "period = 17"},
		{"a huge period", "period = 17", "period = 9223372036854775807", errRange, "period = 17"},
		{"a negative code", "light_codes = [0, 1]", "light_codes = [-1, 1]", errRange, "light_codes = [0, 1]"},
		{"a code past the period", "light_codes = [0, 1]", "light_codes = [0, 17]", errInvalid, "light_codes = [0, 1]"},
		{"no codes", "light_codes = [0, 1]", "light_codes = []", errRange, "light_codes = [0, 1]"},
		{"a mix too short", "mix = [73, 151, 11, 37]", "mix = [73, 151, 11]", errType, "mix = [73, 151, 11, 37]"},
		{"a string for a number", "period = 17", `period = "17"`, errType, "period = 17"},
		{"a float for a whole number", "period = 17", "period = 17.0", errType, "period = 17"},
		{"a share past one", "horizon_at = 0.7", "horizon_at = 1.7", errRange, "horizon_at = 0.7"},
		{"not a number", "horizon_at = 0.7", "horizon_at = nan", errRange, "horizon_at = 0.7"},
		{"an infinite share", "horizon_at = 0.7", "horizon_at = inf", errRange, "horizon_at = 0.7"},
		{"a malformed color", `blaze = "#ffa03c"`, `blaze = "#ffa03"`, errType, `blaze = "#ffa03c"`},
		{"a color that is no string", `blaze = "#ffa03c"`, `blaze = 16752700`, errType, `blaze = "#ffa03c"`},
		{"a key of two characters", `cup_key = "V"`, `cup_key = "VV"`, errType, `cup_key = "V"`},
		{"an empty key", `cup_key = "V"`, `cup_key = ""`, errType, `cup_key = "V"`},
		{"a byte that is no character", `cup_key = "V"`, "cup_key = \"\xff\"", errSyntax, `cup_key = "V"`},
		{"a kind that is no string", `kind = "speckle"`, `kind = 3`, errType, `kind = "speckle"`},
		{"a part with no kind", `kind = "speckle"` + "\n", "", errMissing, "[parts.floor]"},
		{"an unknown part", "[parts.floor]", "[parts.ceiling]\nkind = \"plain\"\n\n[parts.floor]", errUnknownKey, ""},
		{"a part that is no table", "[parts.wall]\nkind = \"band\"", "[parts]\nwall = 3", errType, ""},
		{"a missing part", "[parts.wall]\nkind = \"band\"\n", "", errMissing, ""},
		{"a missing layout", `layout = "office"` + "\n", "", errMissing, ""},
		{"a layout that is a path", `layout = "office"`, `layout = "../office"`, errName, `layout = "office"`},
		{"a missing signal", "neon_dim = true\n", "", errMissing, "[signals]"},
		{"a signal that is no bool", "neon_dim = true", "neon_dim = 1", errType, "neon_dim = true"},
		{"an unknown variant", `"gruvbox"]`, `"gruvbox", "nope"]`, errVariant, ""},
		{"a variant named twice", `"gruvbox"]`, `"gruvbox", "normal"]`, errVariant, ""},
		{"a variant left out", `, "gruvbox"]`, `]`, errVariant, ""},
		{"a door the pack does not draw", `sprite = "door"`, `sprite = "trapdoor"`, errArt, `sprite = "door"`},
		{"a dial of uneven rows", `"..RRR..",`, `"..RRR.",`, errInvalid, "rows = ["},
		{"a dial with an unknown ink", `"..RRR..",`, `"..RQR..",`, errInvalid, "rows = ["},
		{"an unknown pose", `typing = "typing"`, `typing = "typing"` + "\ndancing = \"typing\"", errInvalid, "[figures.poses]"},
		{"a missing pose", `typing = "typing"` + "\n", "", errInvalid, "[figures.poses]"},
		{"a pose the pack does not draw", `typing = "typing"`, `typing = "dancing"`, errArt, `typing = "typing"`},
		{"a misspelled variants list", "variants = [", "old_variants = [", errUnknownKey, ""},
		{"no variants list", `variants = ["normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"]` + "\n", "", errMissing, ""},
		{
			"an empty variants list", `variants = ["normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"]`, "variants = []",
			errRange, `variants = ["normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"]`,
		},
		{"a dial smaller than the room's clock", `"..RRR..",` + "\n", "", errArt, "rows = ["},
		{
			"a starved neon at full power", "vacant = { alert = 0.0, power = 0.16 }", "vacant = { alert = 0.0, power = 1.0 }", errInvalid,
			"vacant = { alert = 0.0, power = 0.16 }",
		},
		{"a flash past the stutter", "[4125, 4250]", "[4125, 5250]", errInvalid, ""},
		{"a block wider at its least than its most", "block_w = [2, 5]", "block_w = [6, 5]", errInvalid, "block_w = [2, 5]"},
	} {
		if !strings.Contains(src, c.old) {
			t.Errorf("%s: the office's theme.toml holds no %q", c.name, c.old)
			continue
		}
		edited := strings.Replace(src, c.old, c.new, 1)
		fsys := officeFS(t)
		fsys["themes/office/theme.toml"] = &fstest.MapFile{Data: []byte(edited)}
		line := 1
		if c.line != "" {
			line = lineIn(src, c.line)
		}
		w, err := testLoader(fsys).load("office")
		var we *Error
		switch {
		case err == nil || w != nil:
			t.Errorf("%s: loaded", c.name)
		case !errors.As(err, &we) || we.File != file || !errors.Is(err, c.want):
			t.Errorf("%s: got %v, want %q in %s", c.name, err, c.want, file)
		case c.line != "" && we.Line != line:
			t.Errorf("%s: got %v, want line %d", c.name, err, line)
		case c.line == "" && we.Line < 1:
			t.Errorf("%s: got %v, which names no line", c.name, err)
		}
	}
}

// A variant's own error names its file, under the theme's directory.
func TestAVariantsErrorNamesItsFile(t *testing.T) {
	fsys := officeFS(t)
	fsys["themes/office/variants/dracula.toml"] = &fstest.MapFile{Data: []byte("display_name = 3\n")}
	_, err := testLoader(fsys).load("office")
	if err == nil || !strings.HasPrefix(err.Error(), "themes/office/variants/dracula.toml:1: ") {
		t.Errorf("got %v", err)
	}
	if _, ok := errors.AsType[*theme.Error](err); !ok {
		t.Errorf("%v is not the variant's own error", err)
	}
}

// A theme with neither a pack of its own nor a base has nothing to draw with.
func TestAThemeWithNoPackAndNoBaseIsALoadError(t *testing.T) {
	fsys := officeFS(t)
	fsys["themes/bare/theme.toml"] = fsys["themes/office/theme.toml"]
	fsys["themes/bare/variants/normal.toml"] = fsys["themes/office/variants/normal.toml"]
	src := strings.Replace(officeFile(t), `"normal", "cyberpunk", "dracula", "tokyo-night", "catppuccin", "gruvbox"`, `"normal"`, 1)
	fsys["themes/bare/theme.toml"] = &fstest.MapFile{Data: []byte(src)}
	loadErr(t, fsys, "bare", errNoPack, "themes/bare/theme.toml", 1)
}

// A sign whose stutter flashes faster than the photosensitive allow is
// refused: a flash, or the dark after it, the cycle's wrap too, shorter than
// the least the neon keeps to, flashes out of order, or more in a second than
// it allows. The office's own stutter keeps to all of it.
func TestAStutterThatFlashesTooFastIsALoadError(t *testing.T) {
	src := officeFile(t)
	const file = "themes/office/theme.toml"
	const office = "stutter_flashes_ms = [[1875, 2000], [2125, 2250], [2375, 2500], [4125, 4250]]"
	line := lineIn(src, office)
	if line == 0 {
		t.Fatalf("the office's theme.toml holds no %q", office)
	}
	for _, c := range []struct{ name, stutter, flashes, says string }{
		{"a flash of 75 ms", "5000", "[[1875, 1950], [2125, 2250]]", "lasts at least 100 ms"},
		{"a flash of 1 ms", "5000", "[[1875, 1876]]", "lasts at least 100 ms"},
		{"a dark of 50 ms", "5000", "[[1875, 2000], [2050, 2250]]", "lasts at least 100 ms"},
		{"a dark of 60 ms at the wrap", "5000", "[[50, 2000], [4125, 4990]]", "lasts at least 100 ms"},
		{"flashes out of order", "5000", "[[2125, 2250], [1875, 2000]]", "after the flash before it"},
		{"overlapping flashes", "5000", "[[1875, 2200], [2100, 2300]]", "after the flash before it"},
		{"four flashes in a second", "5000", "[[1000, 1100], [1200, 1300], [1400, 1500], [1600, 1700]]", "at most 3"},
		{"a short stutter of one flash", "200", "[[0, 100]]", "at most 3"},
	} {
		edited := strings.Replace(src, office, "stutter_flashes_ms = "+c.flashes, 1)
		edited = strings.Replace(edited, "stutter_ms = 5000", "stutter_ms = "+c.stutter, 1)
		fsys := officeFS(t)
		fsys[file] = &fstest.MapFile{Data: []byte(edited)}
		w, err := testLoader(fsys).load("office")
		var we *Error
		switch {
		case err == nil || w != nil:
			t.Errorf("%s: loaded", c.name)
		case !errors.As(err, &we) || we.File != file || we.Line != line || !errors.Is(err, errInvalid):
			t.Errorf("%s: got %v, want %q at %s:%d", c.name, err, errInvalid, file, line)
		case !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), "photosensitive"):
			t.Errorf("%s: %v says neither %q nor why", c.name, err, c.says)
		}
	}
	// Today's three flashes in 625 ms, each flash and each dark 125 ms or
	// more, and three of the least.
	for _, flashes := range []string{"[[1875, 2000], [2125, 2250], [2375, 2500], [4125, 4250]]", "[[0, 100], [200, 300], [400, 500]]"} {
		fsys := officeFS(t)
		fsys[file] = &fstest.MapFile{Data: []byte(strings.Replace(src, office, "stutter_flashes_ms = "+flashes, 1))}
		if _, err := testLoader(fsys).load("office"); err != nil {
			t.Errorf("%s: %v", flashes, err)
		}
	}
}

// A figures kind whose recolour keys are not keys of the pack's palette is
// refused, naming the key: its agents would be drawn in the pack's colors.
func TestAFigureKeyThePalettesLackIsALoadError(t *testing.T) {
	src := officeFile(t)
	const file = "themes/office/theme.toml"
	const office = `keys = { shirt = "B", pants = "P", hair = "H", skin = "S" }`
	line := lineIn(src, office)
	if line == 0 {
		t.Fatalf("the office's theme.toml holds no %q", office)
	}
	for _, c := range []struct{ name, keys string }{
		{"shirt", `keys = { shirt = "¿", pants = "P", hair = "H", skin = "S" }`},
		{"pants", `keys = { shirt = "B", pants = "¿", hair = "H", skin = "S" }`},
		{"hair", `keys = { shirt = "B", pants = "P", hair = "¿", skin = "S" }`},
		{"skin", `keys = { shirt = "B", pants = "P", hair = "H", skin = "¿" }`},
	} {
		fsys := officeFS(t)
		fsys[file] = &fstest.MapFile{Data: []byte(strings.Replace(src, office, c.keys, 1))}
		w, err := testLoader(fsys).load("office")
		var we *Error
		switch {
		case err == nil || w != nil:
			t.Errorf("%s: loaded", c.name)
		case !errors.As(err, &we) || we.File != file || we.Line != line || !errors.Is(err, errKey):
			t.Errorf("%s: got %v, want %q at %s:%d", c.name, err, errKey, file, line)
		case !strings.Contains(err.Error(), c.name+` "¿"`):
			t.Errorf("%s: %v names neither the key nor its character", c.name, err)
		}
	}
}
