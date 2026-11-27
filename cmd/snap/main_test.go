package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"tuios-office/internal/refimg"
	"tuios-office/internal/scene"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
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
	pack, err := art.LoadBundled()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 22, 0, 0, 0, time.UTC)
	in := &scene.Input{
		Viewport: layout.Full(168, 116), Theme: theme.ByName("dracula"), Timing: clock.Full.Timing(now),
		Settled: true, Scale: 1,
	}
	if agents > 0 {
		in.Agents = refimg.SampleScene(now, 12, agents)
	}
	f, ok := scene.NewEngine(pack).Render(in)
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

// There is no weather to ask for: the office is always under a clear sky.
func TestSnapHasNoWeather(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out.png")
	if err := run([]string{"--weather", "rain", out}); err == nil {
		t.Error("--weather rain was taken")
	}
}
