package art

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"tuios-agent-floor/assets"
)

// officePackFS is a copy of the office theme's pack, its manifest and its
// frame files, which a test edits.
func officePackFS(t *testing.T) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	err := fs.WalkDir(assets.FS, officeDir, func(p string, d fs.DirEntry, err error) error {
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
		t.Fatal(err)
	}
	return fsys
}

// fileLine is the file and line a pack's error starts with.
var fileLine = regexp.MustCompile(`^[^:]+:\d+: `)

// said is what err says past the file and line it starts with; "" for no
// error, and err whole for one that starts with neither.
func said(err error) string {
	if err == nil {
		return ""
	}
	return fileLine.ReplaceAllString(err.Error(), "")
}

// lineStarting is the 1-based line of src that starts with prefix, its
// indent aside; 0 where none does.
func lineStarting(src, prefix string) int {
	for i, l := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), prefix) {
			return i + 1
		}
	}
	return 0
}

// Every mistake in a pack is an error that starts with the file it is in and
// the line it is on: the manifest's, its [room] as much as its palette, its
// art and its catalog, or a frame file's own.
func TestEveryMistakeInAPackNamesItsFileAndLine(t *testing.T) {
	const (
		manifest = officeDir + "/" + manifestName
		ramp     = `"h" = { of = "H", level = -2 }`
		desk     = `frames   = ["desk.sprite"]`
		curtain  = "[buildings.curtain]\nsprite = \"building_curtain.sprite\"\nplanes = "
		chest    = "[sprites.study_chest]\nframes   = [\"study_chest.sprite\"]\n"
		bin      = `painter = "trash_bin"`
	)
	var crowded strings.Builder
	crowded.WriteString("[palette]\n")
	for i := range PaletteCapacity {
		fmt.Fprintf(&crowded, "\"%c\" = \"#010203\"\n", crowdedKey(i))
	}
	for _, c := range []struct {
		name string
		// file is the file edited, in the pack's directory; "" is its
		// manifest. old is replaced by new in it, or the whole file where
		// old is "".
		file, old, new string
		// named is the file the error names, "" for the one edited; at
		// starts the first line of it the error names.
		named, at string
	}{
		{name: "not TOML", old: "window_w = 22", new: "window_w = 2 2", at: "window_w = 2 2"},
		{name: "a table header that is not TOML", old: "[room]", new: "[room]]", at: "[room]]"},
		{name: "a room value of the wrong type", old: "window_w = 22", new: `window_w = "wide"`, at: `window_w = "wide"`},
		{name: "a frame time of the wrong type", old: "frame_ms = 600", new: `frame_ms = "slow"`, at: `frame_ms = "slow"`},
		{name: "a room value out of range", old: "window_w = 22", new: "window_w = 0", at: "window_w = 0"},

		{name: "a palette key of two characters", old: `"e" = "#1a1a1a"`, new: `"ee" = "#1a1a1a"`, at: `"ee" =`},
		{name: "a malformed color", old: `"e" = "#1a1a1a"`, new: `"e" = "#1a1a1"`, at: `"e" = "#1a1a1"`},
		{name: "a color with no hash", old: `"e" = "#1a1a1a"`, new: `"e" = "1a1a1a"`, at: `"e" = "1a1a1a"`},
		{name: "a palette too full", old: "[palette]\n", new: crowded.String(), at: "[palette]"},

		{name: "a ramp of level 0", old: ramp, new: `"h" = { of = "H", level = 0 }`, at: `"h" = { of = "H", level = 0 }`},
		{name: "a ramp from no color", old: ramp, new: `"h" = { of = "€", level = -2 }`, at: `"h" = { of = "€"`},
		{name: "a ramp key of two characters", old: ramp, new: `"hh" = { of = "H", level = -2 }`, at: `"hh" =`},
		{name: "a ramp of a color's key", old: ramp, new: `"H" = { of = "S", level = -2 }`, at: `"H" = { of = "S"`},

		{name: "an animation of no piece", old: "[animations.seated]", new: "[animations.seatedx]", at: "[animations.seatedx]"},
		{name: "a piece with no animation", old: "[animations.seated]", new: `[animations."seated@2x"]`, at: "[animations"},
		{
			name: "a negative frame time", old: "[animations.seated]\nframes   = [\"seated.sprite\"]\nframe_ms = 600",
			new: "[animations.seated]\nframes   = [\"seated.sprite\"]\nframe_ms = -1", at: "frame_ms = -1",
		},
		{
			name: "too few frames", old: `frames   = ["typing_0.sprite", "typing_1.sprite"]`, new: `frames   = ["typing_0.sprite"]`,
			at: `frames   = ["typing_0.sprite"]`,
		},
		{name: "a stride of 0", old: "stride   = 24", new: "stride   = 0", at: "stride   = 0"},
		{name: "a walk with no stride", old: "frame_ms = 250\nstride   = 2\n", new: "frame_ms = 250\n", at: "[animations.cat_walk]"},
		{name: "a missing frame file", old: desk, new: `frames   = ["gone.sprite"]`, at: `frames   = ["gone.sprite"]`},
		{name: "a frame named by a path", old: desk, new: `frames   = ["../pack.toml"]`, at: `frames   = ["../pack.toml"]`},

		{name: "a bad pixel in a frame file", file: "sprites/desk.sprite", old: "@mark tower 11 4\n", new: "@mark tower 11 4\nQQ\n", at: "QQ"},
		{name: "a frame file with no frame", file: "sprites/desk.sprite", old: "", new: "# nothing\n", at: "# nothing"},
		{name: "a desk with no cup", file: "sprites/desk.sprite", old: "@mark cup 2 2\n", new: "", named: manifestName, at: desk},
		{
			name: "a clock with no face", file: "sprites/wall_clock.sprite", old: "", new: "@frame 0\n. .\n",
			named: manifestName, at: `frames   = ["wall_clock.sprite"]`,
		},

		{name: "an unknown material", old: "[city]\n", new: "[city]\nglow = \"+\"\n", at: `glow = "+"`},
		{name: "a missing material", old: "sign = \"=\"\n", new: "", at: "[city]"},
		{name: "a clear material", old: `facade = "+"`, new: `facade = "."`, at: `facade = "."`},
		{name: "a key two materials share", old: `shade = "-"`, new: `shade = "+"`, at: `shade = "+"`},
		{name: "a building in no plane", old: curtain + `["mid", "near"]`, new: curtain + "[]", at: "planes = []"},
		{name: "a building in an unknown plane", old: curtain + `["mid", "near"]`, new: curtain + `["far"]`, at: `planes = ["far"]`},
		{name: "a density that is none", old: `[buildings."curtain@4x"]`, new: `[buildings."curtain@4y"]`, at: `[buildings."curtain@4y"]`},
		{
			name: "a building drawn off its materials", file: "sprites/building_curtain.sprite", old: "", new: "@frame 0\nH\n",
			named: manifestName, at: `sprite = "building_curtain.sprite"`,
		},

		{name: "a sprite named for a piece", old: "[sprites.study_chest]", new: "[sprites.desk]", at: "[sprites.desk]"},
		{name: "a sprite with no frame time", old: chest + "frame_ms = 600\n", new: chest, at: "[sprites.study_chest]"},

		{name: "an unknown furniture key", old: "[furniture.trash_bin]\n", new: "[furniture.trash_bin]\nroom = 1\n", at: "room = 1"},
		{name: "an unknown trait", old: `traits = ["loop"]`, new: `traits = ["lop"]`, at: `traits = ["lop"]`},
		{name: "a visual of one value", old: bin + "\nvisual = [4, 5]", new: bin + "\nvisual = [4]", at: "visual = [4]"},
		{name: "a seat that names no entry", old: `seat = "couch_seat"`, new: `seat = "nowhere"`, at: `seat = "nowhere"`},
		{name: "a piece with sprite and painter", old: bin + "\n", new: bin + "\nsprite = \"desk\"\n", at: bin},
		{name: "an unknown painter", old: bin, new: `painter = "trash_can"`, at: `painter = "trash_can"`},
	} {
		fsys := officePackFS(t)
		edited := manifest
		if c.file != "" {
			edited = officeDir + "/" + c.file
		}
		src := string(fsys[edited].Data)
		switch {
		case c.old == "":
			src = c.new
		case strings.Contains(src, c.old):
			src = strings.Replace(src, c.old, c.new, 1)
		default:
			t.Errorf("%s: %s holds no %q", c.name, edited, c.old)
			continue
		}
		fsys[edited] = &fstest.MapFile{Data: []byte(src)}
		named, namedSrc := edited, src
		if c.named != "" {
			named = path.Join(officeDir, c.named)
			namedSrc = string(fsys[named].Data)
		}
		line := lineStarting(namedSrc, c.at)
		if line == 0 {
			t.Errorf("%s: %s holds no line starting %q", c.name, named, c.at)
			continue
		}
		want := fmt.Sprintf("%s:%d: ", named, line)
		pack, err := LoadPack(fsys, officeDir)
		switch {
		case err == nil || pack != nil:
			t.Errorf("%s: loaded", c.name)
		case !strings.HasPrefix(err.Error(), want):
			t.Errorf("%s: got %q, want it to start %q", c.name, err, want)
		}
	}
}
