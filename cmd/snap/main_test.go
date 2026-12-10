package main

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// written is the scene pixels of the image snap writes for args.
func written(t *testing.T, args ...string) *pix.Buffer {
	t.Helper()
	out := filepath.Join(t.TempDir(), "out.png")
	if err := run(append(args, out)); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	buf := pix.NewBuffer(b.Dx()/block, b.Dy()/block, pix.RGB{})
	for y := range buf.H() {
		for x := range buf.W() {
			r, g, bl, _ := img.At(x*block+block/2, y*block+block/2).RGBA()
			buf.Put(x, y, pix.RGB{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8)})
		}
	}
	return buf
}

// expected is the office the engine draws at 168x59 cells at 22:00 under a clear sky, in
// the dracula theme, with agents.
func expected(t *testing.T, agents int) *pix.Buffer {
	t.Helper()
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 22, 0, 0, 0, time.UTC)
	dracula, ok := w.Variant("dracula")
	if !ok {
		t.Fatal("the office has no dracula")
	}
	in := &scene.Input{
		Viewport: layout.Full(168, 116), World: w, Theme: dracula, Timing: clock.Full.Timing(now),
		Settled: true, Scale: 1,
	}
	if agents > 0 {
		in.Agents = refimg.SampleScene(now, 12, agents)
	}
	f, ok := scene.NewEngine(w.Pack).Render(in)
	if !ok {
		t.Fatal("too small")
	}
	return f.Pixels
}

func equal(a, b *pix.Buffer) bool {
	if a.W() != b.W() || a.H() != b.H() {
		return false
	}
	for i, c := range a.Pix() {
		if c != b.Pix()[i] {
			return false
		}
	}
	return true
}

// --agents N draws the snapshot tool's first N sample agents, as the reference
// images have them; none, the empty office.
func TestSnapDrawsTheSampleCast(t *testing.T) {
	common := []string{"--cols", "168", "--rows", "59", "--theme", "dracula", "--at", "2026-01-02T22:00:00Z"}
	// past the tool's twelve desks a floor, the cast goes upstairs
	for _, n := range []int{0, 6, 13} {
		args := common
		if n > 0 {
			args = append([]string{"--agents", strconv.Itoa(n)}, common...)
		}
		if !equal(written(t, args...), expected(t, n)) {
			t.Errorf("--agents %d: not the engine's office", n)
		}
	}
	if equal(expected(t, 0), expected(t, 6)) {
		t.Error("the agents draw nothing")
	}
}

func TestSnapRefusesANegativeCast(t *testing.T) {
	if err := run([]string{"--agents", "-1", filepath.Join(t.TempDir(), "out.png")}); err == nil {
		t.Error("--agents -1 was taken")
	}
}

// A pane with no office is said to be too small or too large, as it is: a
// layout lays out no floor past blueprint.MaxSide pixels a side.
func TestSnapSaysWhyAPaneHasNoOffice(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.png")
	if err := run([]string{"--cols", "20", "--rows", "8", out}); !errors.Is(err, errTooSmall) {
		t.Errorf("20x8: %v, want %v", err, errTooSmall)
	}
	wide := strconv.Itoa(blueprint.MaxSide + 1)
	if err := run([]string{"--cols", wide, "--rows", "59", out}); !errors.Is(err, errTooLarge) {
		t.Errorf("%sx59: %v, want %v", wide, err, errTooLarge)
	}
	if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an image was written for a pane with no office: %v", err)
	}
}

// There is no weather to ask for: the office is always under a clear sky.
func TestSnapHasNoWeather(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.png")
	if err := run([]string{"--weather", "rain", out}); err == nil {
		t.Error("--weather rain was taken")
	}
}

