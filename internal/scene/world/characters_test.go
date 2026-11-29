package world

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/rng"
)

// castFile is a theme on the office whose figures are two characters, drawn in
// the office's own pieces: ada in each pose's own but typing_back, which an
// alias draws as typing, and bo in another pose's.
const castFile = `base = "office"
variants = ["day"]

[figures]
kind = "characters"
aliases = { typing_back = "typing" }
recolour_keys = ["B", "P", "H"]
recolour_sets = [
  ["#102030", "#405060", "#708090"],
  ["#a0b0c0", "#d0e0f0", "#203040"],
]
cap_inks = ["#ececec", "#2f6fde"]

[[figures.characters]]
name = "ada"

[figures.characters.poses]
seated = "seated"
typing = "typing"
standing = "standing"
walking = "walking"
walking_back = "walking_back"
seated_sleeping = "seated_sleeping"
seated_sleeping_alt = "seated_sleeping_alt"
holding_coffee = "holding_coffee"
back_couch = "back_couch"
walking_coffee = "walking_coffee"
side_seated = "side_seated"
seated_back = "seated_back"

[[figures.characters]]
name = "bo"

[figures.characters.poses]
seated = "standing"
typing = "seated"
standing = "seated"
walking = "walking_back"
walking_back = "walking"
seated_sleeping = "seated_sleeping_alt"
seated_sleeping_alt = "seated_sleeping"
holding_coffee = "standing"
back_couch = "seated_back"
walking_coffee = "walking"
side_seated = "seated"
seated_back = "back_couch"
typing_back = "seated_back"
`

const castTOML = "themes/cast/theme.toml"

// castFS is the office and the cast theme on it, its theme.toml src.
func castFS(t *testing.T, src string) fstest.MapFS {
	t.Helper()
	fsys := officeFS(t)
	fsys[castTOML] = &fstest.MapFile{Data: []byte(src)}
	fsys["themes/cast/variants/day.toml"] = fsys["themes/office/variants/normal.toml"]
	return fsys
}

// nthLineIn is the 1-based line of the n-th (from 1) line of src that is want,
// 0 where there are fewer.
func nthLineIn(src, want string, n int) int {
	for i, l := range strings.Split(src, "\n") {
		if l != want {
			continue
		}
		n--
		if n == 0 {
			return i + 1
		}
	}
	return 0
}

// A theme may bring characters: each drawn in every pose by art of its own,
// a pose it lacks drawn as the one an alias names, with the keys a recolour
// changes, the sets it changes them to, and the inks of the team caps.
func TestAThemeCanBringCharacters(t *testing.T) {
	w, err := testLoader(castFS(t, castFile)).load("cast")
	if err != nil {
		t.Fatal(err)
	}
	f := w.Figures
	if f.Kind != "characters" || f.Recolour != nil || f.Characters == nil {
		t.Fatalf("figures of kind %q, recolour %v, characters %v", f.Kind, f.Recolour, f.Characters)
	}
	c := f.Characters
	if len(c.Characters) != 2 || c.Characters[0].Name != "ada" || c.Characters[1].Name != "bo" {
		t.Fatalf("characters %+v, want ada and bo in the file's order", c.Characters)
	}
	if !reflect.DeepEqual(c.Aliases, map[string]string{"typing_back": "typing"}) {
		t.Errorf("aliases %v", c.Aliases)
	}
	if !reflect.DeepEqual(c.RecolourKeys, []rune{'B', 'P', 'H'}) {
		t.Errorf("recolour keys %q", c.RecolourKeys)
	}
	if len(c.RecolourSets) != 2 || c.RecolourSets[1][2] != (pix.RGB{R: 0x20, G: 0x30, B: 0x40}) {
		t.Errorf("recolour sets %v", c.RecolourSets)
	}
	if got := f.CapInks(); len(got) != 2 || got[1] != (pix.RGB{R: 0x2f, G: 0x6f, B: 0xde}) {
		t.Errorf("cap inks %v", got)
	}
}

// A character draws a pose with its own art for it, else with its own for the
// pose an alias names.
func TestAPoseACharacterLacksIsDrawnAsItsAlias(t *testing.T) {
	w, err := testLoader(castFS(t, castFile)).load("cast")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		character int
		pose      string
		want      string
	}{
		{0, "seated", "seated"},
		{0, "typing_back", "typing"}, // through the alias: ada has none of her own
		{1, "seated", "standing"},
		{1, "typing_back", "seated_back"}, // bo's own wins over the alias
	} {
		if got, ok := w.Figures.Characters.Draws(c.character, c.pose); !ok || got != c.want {
			t.Errorf("character %d draws %s with %q, %t; want %q", c.character, c.pose, got, ok, c.want)
		}
	}
}

