package paint

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/room"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The tests' art, each a .sprite file's rows, a palette key a cell: a floor
// tile 3 by 2; two wall tiles 2 by 3, one repeating its first two rows above
// it; two window frames 7 by 5, one marking the column and the row it
// stretches by; a sign the room's panel's size; and a clock face the room's
// clock's size.
var testArt = map[string][]string{
	"planks":  {"HKS", "KSH"},
	"plaster": {"HK", "SH", "KS"},
	"stucco":  {"@mark repeat_y 0 1", "HK", "SH", "KS"},
	"arch":    {"@mark stretch_x 1 0", "@mark stretch_y 0 3", ".HHHHH.", "H..K..H", "H..K..H", "H.....H", "SSSSSSS"},
	"pane":    {".HHHHH.", "H..K..H", "H..K..H", "H.....H", "SSSSSSS"},
	"board": {
		strings.Repeat("H", 30), "H" + strings.Repeat("K", 28) + "H", "H" + strings.Repeat("K", 28) + "H",
		"H" + strings.Repeat("K", 28) + "H", "H" + strings.Repeat("K", 28) + "H", "H" + strings.Repeat("K", 28) + "H",
		"H" + strings.Repeat("K", 28) + "H", strings.Repeat("H", 30),
	},
	"brass": {"SSSSSSS", "SSSSSSS", "SSSSSSS", "SSSSSSS", "SSSSSSS", "SSSSSSS", "SSSSSSS"},
}

// spriteFile is a .sprite file of one frame of rows: a mark as it is, each
// other row's keys apart.
func spriteFile(rows []string) []byte {
	var b strings.Builder
	b.WriteString("@frame 0\n")
	for _, r := range rows {
		if !strings.HasPrefix(r, "@") {
			r = strings.Join(strings.Split(r, ""), " ")
		}
		b.WriteString(r + "\n")
	}
	return []byte(b.String())
}

// artPack is the office's pack with the tests' art beside it.
func artPack(tb testing.TB) *art.Pack {
	tb.Helper()
	p, err := artPackOnce()
	if err != nil {
		tb.Fatal(err)
	}
	return p
}

// artPackOnce loads artPack's pack once for every test.
var artPackOnce = sync.OnceValues(func() (*art.Pack, error) {
	base := worldtest.Office().Pack
	fsys := fstest.MapFS{}
	var manifest strings.Builder
	for name, rows := range testArt {
		fmt.Fprintf(&manifest, "[sprites.%s]\nframes = [\"%s.sprite\"]\nframe_ms = 600\n\n", name, name)
		fsys["t/sprites/"+name+".sprite"] = &fstest.MapFile{Data: spriteFile(rows)}
	}
	fsys["t/pack.toml"] = &fstest.MapFile{Data: []byte(manifest.String())}
	return art.LoadPackOver(base, fsys, "t")
})

// artAt is the color of the tests' art name at (x, y), and whether it is
// opaque there.
func artAt(tb testing.TB, name string, x, y int) (pix.RGB, bool) {
	tb.Helper()
	p, _ := artPack(tb).Named(name).FrameAt(0).Get(x, y)
	return p.C, p.Opaque
}

// partsWith is a copy of the office's parts with edit made to it.
func partsWith(edit func(p *world.Parts)) *world.Parts {
	parts := *officeParts()
	edit(&parts)
	return &parts
}

// artOffice is ctx's office drawn from parts, with the tests' art, its lights
// those of parts' sign.
func artOffice(ctx *Context, parts *world.Parts, pack *art.Pack) *Context {
	out := *ctx
	out.Parts, out.Pack = parts, pack
	indoor, neon := room.Settled(&parts.Sign, &parts.Light, out.Signals, tally.Counts{}, false, out.Timing)
	out.Lights = light.Of(out.Scene, &out.Moment, pack, &light.Inputs{
		IndoorScale: indoor, Neon: neon, Beat: out.Timing.Beat, Light: &parts.Light, Sign: &parts.Sign, Signals: out.Signals,
	})
	return &out
}

