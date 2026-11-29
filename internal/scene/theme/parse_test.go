package theme

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"tuios-agent-floor/assets"
)

func TestEveryVariantParses(t *testing.T) {
	entries, err := fs.ReadDir(assets.FS, "themes/office/variants")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(order) || len(office()) != len(order) {
		t.Fatalf("%d files, %d themes, want %d", len(entries), len(office()), len(order))
	}
	for i, name := range order {
		th, err := Parse(name, []byte(variantSource(t, name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if th.Name != name || !reflect.DeepEqual(th, office()[i]) {
			t.Errorf("%s: the office's variant %d is %q, want the parsed file", name, i, office()[i].Name)
		}
	}
}

func variantSource(tb testing.TB, name string) string {
	tb.Helper()
	src, err := fs.ReadFile(assets.FS, "themes/office/variants/"+name+".toml")
	if err != nil {
		tb.Fatal(err)
	}
	return string(src)
}

func TestParseRefusesWhatItCannotTrust(t *testing.T) {
	base := variantSource(t, "normal")
	cases := []struct {
		name, src, want string
	}{
		{"unknown key", strings.Replace(base, "wall_trim =", "wall_trimm =", 1), `unknown key "surface.wall_trimm"`},
		{"unknown table", base + "\n[extra]\nx = \"#000000\"\n", `unknown key "extra"`},
		{"missing key", strings.Replace(base, "wall_trim = \"#505064\"\n", "", 1), "[surface] is missing wall_trim"},
		{"missing table", strings.Replace(base, "[effects]", "[effectz]", 1), "unknown key"},
		{"bad color", strings.Replace(base, `"#383846"`, `"#38384"`, 1), "malformed color"},
		{"bad digit", strings.Replace(base, `"#383846"`, `"#38384g"`, 1), "malformed color"},
		{"color not a string", strings.Replace(base, `"#383846"`, `3`, 1), "must be a string"},
		{"short array", strings.Replace(base, `["#fcd76e", "#b4dcff", "#ffb48c"]`, `["#fcd76e", "#b4dcff"]`, 1), "has 2 colors, want 3"},
		{
			"long array", strings.Replace(base, `["#fcd76e", "#b4dcff", "#ffb48c"]`, `["#fcd76e", "#b4dcff", "#ffb48c", "#000000"]`, 1),
			"has 4 colors, want 3",
		},
		{"bad kind", strings.Replace(base, `kind = "light"`, `kind = "grey"`, 1), "kind must be"},
		{"no kind", strings.Replace(base, `kind = "light"`, ``, 1), "missing kind"},
		{"syntax", "display_name = \n", "normal.toml:1"},
	}
	for _, c := range cases {
		_, err := Parse("normal", []byte(c.src))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
			continue
		}
		if !strings.HasPrefix(err.Error(), "normal.toml:") {
			t.Errorf("%s: err %q does not name file and line", c.name, err)
		}
	}
}

func TestParseErrorNamesTheLineOfTheKey(t *testing.T) {
	base := variantSource(t, "normal")
	_, err := Parse("normal", []byte(strings.Replace(base, `"#383846"`, `"#38384"`, 1)))
	want := "normal.toml:6:"
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Fatalf("err = %v, want prefix %q", err, want)
	}
}

// A variant's name is shown to a person: 1 to 64 printable characters, as
// every string a theme writes.
func TestADisplayNameIsAShortPrintableString(t *testing.T) {
	base := variantSource(t, "normal")
	before, _, _ := strings.Cut(base, "display_name")
	line := strings.Count(before, "\n") + 1
	for name, value := range map[string]string{
		"too long": strings.Repeat("a", 65), "far too long": strings.Repeat("é", 5000),
		"an escape": "Co\x1b[31mworking", "a line end": "Co\nworking", "empty": "",
	} {
		src := strings.Replace(base, `display_name = "Coworking"`, fmt.Sprintf("display_name = %q", value), 1)
		_, err := Parse("normal", []byte(src))
		if want := fmt.Sprintf("normal.toml:%d: ", line); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to start %q", name, err, want)
		}
	}
	src := strings.Replace(base, `display_name = "Coworking"`, fmt.Sprintf("display_name = %q", strings.Repeat("é", 64)), 1)
	if _, err := Parse("normal", []byte(src)); err != nil {
		t.Errorf("a name of 64 characters: %v", err)
	}
}

// A group written as an array of tables is refused at its own line.
func TestAGroupThatIsNoTableNamesItsLine(t *testing.T) {
	base := variantSource(t, "normal")
	before, _, _ := strings.Cut(base, "[surface]")
	line := strings.Count(before, "\n") + 1
	for _, header := range []string{"[[surface]]", "[[ surface ]]  # a list"} {
		_, err := Parse("normal", []byte(strings.Replace(base, "[surface]", header, 1)))
		if want := fmt.Sprintf("normal.toml:%d: ", line); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to start %q", header, err, want)
		}
	}
}

func TestParseNeverPanics(t *testing.T) {
	hostile := []string{
		"", "\x00", "[", "]]", "a = ", "[surface]\nwall = [[[", "kind = 1\ndisplay_name = 2",
		"[surface]\n[surface]", "surface = 1", "[surface.wall]\nx = 1", "[[surface]]",
		"display_name = \"x\"\nkind = \"dark\"\nsurface = {}", strings.Repeat("[a]\n", 100),
		"[office]\ncity_lit_windows = 5", "[office]\ncity_lit_windows = [1, 2, 3]",
		"[office]\ncity_lit_windows = [[], [], []]", "\xff\xfe", "# only a comment",
	}
	for _, src := range hostile {
		if th, err := Parse("x", []byte(src)); err == nil || th != nil {
			t.Errorf("hostile %q parsed: %v", src, err)
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for _, th := range office() {
		src := variantSource(t, th.Name)
		for range 500 {
			b := []byte(src)
			for range 1 + rng.IntN(4) {
				i := rng.IntN(len(b))
				switch rng.IntN(3) {
				case 0:
					b[i] = byte(rng.IntN(256))
				case 1:
					b = append(b[:i], b[i+1:]...)
				default:
					b = append(b[:i], append([]byte{"#[]=\",\n."[rng.IntN(8)]}, b[i:]...)...)
				}
			}
			_, _ = Parse(th.Name, b)
		}
	}
}