// --busy F hands the frame forty closed slices at share F: the clouds, in the
// glass only.
func TestSnapDrawsTheCPUsClouds(t *testing.T) {
	common := []string{"--cols", "168", "--rows", "59", "--at", "2026-01-02T12:00:00Z"}
	plain := written(t, common...)
	busy := written(t, append([]string{"--busy", "1"}, common...)...)
	if equal(plain, busy) {
		t.Fatal("--busy 1 draws nothing")
	}
	s, ok := blueprint.Scene(worldtest.Office().Pack, "", layout.Full(168, 116), 0, nil)
	if !ok {
		t.Fatal("too small")
	}
	wall := outside.WallOf(s)
	for y := range plain.H() {
		for x := range plain.W() {
			if plain.At(x, y) == busy.At(x, y) {
				continue
			}
			in := false
			for _, b := range wall.Bays {
				g := b.GlassBox(wall.Rows())
				in = in || (x >= g.X && x < g.Right() && y >= g.Y && y < g.Bottom())
			}
			if !in {
				t.Fatalf("(%d,%d) outside the glass differs", x, y)
			}
		}
	}
	for _, f := range []string{"1.5", "-0.5", "NaN", "-Inf", "+Inf"} {
		if err := run([]string{"--busy", f, filepath.Join(t.TempDir(), "out.png")}); !errors.Is(err, errBusy) {
			t.Errorf("--busy %s: %v", f, err)
		}
	}
}

func TestSnapDrawsALayout(t *testing.T) {
	plain := written(t, "--cols", "168", "--rows", "59")
	chosen := written(t, "--cols", "168", "--rows", "59", "--layout", "open-floor")
	same := plain.W() == chosen.W() && plain.H() == chosen.H()
	for y := 0; same && y < plain.H(); y++ {
		for x := 0; same && x < plain.W(); x++ {
			same = plain.At(x, y) == chosen.At(x, y)
		}
	}
	if same {
		t.Error("--layout open-floor drew the office with no layout chosen")
	}
	if err := run([]string{"--layout", "nope", filepath.Join(t.TempDir(), "o.png")}); err == nil {
		t.Error("--layout nope accepted")
	}
	if err := run([]string{"--layout", "", filepath.Join(t.TempDir(), "o.png")}); err == nil {
		t.Error("--layout \"\" accepted")
	}
}

// With the office theme and no layout chosen snap draws the layout office,
// pixel for pixel. At 168x59 cells (the reference pane) that is today's office,
// as the scene package's TestTheReferenceImagesHoldOverTheOfficeFiles holds by
// drawing both.
func TestSnapDrawsTheOfficeLayoutWithNoLayoutChosen(t *testing.T) {
	plain := written(t, "--cols", "168", "--rows", "59", "--theme", "office")
	chosen := written(t, "--cols", "168", "--rows", "59", "--theme", "office", "--layout", "office")
	if plain.W() != chosen.W() || plain.H() != chosen.H() {
		t.Fatalf("--layout office drew %dx%d; with no layout chosen it is %dx%d", chosen.W(), chosen.H(), plain.W(), plain.H())
	}
	for y := range plain.H() {
		for x := range plain.W() {
			if plain.At(x, y) != chosen.At(x, y) {
				t.Fatalf("--layout office differs from the office with no layout chosen at (%d,%d)", x, y)
			}
		}
	}
}

// --theme takes a theme and its variant, "office/dracula", a theme alone, in
// its first variant, and today's names, each the office's variant of that name.
// The default is hawkthorne, in its first variant. A theme or variant there is
// not is refused.
func TestSnapChoosesAThemeAndItsVariant(t *testing.T) {
	common := []string{"--cols", "168", "--rows", "59", "--at", "2026-01-02T22:00:00Z"}
	dracula := expected(t, 0)
	for _, name := range []string{"office/dracula", "dracula"} {
		if !equal(written(t, append([]string{"--theme", name}, common...)...), dracula) {
			t.Errorf("--theme %s: not the office in dracula", name)
		}
	}
	plain := written(t, common...)
	for _, name := range []string{"hawkthorne", "hawkthorne/day"} {
		if !equal(written(t, append([]string{"--theme", name}, common...)...), plain) {
			t.Errorf("--theme %s: not hawkthorne in its first variant, as with no theme chosen", name)
		}
	}
	office := written(t, append([]string{"--theme", "office"}, common...)...)
	for _, name := range []string{"office/normal", "normal"} {
		if !equal(written(t, append([]string{"--theme", name}, common...)...), office) {
			t.Errorf("--theme %s: not the office in its first variant", name)
		}
	}
	if equal(plain, office) || equal(plain, dracula) {
		t.Error("the themes draw alike")
	}
	for _, name := range []string{"office/nope", "nope", "office/", ""} {
		if err := run([]string{"--theme", name, filepath.Join(t.TempDir(), "o.png")}); !errors.Is(err, errTheme) {
			t.Errorf("--theme %q: %v, want %v", name, err, errTheme)
		}
	}
}