func TestATiledFloorRepeatsItsSprite(t *testing.T) {
	s, th := office(t, 168, 116), normal()
	m := momentAt(th, atHour(12), sky.Rain)
	parts := partsWith(func(p *world.Parts) { p.Floor = world.Floor{Kind: "tiles", Tiles: &world.Tiles{Sprite: "planks"}} })
	buf := pix.NewBuffer(s.BufW, s.BufH, blank)
	w := wallOf(s, &parts.Window, artPack(t))
	paintGroundAndWalls(buf, w, &m.Tones, th, parts, artPack(t))
	share := parts.View.TheSky().GroundTintShare
	for _, c := range []struct{ x, y, tx, ty int }{
		{0, 0, 0, 0}, {1, 0, 1, 0}, {2, 1, 2, 1}, {3, 0, 0, 0}, {4, 1, 1, 1}, {0, 2, 0, 0}, {7, 5, 1, 1}, {30, 21, 0, 1},
	} {
		tile, _ := artAt(t, "planks", c.tx, c.ty)
		if got, want := buf.At(c.x, w.bandH+c.y), tile.Mix(m.Tones.GroundTint, share); got != want {
			t.Errorf("the floor's (%d, %d): %v, want its tile's (%d, %d) cast by the rain, %v", c.x, c.y, got, c.tx, c.ty, want)
		}
	}
}

func TestATiledWallRepeatsAlongItsBandFromItsFoot(t *testing.T) {
	s, th := office(t, 168, 116), normal()
	m := momentAt(th, atHour(22), sky.Clear)
	for _, c := range []struct {
		sprite string
		above  [4]int // the tile's rows the four rows above it show, nearest first
	}{
		{"plaster", [4]int{2, 1, 0, 2}},
		{"stucco", [4]int{1, 0, 1, 0}},
	} {
		parts := partsWith(func(p *world.Parts) { p.Wall = world.Wall{Kind: "tiles", Tiles: &world.Tiles{Sprite: c.sprite}} })
		buf := pix.NewBuffer(s.BufW, s.BufH, blank)
		w := wallOf(s, &parts.Window, artPack(t))
		paintGroundAndWalls(buf, w, &m.Tones, th, parts, artPack(t))
		rows := append([]int{2, 1, 0}, c.above[:]...)
		posts := layout.WindowPosts(officeRoom(), w.span)
		if len(posts) == 0 {
			t.Fatal("the office has no post")
		}
		for up, ty := range rows {
			y := w.bandH - 1 - up
			for _, x := range []int{0, 1, 2, 5, posts[0].Start, posts[0].Start + 1} {
				tile, _ := artAt(t, c.sprite, x%2, ty)
				if got, want := buf.At(x, y), washObject(tile, m.Tones.GroundWash); got != want {
					t.Errorf("%s: the wall's (%d, %d), %d up from its foot: %v, want its tile's (%d, %d) under the night's wash, %v",
						c.sprite, x, y, up, got, x%2, ty, want)
				}
			}
		}
	}
}

// A tiled wall dims with the hour as the floor does: at midnight it is darker
// than at noon.
func TestATiledWallIsDarkerAtMidnightThanAtNoon(t *testing.T) {
	s, th := office(t, 168, 116), normal()
	parts := partsWith(func(p *world.Parts) { p.Wall = world.Wall{Kind: "tiles", Tiles: &world.Tiles{Sprite: "plaster"}} })
	lum := func(c pix.RGB) int { return int(c.R) + int(c.G) + int(c.B) }
	noon := painted(artOffice(emptyOffice(t, s, th, atHour(12), sky.Clear), parts, artPack(t)))
	midnight := painted(artOffice(emptyOffice(t, s, th, atHour(0), sky.Clear), parts, artPack(t)))
	for x := range 3 {
		if lum(midnight.At(x, 0)) >= lum(noon.At(x, 0)) {
			t.Errorf("the wall's (%d, 0) is %v at midnight, %v at noon", x, midnight.At(x, 0), noon.At(x, 0))
		}
	}
	// The office's own band is the variant's, whatever the hour.
	office := painted(emptyOffice(t, s, th, atHour(0), sky.Clear))
	if office.At(0, 0) != th.Surface.Wall {
		t.Errorf("the office's band at midnight: %v, want the variant's %v", office.At(0, 0), th.Surface.Wall)
	}
}

