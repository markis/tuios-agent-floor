package world_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's files, and the study room's, which builds on it: what
// these tests copy and edit.
const (
	officeDir    = "themes/office"
	themeFile    = officeDir + "/theme.toml"
	packFile     = officeDir + "/pack.toml"
	variantFile  = officeDir + "/variants/normal.toml"
	studyDir     = "themes/study-room"
	studyTheme   = studyDir + "/theme.toml"
	studyPack    = studyDir + "/pack.toml"
	studyVariant = studyDir + "/variants/day.toml"
)

// officeCopy is a copy of the embedded office theme.
func officeCopy(tb testing.TB) fstest.MapFS {
	tb.Helper()
	return themesCopy(tb, officeDir)
}

// themesCopy is a copy of the embedded themes in dirs.
func themesCopy(tb testing.TB, dirs ...string) fstest.MapFS {
	tb.Helper()
	fsys := fstest.MapFS{}
	for _, dir := range dirs {
		err := fs.WalkDir(assets.FS, dir, func(p string, d fs.DirEntry, err error) error {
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
	}
	return fsys
}

// The office's own pack and the study room's over it, each loaded once, and
// their manifests.
var (
	officePack     = sync.OnceValues(func() (*art.Pack, error) { return art.LoadPack(assets.FS, officeDir) })
	officeManifest = sync.OnceValues(func() ([]byte, error) { return fs.ReadFile(assets.FS, packFile) })
	studyRoomPack  = sync.OnceValues(func() (*art.Pack, error) {
		office, err := officePack()
		if err != nil {
			return nil, err
		}
		return art.LoadPackOver(office, assets.FS, studyDir)
	})
	studyManifest = sync.OnceValues(func() ([]byte, error) { return fs.ReadFile(assets.FS, studyPack) })
)

// packOf is the pack in dir of fsys over base: the office's own, or the study
// room's over it, each loaded once, where its manifest (and its base) is the
// embedded one's, else loaded afresh. Each pack an office checks and draws
// stays in the layouts' caches, so hundreds of loads of the same manifest
// would keep hundreds of copies.
func packOf(base *art.Pack, fsys fs.FS, dir string) (*art.Pack, error) {
	mine, err := fs.ReadFile(fsys, dir+"/pack.toml")
	if err != nil {
		return nil, err
	}
	office, oerr := officePack()
	switch {
	case oerr != nil:
		return nil, oerr
	case dir == officeDir && base == nil && same(mine, officeManifest):
		return office, nil
	case dir == studyDir && base == office && same(mine, studyManifest):
		return studyRoomPack()
	}
	return art.LoadPackOver(base, fsys, dir)
}

// same reports whether src is the embedded manifest that embedded reads.
func same(src []byte, embedded func() ([]byte, error)) bool {
	b, err := embedded()
	return err == nil && bytes.Equal(src, b)
}

// smallPane is the pane every theme here is drawn at: 100 by 40 cells, the
// picture two pixels to a row, less the footer's row.
var smallPane = layout.Full(100, 2*(40-1))

// drawOnce draws one frame of w in its variant th at hour, live or still,
// with the sample cast of twelve, as the office would: after blueprint.Check,
// which refuses as the office starts a layout the theme's pack cannot lay
// out. It returns what the drawing panicked with, "" for nothing, and
// whether a frame was drawn: none where the check refuses or the pane is too
// small.
func drawOnce(w *world.World, th *theme.Theme, hour int, live bool) (string, bool) {
	said, drawn := "", false
	func() {
		defer func() {
			if r := recover(); r != nil {
				said = fmt.Sprint(r)
			}
		}()
		if blueprint.Check(w.Pack, w.Layout) != nil {
			return
		}
		now := time.Date(2026, 1, 2, hour, 7, 0, 0, time.UTC)
		_, drawn = scene.NewEngine(w.Pack).Render(&scene.Input{
			Viewport: smallPane,
			World:    w,
			Theme:    th,
			Timing:   clock.Full.Timing(now),
			Agents:   refimg.SampleScene(now, 12, 12),
			Settled:  !live,
			Scale:    1,
		})
	}()
	return said, drawn
}

// rangeTag is the most the range tag of the field name of v's type allows.
func rangeTag(t *testing.T, v any, name string) string {
	t.Helper()
	f, ok := reflect.TypeOf(v).FieldByName(name)
	if !ok {
		t.Fatalf("%T has no field %s", v, name)
	}
	_, most, ok := strings.Cut(f.Tag.Get("range"), ",")
	if !ok {
		t.Fatalf("%T.%s has no range", v, name)
	}
	return most
}

// The most sky bands, the most falloff tones and the widest seam a theme may
// set all draw: the sky's dither never steps one band past the last, which
// the sky holds no tone for.
func TestTheWidestSkyAThemeMaySetDraws(t *testing.T) {
	fsys := officeCopy(t)
	src := string(fsys[themeFile].Data)
	for _, edit := range [][2]string{
		{"sky_bands = 4", "sky_bands = " + rangeTag(t, world.CitySky{}, "SkyBands")},
		{"falloff_tones = 3", "falloff_tones = " + rangeTag(t, world.Falloff{}, "FalloffTones")},
		{"seam = 0.3", "seam = " + rangeTag(t, world.Falloff{}, "Seam")},
	} {
		if !strings.Contains(src, edit[0]) {
			t.Fatalf("the office's theme.toml holds no %q", edit[0])
		}
		src = strings.Replace(src, edit[0], edit[1], 1)
	}
	fsys[themeFile] = &fstest.MapFile{Data: []byte(src)}
	w, err := world.LoadFrom(fsys, "office", packOf)
	if err != nil {
		t.Fatal(err)
	}
	for _, hour := range []int{0, 7, 12, 17, 21} {
		for _, live := range []bool{false, true} {
			said, drawn := drawOnce(w, w.Variants[0], hour, live)
			switch {
			case said != "":
				t.Errorf("%02d:07 (live %t) panics: %s", hour, live, said)
			case !drawn:
				t.Errorf("%02d:07 (live %t) draws nothing", hour, live)
			}
		}
	}
}

// A sign that never stutters draws as its room empties, dims and starves it:
// twenty seconds of live frames of a vacant office, a frame each 125 ms.
func TestASignThatNeverStuttersDraws(t *testing.T) {
	const office = "stutter_flashes_ms = [[1875, 2000], [2125, 2250], [2375, 2500], [4125, 4250]]"
	fsys := officeCopy(t)
	src := string(fsys[themeFile].Data)
	if !strings.Contains(src, office) {
		t.Fatalf("the office's theme.toml holds no %q", office)
	}
	fsys[themeFile] = &fstest.MapFile{Data: []byte(strings.Replace(src, office, "stutter_flashes_ms = []", 1))}
	w, err := world.LoadFrom(fsys, "office", packOf)
	if err != nil {
		t.Fatal(err)
	}
	e := scene.NewEngine(w.Pack)
	start := time.Date(2026, 1, 2, 21, 0, 0, 0, time.UTC)
	for step := range 160 {
		now := start.Add(time.Duration(step) * 125 * time.Millisecond)
		in := &scene.Input{Viewport: smallPane, World: w, Theme: w.Variants[2], Timing: clock.Full.Timing(now), Scale: 1}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("frame %d panics: %v", step, r)
				}
			}()
			if _, ok := e.Render(in); !ok {
				t.Fatalf("frame %d is too small", step)
			}
		}()
	}
}

