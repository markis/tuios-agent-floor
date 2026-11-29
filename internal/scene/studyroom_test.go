package scene

import (
	"cmp"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/text"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// The study room's frame net: each of its variants drawn whole at the three
// reference panes at the office net's five moments (themeMoments), with ten
// agents and a subagent (studyRoomCast), one SHA-256 of the pixel buffer a
// frame, recorded in testdata/study-room-frames.golden. Record it only on
// purpose:
//
//	go test ./internal/scene -run TestTheStudyRoomDrawsItsFrames -update-study-room-frames
//
// Set STUDY_ROOM_FRAMES_DIR to a folder to have each frame that differs from
// the golden, or that it lacks, written there as a PNG, and every frame as it
// is recorded.
var updateStudyRoomFrames = flag.Bool("update-study-room-frames", false, "record testdata/study-room-frames.golden")

const studyRoomFramesGolden = "testdata/study-room-frames.golden"

// studyRoom is the study-room theme, loaded once for every test, as the
// program loads it once.
var studyRoom = sync.OnceValues(func() (*world.World, error) { return world.Load("study-room") })

func studyRoomWorld(tb testing.TB) *world.World {
	tb.Helper()
	w, err := studyRoom()
	if err != nil {
		tb.Fatalf("the study-room theme does not load: %v", err)
	}
	return w
}

// studyRoomEngine is an engine that draws with the study-room theme's pack,
// its layouts parsed against it.
func studyRoomEngine(tb testing.TB) *Engine {
	tb.Helper()
	p := studyRoomWorld(tb).Pack
	if err := blueprint.Load(p); err != nil {
		tb.Fatal(err)
	}
	return NewEngine(p)
}

// studyRoomCharacters are the theme's characters, in the order agents take
// them.
var studyRoomCharacters = []string{"wren", "bram", "ivy", "jun", "odo", "sable", "pip"}

// The study-room theme loads: built on the office, laid out by the study room,
// drawing its own floor, wall, windows, view, sign, door and clock from its
// pack's art, in its two variants, showing the signals ruled for a room with no
// screens; the rest is the office's.
func TestTheStudyRoomThemeLoads(t *testing.T) {
	w, office := studyRoomWorld(t), officeWorld()
	if w.Name != "study-room" || w.Base != "office" || w.Layout != "study-room" {
		t.Errorf("theme %q on %q laid out by %q; want study-room on office, laid out by study-room", w.Name, w.Base, w.Layout)
	}
	variants := make([]string, 0, len(w.Variants))
	for _, v := range w.Variants {
		variants = append(variants, fmt.Sprintf("%s %v", v.Name, v.Kind == theme.Dark))
	}
	if want := []string{"day false", "night true"}; !slices.Equal(variants, want) {
		t.Errorf("variants and whether each is dark %v; want %v", variants, want)
	}
	p := &w.Parts
	kinds := map[string]string{
		"floor": p.Floor.Kind, "wall": p.Wall.Kind, "window": p.Window.Kind, "view": p.View.Kind,
		"sign": p.Sign.Kind, "door": p.Door.Kind, "clock": p.Clock.Kind,
	}
	wantKinds := map[string]string{
		"floor": "tiles", "wall": "tiles", "window": "sprite", "view": "sky",
		"sign": "sprite", "door": "elevator", "clock": "sprite-hands",
	}
	if !reflect.DeepEqual(kinds, wantKinds) {
		t.Errorf("parts of kinds %v; want %v", kinds, wantKinds)
	}
	if p.Door.Elevator.Sprite == office.Parts.Door.Elevator.Sprite {
		t.Errorf("the door is drawn by %q, the office's", p.Door.Elevator.Sprite)
	}
	if p.Sign.Sprite.Ink != "ui.neon_brand" || p.Sign.Sprite.AlertInk != "ui.neon_alert" {
		t.Errorf("the sign writes in %q, and %q while someone waits", p.Sign.Sprite.Ink, p.Sign.Sprite.AlertInk)
	}
	if !reflect.DeepEqual(p.Glass, office.Parts.Glass) || !reflect.DeepEqual(p.Furniture, office.Parts.Furniture) {
		t.Error("the glass or the furniture's colors are not the office's")
	}
	// The light is the office's, but that no screen glows on standby: the cells
	// a standby screen tints are books on the study desk.
	light := *office.Parts.Light.Falloff
	light.ScreenIdleMax = 0
	if p.Light.Kind != office.Parts.Light.Kind || !reflect.DeepEqual(*p.Light.Falloff, light) {
		t.Errorf("the light %+v; want the office's with no standby screen, %+v", p.Light.Falloff, light)
	}
	wantSignals := world.Signals{IdleDim: true, NeonAlert: true}
	if w.Signals != wantSignals {
		t.Errorf("signals %+v; want %+v", w.Signals, wantSignals)
	}
}

// The study room's agents are seven characters, each drawing every pose in
// art of its own, with three recolour keys each, two recolour sets, and the
// inks of the team caps.
func TestTheStudyRoomsAgentsAreSevenCharacters(t *testing.T) {
	w := studyRoomWorld(t)
	c := w.Figures.Characters
	if w.Figures.Kind != "characters" || c == nil {
		t.Fatalf("figures of kind %q; want characters", w.Figures.Kind)
	}
	names := make([]string, 0, len(c.Characters))
	for _, ch := range c.Characters {
		names = append(names, ch.Name)
	}
	if !slices.Equal(names, studyRoomCharacters) {
		t.Errorf("characters %v; want %v", names, studyRoomCharacters)
	}
	if len(c.RecolourKeys) != 3*len(studyRoomCharacters) || len(c.RecolourSets) != 2 {
		t.Errorf("%d recolour keys and %d sets; want three keys a character and two sets", len(c.RecolourKeys), len(c.RecolourSets))
	}
	if len(c.CapInks) == 0 {
		t.Error("no cap inks")
	}
	for i, name := range studyRoomCharacters {
		for _, pose := range world.PoseNames {
			if drew, _ := c.Draws(i, pose); drew != name+"_"+pose {
				t.Errorf("%s draws %s with %q; want its own art, %s_%s", name, pose, drew, name, pose)
			}
		}
	}
}

// The study room's pack builds on the office's: it draws the desks and the
// desk chair anew, and every other piece, and the study room's own pieces, are
// the office's; the office still draws those, so the study-room layout lays out
// under the office theme too.
func TestTheStudyRoomsPackDrawsItsDesksAndChairsAnew(t *testing.T) {
	study, office := studyRoomWorld(t).Pack, officeWorld().Pack
	anew := []art.Piece{art.Desk, art.DeskNorth, art.DeskFront, art.DeskChair}
	for p := range art.PieceCount {
		if mine := !drawsAlike(study.Piece(p), office.Piece(p)); mine != slices.Contains(anew, p) {
			t.Errorf("%s is drawn anew: %v", p.Name(), mine)
		}
	}
	for _, name := range office.FurnitureNames() {
		if s := office.Sprite(name); s != nil && !drawsAlike(study.Sprite(name), s) {
			t.Errorf("the study room draws the office's %s anew", name)
		}
	}
	if err := blueprint.Check(office, "study-room"); err != nil {
		t.Errorf("the study-room layout under the office theme: %v", err)
	}
}

// drawsAlike reports whether a and b draw the same: the same frames, pixel for
// pixel, with the same marks, frame time and stride.
func drawsAlike(a, b *art.Sprite) bool {
	if a == nil || b == nil || len(a.Frames()) != len(b.Frames()) || a.FrameMS() != b.FrameMS() || a.Stride() != b.Stride() {
		return a == b
	}
	for i, f := range a.Frames() {
		g := b.FrameAt(i)
		if f.W() != g.W() || f.H() != g.H() || !slices.Equal(f.Cells(), g.Cells()) || !slices.Equal(a.Marks(i), b.Marks(i)) {
			return false
		}
	}
	return true
}

// The study room lays out under its own pack wherever it did under the
// office's, over the short sweep, as the same office: its pack draws the desks
// anew, and their catalog entries, the room and the study room's pieces are
// the office's.
func TestTheStudyRoomBuildsWhereverItsLayoutDid(t *testing.T) {
	study, office := studyRoomWorld(t).Pack, officeWorld().Pack
	if err := blueprint.Check(study, "study-room"); err != nil {
		t.Fatalf("the study-room layout under its own theme: %v", err)
	}
	laidOut := 0
	for _, v := range layouttest.ShortPanes() {
		theirs, ok := blueprint.Scene(office, "study-room", v, 0, nil)
		mine, mok := blueprint.Scene(study, "study-room", v, 0, nil)
		switch {
		case ok != mok:
			t.Errorf("at %v, insets %v: an office under the office's pack %v, under the study room's %v", v.Size, v.Insets, ok, mok)
		case ok && layouttest.Digest(mine) != layouttest.Digest(theirs):
			t.Errorf("at %v, insets %v: the study room's office is not the one the office's pack lays out", v.Size, v.Insets)
		case ok:
			laidOut++
		}
	}
	if laidOut == 0 {
		t.Fatal("the study room laid out on no pane of the short sweep")
	}
}

// studyRoomCopy is the embedded files, every one, with the study-room theme's
// file name (under themes/study-room) edited by edit.
func studyRoomCopy(t *testing.T, name string, edit func(string) string) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	err := fs.WalkDir(assets.FS, ".", func(p string, d fs.DirEntry, err error) error {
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
	file := "themes/study-room/" + name
	f, ok := fsys[file]
	if !ok {
		t.Fatalf("no %s", file)
	}
	edited := edit(string(f.Data))
	if edited == string(f.Data) {
		t.Fatalf("the edit changes nothing of %s", file)
	}
	fsys[file] = &fstest.MapFile{Data: []byte(edited)}
	return fsys
}

// A broken study-room theme is refused as the office starts, which loads the
// theme it is to draw (world.Load) before it opens: whichever of its files is
// wrong, the load names that file and the line, and no theme, the office or
// another, is drawn in its place. A frame file's fault is named by the file's
// own name and line, as the office's are.
func TestABrokenStudyRoomThemeIsAStartError(t *testing.T) {
	replace := func(old, with string) func(string) string {
		return func(s string) string { return strings.Replace(s, old, with, 1) }
	}
	const themeAt, packAt = `^themes/study-room/theme\.toml:\d+: `, `^themes/study-room/pack\.toml:\d+: `
	for _, c := range []struct {
		name, file string
		edit       func(string) string
		want       string // the error, as a regular expression that names the file and line
	}{
		{
			"a pose drawn by art the pack lacks", "theme.toml",
			replace(`seated = "wren_seated"`, `seated = "wren_sitting"`), themeAt + `.*"wren" draws seated with "wren_sitting"`,
		},
		{
			"a sign's ink that is no color", "theme.toml",
			replace(`ink = "ui.neon_brand"`, `ink = "ui.neon_brandy"`), themeAt + `.*ui\.neon_brandy`,
		},
		{"a part of no kind", "theme.toml", replace(`kind = "tiles"`, `kind = "carpet"`), themeAt + `.*carpet`},
		{"a palette key of the office's", "pack.toml", replace(`"Ƥ" = "#a68a62"`, `"B" = "#a68a62"`), packAt},
		{
			"a walk with no stride", "pack.toml", replace("frame_ms = 220\nstride   = 24", "frame_ms = 220"),
			themeAt + `.*"wren" walks \(walking\) in "wren_walking", which has no stride`,
		},
		{
			"a sprite in a key no palette has", "sprites/sign.sprite", replace("Ä Ȃ", "Ä ☃"),
			`^themes/study-room/sprites/sign\.sprite:9: unknown palette key '☃'$`,
		},
		{
			"a variant's key mistyped", "variants/night.toml", replace("wall_trim =", "wall_trimm ="),
			`^themes/study-room/variants/night\.toml:\d+: .*wall_trimm`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			fsys := studyRoomCopy(t, c.file, c.edit)
			embedded := assets.FS
			assets.FS = fsys
			defer func() { assets.FS = embedded }()
			w, err := world.Load("study-room")
			if err == nil || w != nil {
				t.Fatalf("it loads (%v, %v); want it refused", w != nil, err)
			}
			if !regexp.MustCompile(c.want).MatchString(err.Error()) {
				t.Errorf("refused with %q; want %s", err, c.want)
			}
		})
	}
}

// studyRoomCast is the study room's cast at now: ten of the sample cast at
// their desks from the first frame, numbered in the order they arrived, so the
// first seven wear the seven characters and the next three the first three in
// the first recolour set; and the subagent of the first, who wears its
// character with its team's cap. With calm set, nobody waits on the user.
func studyRoomCast(now time.Time, calm bool) *agent.Scene {
	s := refimg.SampleScene(now, sampleDesks, 11)
	slots := make([]*agent.Slot, 0, len(s.Agents))
	for _, sl := range s.Agents {
		slots = append(slots, sl)
	}
	slices.SortFunc(slots, func(a, b *agent.Slot) int { return cmp.Compare(a.Desk.Index, b.Desk.Index) })
	for i, sl := range slots {
		sl.Seq, sl.ArrivedAt = uint64(i), nil
		if calm && sl.State.Kind == agent.ActivityRequiresAction {
			sl.State = agent.RunningActivity(nil)
		}
	}
	s.Arrivals = uint64(len(slots))
	slots[len(slots)-1].ParentID = new(slots[0].ID)
	return s
}

func studyRoomFrameInput(w *world.World, th *theme.Theme, p struct{ cols, rows int }, m themeMoment) *Input {
	now := time.Date(2026, 1, 2, m.hour, m.minute, 0, 0, time.UTC)
	in := &Input{
		Viewport: layout.Full(p.cols, 2*(p.rows-1)),
		Layout:   w.Layout,
		World:    w,
		Theme:    th,
		Timing:   clock.Full.Timing(now),
		weather:  m.weather,
		Settled:  true,
		Scale:    1,
	}
	if m.who != "vacant" {
		in.Agents = studyRoomCast(now, m.who == "calm")
	}
	return in
}

func TestTheStudyRoomDrawsItsFrames(t *testing.T) {
	net := drawCastFrames(t, studyRoomWorld(t), studyRoomEngine)
	checkFrameNet(t, net, studyRoomFramesGolden, "-update-study-room-frames",
		*updateStudyRoomFrames, os.Getenv("STUDY_ROOM_FRAMES_DIR"))
}

// checkFrameNet holds the frames of net to the golden file golden, or with
// update set records them there; record names the flag that records it. With
// dir set, each frame that differs from the golden, or that it lacks, is
// written there as a PNG, and every frame as it is recorded.
func checkFrameNet(t *testing.T, net themeNet, golden, record string, update bool, dir string) {
	t.Helper()
	got, frames := net.hashes, net.frames
	keys := slices.Sorted(maps.Keys(got))
	write := func(k string) {
		if dir != "" {
			writeFramePNG(t, dir, strings.ReplaceAll(k, " ", "_"), frames[k])
		}
	}
	if update {
		recordFrames(t, golden, keys, got)
		for _, k := range keys {
			write(k)
		}
		return
	}
	want := readGolden(t, golden, record)
	for _, k := range keys {
		switch w, ok := want[k]; {
		case !ok:
			t.Errorf("%s: no line in the golden", k)
			write(k)
		case w != got[k]:
			t.Errorf("%s: drew %s, the golden has %s", k, got[k], w)
			write(k)
		}
	}
	for k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("%s: in the golden, not drawn", k)
		}
	}
}