func TestAStretchFitsArtToASpan(t *testing.T) {
	for _, c := range []struct {
		length, n, at int
		want          []int
	}{
		{7, 7, 3, []int{0, 1, 2, 3, 4, 5, 6}},
		{9, 7, 3, []int{0, 1, 2, 3, 3, 3, 4, 5, 6}},
		{9, 7, 0, []int{0, 0, 0, 1, 2, 3, 4, 5, 6}},
		{9, 7, 6, []int{0, 1, 2, 3, 4, 5, 6, 6, 6}},
		{5, 7, 3, []int{0, 1, 2, 5, 6}},
		{4, 7, 3, []int{0, 1, 2, 6}},
		{3, 7, 3, []int{0, 1, 2}},
		{2, 7, 3, []int{0, 1}},
		{5, 7, 0, []int{2, 3, 4, 5, 6}},
		// The study room's arched window, 17 rows stretching at row 8, in the
		// office's shortest window: its run of panes and the came under them go.
		{12, 17, 8, []int{0, 1, 2, 3, 4, 5, 6, 7, 13, 14, 15, 16}},
	} {
		got := make([]int, c.length)
		for i := range got {
			got[i] = fit(i, c.length, c.n, c.at)
		}
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("%d cells of %d stretching at %d: %v, want %v", c.length, c.n, c.at, got, c.want)
		}
	}
}

// A window framed by art lays it over each window whole, the one the sign
// hangs before included as the office's frame is: stretched by the column and
// the row it marks, else its middle ones; the view through the glass between
// each row's opaque ends, the wall outside them.
func TestAWindowFramedByArtStretchesOverEachWindow(t *testing.T) {
	s, th := office(t, 168, 116), normal()
	m := momentAt(th, atHour(22), sky.Clear)
	red := pix.RGB{R: 255}
	for _, c := range []struct {
		sprite string
		sx, sy int // the art's column and row a wider and taller window repeats
	}{{"arch", 1, 3}, {"pane", 3, 2}} {
		parts := partsWith(func(p *world.Parts) {
			p.Window = world.Window{Kind: "sprite", Sprite: &world.SpriteWindow{Sprite: c.sprite}}
		})
		buf := pix.NewBuffer(s.BufW, s.BufH, blank)
		w := wallOf(s, &parts.Window, artPack(t))
		views := outside.Plain(outside.WallOf(s), &parts.Window, red)
		paintGroundAndWalls(buf, w, &m.Tones, th, parts, artPack(t))
		paintWindows(buf, w, views, &m.Tones, th)
		rows := layout.WindowRows(officeRoom(), w.bandH)
		if len(w.bays) < 2 || s.BoardPanel().Right() <= w.bays[0].X {
			t.Fatal("the office's sign hangs before no window")
		}
		for _, bay := range w.bays {
			wide, tall := bay.W-7, rows.Len()-5
			for dy := range rows.Len() {
				ty := dy
				switch {
				case dy > c.sy+tall:
					ty = dy - tall
				case dy > c.sy:
					ty = c.sy
				}
				for dx := range bay.W {
					tx := dx
					switch {
					case dx > c.sx+wide:
						tx = dx - wide
					case dx > c.sx:
						tx = c.sx
					}
					px, opaque := artAt(t, c.sprite, tx, ty)
					want := th.Surface.Wall
					switch {
					case opaque:
						want = washObject(px, m.Tones.GroundWash)
					case ty >= 1 && ty <= 3:
						want = red
					}
					if got := buf.At(bay.X+dx, rows.Start+dy); got != want {
						t.Fatalf("%s: window %d's (%d, %d), the art's (%d, %d): %v, want %v", c.sprite, bay.Idx, dx, dy, tx, ty, got, want)
					}
				}
			}
		}
	}
}

func TestASignOfArtIsItsArtWithNoTubeOrHalo(t *testing.T) {
	s, th := office(t, 168, 116), normal()
	parts := partsWith(func(p *world.Parts) {
		p.Sign = world.Sign{Kind: "sprite", Sprite: &world.SpriteSign{Sprite: "board", Ink: "ui.neon_brand", AlertInk: "ui.neon_alert"}}
	})
	ctx := artOffice(emptyOffice(t, s, th, atHour(0), sky.Clear), parts, artPack(t))
	if ctx.Lights.Neon.Strength != 0 {
		t.Errorf("a sign of art throws a halo of %v", ctx.Lights.Neon.Strength)
	}
	sign := fixtureOf(t, s, layout.FixtureNeonSign)
	buf := pix.NewBuffer(s.BufW, s.BufH, blank)
	paintFixture(ctx, buf, sign)
	box := sign.Visual
	for y := box.Y; y < box.Bottom(); y++ {
		for x := box.X; x < box.Right(); x++ {
			if want, _ := artAt(t, "board", x-box.X, y-box.Y); buf.At(x, y) != want {
				t.Fatalf("the sign's (%d, %d): %v, want its art's %v", x, y, buf.At(x, y), want)
			}
		}
	}
	if b, ok := paintedBox(buf, blank); !ok || b != box {
		t.Errorf("the sign painted %v, want its box %v", b, box)
	}
}

