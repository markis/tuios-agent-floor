package scene

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The frame net: every color theme, drawn whole at the three reference panes
// at five moments, one SHA-256 of the pixel buffer a frame, recorded in
// testdata/theme-frames.golden. Only normal, dracula and cyberpunk have
// reference images, and those mask the sky; this net holds all six themes and
// every painter. Record it only on purpose:
//
//	go test ./internal/scene -run TestEveryVariantDrawsTodaysFrames -update-theme-frames
//
// Set THEME_FRAMES_DIR to a folder to have each frame that differs written
// there as a PNG.
var updateThemeFrames = flag.Bool("update-theme-frames", false, "record testdata/theme-frames.golden")

const themeFramesGolden = "testdata/theme-frames.golden"

// themeMoment is one instant of the net: when, under which weather, and whom
// the room holds.
type themeMoment struct {
	name    string
	hour    int
	minute  int
	weather sky.Weather
	// who is the room's cast: calm has nobody waiting on the user, waiting has
	// the sample cast's askers, vacant has no one.
	who string
}

// The instants are on 2026-01-02 UTC, as the reference images are: a moon a
// day short of full, up at midnight. Dusk is a quarter hour past sunset, with
// the city's windows lighting and the first stars out.
var themeMoments = []themeMoment{
	{"noon", 12, 0, sky.Clear, "calm"},
	{"dusk", 20, 15, sky.Clear, "calm"},
	{"midnight", 0, 0, sky.Clear, "calm"},
	{"midnight-alert", 0, 0, sky.Rain, "waiting"},
	{"noon-vacant", 12, 0, sky.Overcast, "vacant"},
}

// themePanes are the three reference panes in terminal cells: the picture is
// two pixels to a row, less the footer's row.
var themePanes = []struct{ cols, rows int }{{100, 40}, {168, 59}, {226, 75}}

// themeCast is the sample cast of twelve (every tool kind, the token tiers,
// the asking agents), plus a subagent and an agent whose directory is not
// known. With calm set, the agents waiting on the user run a turn instead.
func themeCast(now time.Time, calm bool) *agent.Scene {
	s := refimg.SampleScene(now, sampleDesks, 12)
	cast := s.Sorted()
	for _, sl := range cast {
		if calm && sl.State.Kind == agent.ActivityRequiresAction {
			sl.State = agent.RunningActivity(nil)
		}
	}
	// the subagent of the first agent, wearing its team's cap
	byRole := func(role string) *agent.Slot {
		return s.Agents[agent.FromParts(sampleSourceForTest, "/demo/"+role+".jsonl")]
	}
	byRole("floor-idle2").ParentID = new(byRole("running").ID)
	// an unknown working directory
	idle := byRole("idle-b")
	idle.Cwd = ""
	idle.Label = agent.DeriveLabel(sampleSourceForTest, "")
	return s
}

const sampleSourceForTest = "claude-code"

func themeFrameInput(th *theme.Theme, p struct{ cols, rows int }, m themeMoment) *Input {
	now := time.Date(2026, 1, 2, m.hour, m.minute, 0, 0, time.UTC)
	in := &Input{
		Viewport: layout.Full(p.cols, 2*(p.rows-1)),
		World:    officeWorld(),
		Theme:    th,
		Timing:   clock.Full.Timing(now),
		weather:  m.weather,
		Settled:  true,
		Scale:    1,
	}
	if m.who != "vacant" {
		in.Agents = themeCast(now, m.who == "calm")
	}
	return in
}

func hashOfPixels(b *pix.Buffer) string {
	h := sha256.New()
	buf := make([]byte, 0, 3*b.W())
	for y := range b.H() {
		buf = buf[:0]
		for x := range b.W() {
			c := b.At(x, y)
			buf = append(buf, c.R, c.G, c.B)
		}
		h.Write(buf)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func writeFramePNG(t *testing.T, dir, name string, b *pix.Buffer) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, b.W(), b.H()))
	for y := range b.H() {
		for x := range b.W() {
			c := b.At(x, y)
			img.SetRGBA(x, y, color.RGBA{c.R, c.G, c.B, 255})
		}
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Errorf("writing %s: %v", name, err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Errorf("writing %s: %v", name, err)
	}
}

func TestEveryVariantDrawsTodaysFrames(t *testing.T) {
	net := drawThemeFrames(t)
	got, frames := net.hashes, net.frames
	keys := make([]string, 0, len(got))
	for k := range got {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if *updateThemeFrames {
		recordFrames(t, themeFramesGolden, keys, got)
		return
	}
	want := readGolden(t, themeFramesGolden, "-update-theme-frames")
	dir := os.Getenv("THEME_FRAMES_DIR")
	for _, k := range keys {
		w, ok := want[k]
		switch {
		case !ok:
			t.Errorf("%s: no line in the golden", k)
		case w != got[k]:
			t.Errorf("%s: drew %s, the golden has %s", k, got[k], w)
			if dir != "" {
				writeFramePNG(t, dir, strings.ReplaceAll(k, " ", "_"), frames[k])
			}
		}
	}
	for k := range want {
		if _, ok := got[k]; !ok {
			t.Errorf("%s: in the golden, not drawn", k)
		}
	}
}

// drawThemeFrames draws every frame of the net: the hash of each and its pixels,
// by the golden's key.
func drawThemeFrames(t *testing.T) themeNet {
	t.Helper()
	got := map[string]string{}
	frames := map[string]*pix.Buffer{}
	for _, th := range worldtest.Variants() {
		e := testEngine(t)
		for _, p := range themePanes {
			for _, m := range themeMoments {
				f, ok := e.Render(themeFrameInput(th, p, m))
				if !ok {
					t.Fatalf("%s %dx%d %s: too small", th.Name, p.cols, p.rows, m.name)
				}
				key := fmt.Sprintf("%s %dx%d %s", th.Name, p.cols, p.rows, m.name)
				got[key] = hashOfPixels(f.Pixels)
				frames[key] = f.Pixels
			}
		}
	}
	if want := len(worldtest.Variants()) * len(themePanes) * len(themeMoments); len(got) != want {
		t.Fatalf("%d frames, want %d", len(got), want)
	}
	return themeNet{got, frames}
}

// themeNet is the frames drawn: hashes and pixels by key.
type themeNet struct {
	hashes map[string]string
	frames map[string]*pix.Buffer
}

// recordFrames writes the hash got has of each of keys to the golden file
// golden, a line each.
func recordFrames(t *testing.T, golden string, keys []string, got map[string]string) {
	t.Helper()
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k + " " + got[k] + "\n")
	}
	if err := os.MkdirAll(filepath.Dir(golden), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(golden, []byte(sb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("recorded %d frames in %s", len(keys), golden)
}

// readGolden is the hash of each frame the golden file golden records, by
// its key; record names the flag that records it.
func readGolden(t *testing.T, golden, record string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("the golden is missing (record it with %s): %v", record, err)
	}
	want := map[string]string{}
	for i, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		k, v, ok := strings.CutLast(line, " ")
		if !ok {
			t.Fatalf("%s:%d: not '<variant> <cols>x<rows> <moment> <hex>': %q", golden, i+1, line)
		}
		want[k] = v
	}
	return want
}