// What a mutation may write in place of a number: the ends of the ranges the
// theme files use, and either side of them.
var (
	wholes = []string{
		"0", "1", "2", "3", "4", "7", "15", "16", "17", "63", "64", "65", "100", "255", "256",
		"1023", "1024", "1025", "600000", "-1", "-16", "4294967295", "99999999",
	}
	fractions = []string{
		"0.0", "0.001", "0.01", "0.1", "0.3", "0.5", "0.51", "0.99", "1.0", "1.5", "16.0", "64.0",
		"1024.0", "600000.0", "-0.5",
	}
	hexColor = regexp.MustCompile(`#[0-9a-fA-F]{6}`)
)

// number is a number not part of a word: a key's digits are none.
var number = regexp.MustCompile(`(?:^|[^\w.])(-?\d[\d._]*)`)

// numbers is where each number of src[from:to] is, outside its strings and
// comments, and not part of a key.
func numbers(src string, from, to int) [][2]int {
	b := []byte(src[from:to])
	blank(b)
	matches := number.FindAllSubmatchIndex(b, -1)
	out := make([][2]int, 0, len(matches))
	for _, m := range matches {
		out = append(out, [2]int{from + m[2], from + m[3]})
	}
	return out
}

// blank overwrites each string and comment of the TOML text b with spaces,
// its line ends kept.
func blank(b []byte) {
	open := byte(0) // the '"' or '#' that opened what is being blanked; 0 for none
	for i, c := range b {
		switch {
		case open == 0 && (c == '"' || c == '#'):
			open = c
		case open == '"' && c == '"', open == '#' && c == '\n':
			open = 0
			continue
		case open == 0:
			continue
		}
		b[i] = ' '
	}
}