// drawCastFrames draws every frame of the theme w's net: each of its variants,
// by a fresh engine from newEngine, at the three reference panes at the five
// moments, under the theme's layout, with the study room's net cast
// (studyRoomCast); the hash of each and its pixels, by the golden's key.
func drawCastFrames(t *testing.T, w *world.World, newEngine func(testing.TB) *Engine) themeNet {
	t.Helper()
	net := themeNet{hashes: map[string]string{}, frames: map[string]*pix.Buffer{}}
	for _, th := range w.Variants {
		e := newEngine(t)
		for _, p := range themePanes {
			for _, m := range themeMoments {
				f, ok := e.Render(studyRoomFrameInput(w, th, p, m))
				if !ok {
					t.Fatalf("%s %dx%d %s: too small", th.Name, p.cols, p.rows, m.name)
				}
				key := fmt.Sprintf("%s %dx%d %s", th.Name, p.cols, p.rows, m.name)
				net.hashes[key], net.frames[key] = hashOfPixels(f.Pixels), f.Pixels
			}
		}
	}
	if want := len(w.Variants) * len(themePanes) * len(themeMoments); len(net.hashes) != want {
		t.Fatalf("%d frames, want %d", len(net.hashes), want)
	}
	return net
}

// The study room's sign is legible in each variant at every moment of its
// net: each span of the board's three lines, the brand in the sign's ink or its
// alert ink and the tally and context in their labels' colors, stands off the
// board's field it is written over, the bottom pixel of its first cell, by a
// contrast of at least minSignContrast; and so does the floor indicator over
// the door on its plate.
func TestTheStudyRoomsSignIsLegible(t *testing.T) {
	const minSignContrast = 4.5
	w := studyRoomWorld(t)
	for _, th := range w.Variants {
		e := studyRoomEngine(t)
		for _, p := range themePanes {
			for _, m := range themeMoments {
				f, ok := e.Render(studyRoomFrameInput(w, th, p, m))
				if !ok {
					t.Fatalf("%s %dx%d %s: too small", th.Name, p.cols, p.rows, m.name)
				}
				if len(f.Text.Signs) < 4 {
					t.Fatalf("%s %dx%d %s: %d lines on the sign", th.Name, p.cols, p.rows, m.name, len(f.Text.Signs))
				}
				for i, run := range f.Text.Signs[:4] {
					col, row, _ := text.LineAt(run.At, run.Align, 1, f.Text.Within)
					field := f.Pixels.At(col, 2*row+1)
					if run.Plate != nil {
						field = *run.Plate
					}
					for _, span := range run.Spans {
						if strings.TrimSpace(span.Glyphs()) == "" {
							continue
						}
						if c := contrast(span.Ink, field); c < minSignContrast {
							t.Errorf("%s %dx%d %s: line %d's %q in %v on %v has a contrast of %.2f, below %.1f",
								th.Name, p.cols, p.rows, m.name, i, span.Glyphs(), span.Ink, field, c, minSignContrast)
						}
					}
				}
			}
		}
	}
}

// contrast is the WCAG contrast ratio of a and b, from 1 to 21.
func contrast(a, b pix.RGB) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func luminance(c pix.RGB) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}
