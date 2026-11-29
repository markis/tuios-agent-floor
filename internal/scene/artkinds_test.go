package scene

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/world"
)

// artWorld is the office theme drawing every part an art kind can from art of
// its own pack, built on the office's, and looking out on a sky with no city.
func artWorld(tb testing.TB) *world.World {
	tb.Helper()
	panel := func(w, h int, edge, fill string) []string {
		rows := make([]string, h)
		for y := range rows {
			rows[y] = edge + strings.Repeat(fill, w-2) + edge
			if y == 0 || y == h-1 {
				rows[y] = strings.Repeat(edge, w)
			}
		}
		return rows
	}
	sprites := map[string][]string{
		"planks":  {"Dd", "dD"},
		"plaster": {"wV", "Vw", "DD"},
		"arch":    {".DDD.", "D...D", "D...D", "ddddd"},
		"board":   panel(30, 8, "D", "d"),
		"brass":   panel(7, 7, "y", "w"),
	}
	fsys := fstest.MapFS{}
	var manifest strings.Builder
	for name, rows := range sprites {
		fmt.Fprintf(&manifest, "[sprites.%s]\nframes = [\"%s.sprite\"]\nframe_ms = 600\n\n", name, name)
		var b strings.Builder
		b.WriteString("@frame 0\n")
		for _, r := range rows {
			b.WriteString(strings.Join(strings.Split(r, ""), " ") + "\n")
		}
		fsys["t/sprites/"+name+".sprite"] = &fstest.MapFile{Data: []byte(b.String())}
	}
	fsys["t/pack.toml"] = &fstest.MapFile{Data: []byte(manifest.String())}
	office := officeWorld()
	pack, err := art.LoadPackOver(office.Pack, fsys, "t")
	if err != nil {
		tb.Fatal(err)
	}
	if err := blueprint.Load(pack); err != nil {
		tb.Fatal(err)
	}
	w := *office
	w.Pack = pack
	p := &w.Parts
	p.Floor = world.Floor{Kind: "tiles", Tiles: &world.Tiles{Sprite: "planks"}}
	p.Wall = world.Wall{Kind: "tiles", Tiles: &world.Tiles{Sprite: "plaster"}}
	p.Window = world.Window{Kind: "sprite", Sprite: &world.SpriteWindow{Sprite: "arch"}}
	s := office.Parts.View.CitySky.Sky
	p.View = world.View{Kind: "sky", Sky: &s}
	p.Sign = world.Sign{Kind: "sprite", Sprite: &world.SpriteSign{Sprite: "board", Ink: "ui.label_idle", AlertInk: "ui.label_requires_action"}}
	p.Clock = world.Clock{Kind: "sprite-hands", SpriteHands: &world.SpriteHands{
		Sprite: "brass", Hand: "office.clock_hand", Hands: office.Parts.Clock.Dial.Hands,
	}}
	return &w
}

// An office drawn from art kinds draws, by day and by night, with agents and a
// busy CPU: through its windows a sky with no city and the CPU's clouds, and
// on its sign the board's brand in the sign's ink, its alert ink while someone
// waits.
func TestAnOfficeOfArtKindsDraws(t *testing.T) {
	w := artWorld(t)
	e := NewEngine(w.Pack)
	waited := false
	for _, h := range []int{0, 12, 19} {
		now := time.Date(2026, 11, 27, h, 0, 0, 0, time.UTC)
		for _, agents := range []int{0, 6} {
			in := atmosphereInput(140, 84, now, cpuAt(now, 0.9))
			in.World = w
			if agents > 0 {
				in.Agents = refimg.SampleScene(now, 12, agents)
			}
			if said := mistake(t, e, in); said != "" {
				t.Fatalf("at %d:00 with %d agents the office of art panics: %s", h, agents, said)
			}
			ctx, _, ok := e.contextOf(in)
			if !ok {
				t.Fatal("too small")
			}
			if o := e.outsideOf(in, ctx.Scene, &ctx.Moment); o.City != nil || o.Clouds == nil {
				t.Errorf("at %d:00 a sky with no city shows a city (%v) or no clouds (%v)", h, o.City != nil, o.Clouds == nil)
			}
			f, ok := e.Render(in)
			if !ok {
				t.Fatal("too small")
			}
			want := in.Theme.UI.LabelIdle
			if ctx.Agents != nil && tally.Of(ctx.Agents).RequiresAction > 0 {
				want, waited = in.Theme.UI.LabelRequiresAction, true
			}
			if got := f.Text.Signs[0].Spans[0].Ink; got != want {
				t.Errorf("at %d:00 with %d agents the brand is in %v, want %v", h, agents, got, want)
			}
		}
	}
	if !waited {
		t.Error("nobody waited in any frame")
	}
}

// A sky with no city shows the CPU's clouds too: a busy machine draws them
// over the whole glass, and an idle one leaves the sky clear.
func TestASkyShowsTheCPUsClouds(t *testing.T) {
	w := artWorld(t)
	e := NewEngine(w.Pack)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	busy := atmosphereInput(140, 84, now, cpuAt(now, 1))
	busy.World = w
	full := pixelsOf(t, e, busy)
	idle := atmosphereInput(140, 84, now, nil)
	idle.World = w
	if none := pixelsOf(t, e, idle); slices.Equal(full.Pix(), none.Pix()) {
		t.Fatal("a sky with no city draws no cloud for a busy CPU")
	}
	ctx, _, ok := e.contextOf(busy)
	if !ok {
		t.Fatal("too small")
	}
	if o := e.outsideOf(busy, ctx.Scene, &ctx.Moment); o.City != nil {
		t.Errorf("a sky with no city shows a city")
	}
}