// edited is a file's text, edited, and what was changed in it.
type edited struct{ src, note string }

// renumber is src with up to n of its numbers between from and to each
// replaced by one of wholes, or of fractions for a number with a point.
func renumber(rng *rand.Rand, src string, from, to, n int) edited {
	spans := numbers(src, from, to)
	rng.Shuffle(len(spans), func(i, j int) { spans[i], spans[j] = spans[j], spans[i] })
	spans = spans[:min(n, len(spans))]
	slices.SortFunc(spans, func(a, b [2]int) int { return b[0] - a[0] })
	notes := make([]string, 0, len(spans))
	for _, s := range spans {
		was, pool := src[s[0]:s[1]], wholes
		if strings.Contains(was, ".") {
			pool = fractions
		}
		now := pool[rng.IntN(len(pool))]
		notes = append(notes, fmt.Sprintf("line %d: %s -> %s", strings.Count(src[:s[0]], "\n")+1, was, now))
		src = src[:s[0]] + now + src[s[1]:]
	}
	return edited{src, strings.Join(notes, "; ")}
}

// recolor is the variant src with n edits: a color replaced by another, its
// kind turned, or a byte inserted or dropped.
func recolor(rng *rand.Rand, src string, n int) edited {
	notes := make([]string, 0, n)
	for range n {
		switch k := rng.IntN(10); {
		case k < 7:
			spans := hexColor.FindAllStringIndex(src, -1)
			s := spans[rng.IntN(len(spans))]
			c := []string{"#000000", "#ffffff", fmt.Sprintf("#%06x", rng.IntN(1<<24))}[rng.IntN(3)]
			notes = append(notes, fmt.Sprintf("line %d: %s -> %s", strings.Count(src[:s[0]], "\n")+1, src[s[0]:s[1]], c))
			src = src[:s[0]] + c + src[s[1]:]
		case k < 8:
			from, to := `kind = "light"`, `kind = "dark"`
			if !strings.Contains(src, from) {
				from, to = to, from
			}
			notes = append(notes, from+" -> "+to)
			src = strings.Replace(src, from, to, 1)
		default:
			i := rng.IntN(len(src))
			if rng.IntN(2) == 0 {
				notes = append(notes, fmt.Sprintf("byte %d dropped", i))
				src = src[:i] + src[i+1:]
			} else {
				b := "#[]=\".-\n0123456789"[rng.IntN(18)]
				notes = append(notes, fmt.Sprintf("%q inserted at byte %d", b, i))
				src = src[:i] + string(b) + src[i:]
			}
		}
	}
	return edited{src, strings.Join(notes, "; ")}
}

// roomSpan is where [room]'s keys are in the pack's manifest src, from its
// first byte to past its last.
func roomSpan(t *testing.T, src string) [2]int {
	t.Helper()
	at := strings.Index(src, "\n[room]\n")
	if at < 0 {
		t.Fatal("the office's pack.toml holds no [room]")
	}
	from := at + len("\n[room]\n")
	to := strings.Index(src[from:], "\n[")
	if to < 0 {
		return [2]int{from, len(src)}
	}
	return [2]int{from, from + to}
}