func TestAClockOfArtTellsTheTimeWithTodaysHandsInItsInk(t *testing.T) {
	s, th := office(t, 168, 116), normal()
	parts := partsWith(func(p *world.Parts) {
		p.Clock = world.Clock{Kind: "sprite-hands", SpriteHands: &world.SpriteHands{
			Sprite: "brass", Hand: "ui.neon_alert", Hands: officeParts().Clock.Dial.Hands,
		}}
	})
	ctx := artOffice(emptyOffice(t, s, th, time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC), sky.Clear), parts, artPack(t))
	f := fixtureOf(t, s, layout.FixtureClock)
	buf := pix.NewBuffer(s.BufW, s.BufH, blank)
	paintFixture(ctx, buf, f)
	// At three, the hour hand points east one past the middle, and the minute
	// hand north two past it.
	hands := map[layout.Point]bool{{X: 3, Y: 3}: true, {X: 4, Y: 3}: true, {X: 3, Y: 2}: true, {X: 3, Y: 1}: true}
	at := f.TopLeft()
	for y := range 7 {
		for x := range 7 {
			want, _ := artAt(t, "brass", x, y)
			if hands[layout.Point{X: x, Y: y}] {
				want = th.UI.NeonAlert
			}
			if got := buf.At(at.X+x, at.Y+y); got != want {
				t.Errorf("the clock's (%d, %d): %v, want %v", x, y, got, want)
			}
		}
	}
	// The dial draws the same hands.
	dial := pix.NewBuffer(7, 7, blank)
	paintClock(dial, layout.Point{}, ctx.Timing.Now, th, officeParts().Clock.Dial)
	for y := range 7 {
		for x := range 7 {
			if (dial.At(x, y) == th.Office.ClockHand) != hands[layout.Point{X: x, Y: y}] {
				t.Errorf("the dial's hands and the art clock's differ at (%d, %d)", x, y)
			}
		}
	}
}

// A sign and a clock of art light nothing of their own, so the hour's wash
// falls on them as on the furniture; the neon and the dial are spared it.
func TestASignAndAClockOfArtTakeTheHoursWash(t *testing.T) {
	drawn := partsWith(func(p *world.Parts) {
		p.Sign = world.Sign{Kind: "sprite", Sprite: &world.SpriteSign{Sprite: "board", Ink: "ui.neon_brand", AlertInk: "ui.neon_alert"}}
		p.Clock = world.Clock{Kind: "sprite-hands", SpriteHands: &world.SpriteHands{Sprite: "brass", Hand: "office.clock_hand"}}
	})
	for k := layout.FixtureDesk; k <= layout.FixtureClock; k++ {
		if sparedTheWash(k, drawn) {
			t.Errorf("kind %d is spared the wash under a sign and a clock of art", k)
		}
	}
	s, th := office(t, 168, 116), normal()
	ctx := artOffice(emptyOffice(t, s, th, atHour(0), sky.Clear), drawn, artPack(t))
	buf := painted(ctx)
	sign, clk := fixtureOf(t, s, layout.FixtureNeonSign), fixtureOf(t, s, layout.FixtureClock)
	for _, c := range []struct {
		name   string
		at     layout.Point
		art    string
		tx, ty int
	}{
		{"the sign", layout.Point{X: sign.Visual.X + 5, Y: sign.Visual.Y + 1}, "board", 5, 1},
		{"the clock", clk.TopLeft(), "brass", 0, 0},
	} {
		raw, _ := artAt(t, c.art, c.tx, c.ty)
		if got, want := buf.At(c.at.X, c.at.Y), washObject(raw, ctx.Moment.Tones.ObjectWash); got != want {
			t.Errorf("%s at midnight: %v, want its art under the hour's wash, %v", c.name, got, want)
		}
	}
}

// fixtureOf is s's fixture of kind k.
func fixtureOf(tb testing.TB, s *layout.Scene, k layout.FixtureKind) *layout.Fixture {
	tb.Helper()
	fixtures := s.Fixtures()
	for i := range fixtures {
		if fixtures[i].Kind == k {
			return &fixtures[i]
		}
	}
	tb.Fatalf("the office has no fixture of kind %d", k)
	return nil
}