// Figures of either kind have the inks of their team caps: the office's are
// its recoloured figures'.
func TestFiguresOfEveryKindHaveCapInks(t *testing.T) {
	office, err := testLoader(officeFS(t)).load("office")
	if err != nil {
		t.Fatal(err)
	}
	if got := office.Figures.CapInks(); len(got) == 0 || !reflect.DeepEqual(got, office.Figures.Recolour.CapInks) {
		t.Errorf("the office's cap inks are %v, not its recoloured figures'", got)
	}
}

// Every character must draw every pose, with its own art or through an alias:
// a theme in which one does not is refused as it loads, its error naming the
// character and the pose, at the line of that character.
func TestAMissingPoseIsRefusedAtLoad(t *testing.T) {
	boAt := nthLineIn(castFile, "[[figures.characters]]", 2)
	for _, c := range []struct {
		name, old, new string
		want           error
		line           int
		says           []string
	}{
		{
			"bo lacks one, and no alias gives it", `seated_sleeping = "seated_sleeping_alt"` + "\n", "",
			errInvalid, boAt,
			[]string{`"bo"`, "seated_sleeping"},
		},
		{
			"ada lacks the pose the alias names", "seated = \"seated\"\ntyping = \"typing\"\n", "seated = \"seated\"\n",
			errInvalid, nthLineIn(castFile, "[[figures.characters]]", 1),
			[]string{`"ada"`, "draws no typing,"},
		},
		{
			"bo draws one with art the pack lacks", `typing = "seated"`, `typing = "dancing"`,
			errArt, boAt,
			[]string{`"bo"`, "typing", `"dancing"`},
		},
		{
			"bo walks with art that has no stride", `walking = "walking_back"`, `walking = "seated"`,
			errArt, boAt,
			[]string{`"bo"`, "walking", "stride"},
		},
		{
			"bo has a pose no agent is drawn in", "typing_back = \"seated_back\"\n", "typing_back = \"seated_back\"\ndancing = \"seated\"\n",
			errInvalid, boAt,
			[]string{`"bo"`, "dancing"},
		},
		{
			"bo draws a pose with no name", `typing = "seated"`, `typing = "../seated"`,
			errInvalid, boAt,
			[]string{`"bo"`, "typing"},
		},
	} {
		if !strings.Contains(castFile, c.old) {
			t.Fatalf("%s: the cast file holds no %q", c.name, c.old)
		}
		src := strings.Replace(castFile, c.old, c.new, 1)
		w, err := testLoader(castFS(t, src)).load("cast")
		var we *Error
		switch {
		case err == nil || w != nil:
			t.Errorf("%s: loaded", c.name)
		case !errors.As(err, &we) || we.File != castTOML || we.Line != c.line || !errors.Is(err, c.want):
			t.Errorf("%s: got %v, want %q at %s:%d", c.name, err, c.want, castTOML, c.line)
		}
		for _, s := range c.says {
			if err != nil && !strings.Contains(err.Error(), s) {
				t.Errorf("%s: %v does not say %s", c.name, err, s)
			}
		}
	}
	// With the alias, the pose ada lacks is drawn: the theme loads.
	if _, err := testLoader(castFS(t, castFile)).load("cast"); err != nil {
		t.Errorf("the cast with every pose drawn: %v", err)
	}
}