// No theme that loads panics as it is drawn. Seeded edits of the office's
// theme.toml, of its pack's [room] and of its default variant, and of the
// study room's theme.toml, pack.toml and default variant, each of one to
// three numbers or colors, numbers at and past the ends of the ranges the
// files use; each edit that loads, and that blueprint.Check lets the office
// start with, is drawn: one frame at the small pane, still or live, at an
// hour of the day, in one of its variants. Each file's edits run beside the
// others', each from its own seed.
func TestNoThemeThatLoadsPanicsAsItIsDrawn(t *testing.T) {
	// Edits of a pack load a pack each, which blueprint.Check reads every
	// layout against: those cost the most.
	t.Parallel()
	edits := map[string]int{
		themeFile: 3000, packFile: 1000, variantFile: 2000,
		studyTheme: 1000, studyPack: 300, studyVariant: 1000,
	}
	if testing.Short() {
		edits = map[string]int{
			themeFile: 200, packFile: 50, variantFile: 100,
			studyTheme: 60, studyPack: 15, studyVariant: 40,
		}
	}
	base := themesCopy(t, officeDir, studyDir)
	packSrc := string(base[packFile].Data)
	room := roomSpan(t, packSrc)
	for seed, file := range []string{themeFile, packFile, variantFile, studyTheme, studyPack, studyVariant} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			src := string(base[file].Data)
			edit := func(rng *rand.Rand, n int) edited {
				switch file {
				case themeFile, studyTheme, studyPack:
					return renumber(rng, src, 0, len(src), n)
				case packFile:
					return renumber(rng, src, room[0], room[1], n)
				}
				return recolor(rng, src, n)
			}
			n := edits[file]
			got := drawEdits(t, base, file, n, rand.New(rand.NewPCG(11, uint64(seed))), edit)
			t.Logf("%d edits: %d load, %d of them drawn", n, got.loaded, got.drawn)
			if got.drawn < n/5 {
				t.Errorf("only %d of %d edits are drawn: the test would test only the load", got.drawn, n)
			}
		})
	}
}

// themeOf is the theme.toml of the theme that holds file.
func themeOf(file string) string {
	if strings.HasPrefix(file, studyDir+"/") {
		return studyTheme
	}
	return themeFile
}

// tally is how many edits loaded, and how many of those were drawn.
type tally struct{ loaded, drawn int }

// drawEdits loads n edits of file in base, each made by edit, and draws each
// that loads as TestNoThemeThatLoadsPanicsAsItIsDrawn says, failing t for
// each that panics.
func drawEdits(t *testing.T, base fstest.MapFS, file string, n int, rng *rand.Rand, edit func(*rand.Rand, int) edited) tally {
	t.Helper()
	hours := []int{0, 6, 12, 17, 21}
	var got tally
	for i := range n {
		e := edit(rng, 1+rng.IntN(3))
		hour, live, pick := hours[rng.IntN(len(hours))], rng.IntN(2) == 0, rng.IntN(64)
		fsys := maps.Clone(base)
		fsys[file] = &fstest.MapFile{Data: []byte(e.src)}
		w, err := world.LoadFrom(fsys, path.Base(path.Dir(themeOf(file))), packOf)
		if err != nil {
			continue
		}
		got.loaded++
		th := w.Variants[pick%len(w.Variants)]
		if file == variantFile || file == studyVariant {
			th = w.Variants[0]
		}
		said, ok := drawOnce(w, th, hour, live)
		if said != "" {
			t.Errorf("edit %d (%s), %s at %02d:07, live %t: panics: %s", i, e.note, th.Name, hour, live, said)
		}
		if ok {
			got.drawn++
		}
	}
	return got
}

// The edits find the numbers a file sets, not one in a key, a string or a
// comment, and write numbers of the same kind in their place.
func TestTheEditsTouchOnlyNumbers(t *testing.T) {
	src := "key2 = 1 # 3\nname = \"4\"\nx = [-5, 6.5]\n"
	spans := numbers(src, 0, len(src))
	got := make([]string, 0, len(spans))
	for _, s := range spans {
		got = append(got, src[s[0]:s[1]])
	}
	if want := []string{"1", "-5", "6.5"}; !slices.Equal(got, want) {
		t.Errorf("numbers are %v, want %v", got, want)
	}
	for _, v := range wholes {
		if _, err := strconv.ParseInt(v, 10, 64); err != nil {
			t.Errorf("%s is no whole number", v)
		}
	}
	for _, v := range fractions {
		if _, err := strconv.ParseFloat(v, 64); err != nil || !strings.Contains(v, ".") {
			t.Errorf("%s is no number with a point", v)
		}
	}
}