// What else is wrong with a cast is refused, at the line of what is wrong.
func TestWhatIsWrongWithACastNamesItsLine(t *testing.T) {
	const (
		aliases = `aliases = { typing_back = "typing" }`
		keys    = `recolour_keys = ["B", "P", "H"]`
		set     = `["#102030", "#405060", "#708090"],`
		inks    = `cap_inks = ["#ececec", "#2f6fde"]`
	)
	before, _, _ := strings.Cut(castFile, "[[figures.characters]]")
	for _, c := range []struct {
		name, old, new string
		want           error
		line           string
	}{
		{"no characters", castFile, before, errMissing, "[figures]"},
		{"a character named twice", `name = "bo"`, `name = "ada"`, errInvalid, ""},
		{"a character with no plain name", `name = "bo"`, `name = "b o"`, errInvalid, ""},
		{"an alias of no pose", aliases, `aliases = { typing_back = "dancing" }`, errInvalid, aliases},
		{"an alias for no pose", aliases, `aliases = { dancing = "typing", typing_back = "typing" }`, errInvalid, aliases},
		{"an alias of itself", aliases, `aliases = { typing_back = "typing_back" }`, errInvalid, aliases},
		{"a key twice", keys, `recolour_keys = ["B", "P", "B"]`, errInvalid, keys},
		{"a key of two characters", keys, `recolour_keys = ["B", "P", "HH"]`, errType, keys},
		{"a key the pack lacks", keys, `recolour_keys = ["B", "P", "Ⓠ"]`, errKey, keys},
		{"a set too short", set, `["#102030", "#405060"],`, errInvalid, "recolour_sets = ["},
		{"a set too long", set, `["#102030", "#405060", "#708090", "#000000"],`, errInvalid, "recolour_sets = ["},
		{"a malformed color", `"#708090"`, `"#70809"`, errType, "recolour_sets = ["},
		{"no cap inks", inks, `cap_inks = []`, errRange, inks},
		{"no aliases key", aliases + "\n", "", errMissing, "[figures]"},
	} {
		if !strings.Contains(castFile, c.old) {
			t.Fatalf("%s: the cast file holds no %q", c.name, c.old)
		}
		w, err := testLoader(castFS(t, strings.Replace(castFile, c.old, c.new, 1))).load("cast")
		var we *Error
		switch {
		case err == nil || w != nil:
			t.Errorf("%s: loaded", c.name)
		case !errors.As(err, &we) || we.File != castTOML || !errors.Is(err, c.want):
			t.Errorf("%s: got %v, want %q in %s", c.name, err, c.want, castTOML)
		case c.line != "" && we.Line != lineIn(castFile, c.line):
			t.Errorf("%s: got %v, want line %d", c.name, err, lineIn(castFile, c.line))
		}
	}
	// A cast with no aliases, recolour keys or sets is a cast of its own colors:
	// each may be empty.
	bare := strings.NewReplacer(
		`aliases = { typing_back = "typing" }`, "aliases = {}",
		`recolour_keys = ["B", "P", "H"]`, "recolour_keys = []",
		"recolour_sets = [\n  [\"#102030\", \"#405060\", \"#708090\"],\n  [\"#a0b0c0\", \"#d0e0f0\", \"#203040\"],\n]", "recolour_sets = []",
		"seated_back = \"seated_back\"\n", "seated_back = \"seated_back\"\ntyping_back = \"typing_back\"\n",
	).Replace(castFile)
	w, err := testLoader(castFS(t, bare)).load("cast")
	if err != nil {
		t.Fatal(err)
	}
	if c := w.Figures.Characters; len(c.Aliases) != 0 || len(c.RecolourKeys) != 0 || len(c.RecolourSets) != 0 {
		t.Errorf("a bare cast has aliases %v, keys %q and sets %v", c.Aliases, c.RecolourKeys, c.RecolourSets)
	}
}

// A cast's theme.toml, however broken, loads or is refused with a line: it
// never panics the office.
func TestACastNeverPanicsTheLoader(t *testing.T) {
	loaded := 0
	for seed := range uint64(300) {
		src := mutate(castFile, rng.NewStream(seed))
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("seed %d: Load panicked: %v", seed, r)
				}
			}()
			w, err := testLoader(castFS(t, src)).load("cast")
			if err == nil {
				if w == nil {
					t.Errorf("seed %d: no world and no error", seed)
				}
				loaded++
				return
			}
			var we *Error
			if !errors.As(err, &we) || we.Line < 1 || we.File != castTOML {
				t.Errorf("seed %d: %v names no line of the cast's file", seed, err)
			}
		}()
	}
	t.Logf("%d of 300 mutations of the cast's theme.toml load", loaded)
	if loaded < 3 || loaded > 297 {
		t.Errorf("%d of 300 mutations load: the mutations reach too little of the loader", loaded)
	}
}

// Every pose a theme names is a piece of every pack, so that a cast may draw
// a pose in the office's own art.
func TestEveryPoseIsAPiece(t *testing.T) {
	for _, pose := range PoseNames {
		if !isPiece(pose) {
			t.Errorf("%s is no piece", pose)
		}
	}
}
