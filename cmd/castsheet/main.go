// Command castsheet draws every character of a theme's cast in every pose, to
// look at by eye: a developer tool like snap, which never runs with the office.
//
//	castsheet --theme NAME[/VARIANT] [--scale 4] out.png
//
// Each character is a row, its name written down its left; each pose a
// column, in world.PoseNames' order (seated, typing, standing, walking,
// walking_back, seated_sleeping, seated_sleeping_alt, holding_coffee,
// back_couch, walking_coffee, side_seated, seated_back, typing_back). A cell is
// the room's figure box, character_sprite_w by character_sprite_h, in the
// variant's floor color, with frame 0 of the pose drawn from its top-left, as
// the office places every frame by its top. Each scene pixel is a scale by
// scale block.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"

	"tuios-agent-floor/internal/config"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

var (
	errUsage = errors.New("usage: castsheet --theme NAME[/VARIANT] [--scale 4] <out.png>")
	errTheme = errors.New("unknown theme")
	errScale = errors.New("--scale is below 1")
	errCast  = errors.New("has no cast: its figures are not of kind characters")
)

// The sheet's spacing, in scene pixels.
const (
	gap    = 2 // between cells, and round the sheet
	glyphW = 3 // a letter of the labels, and the column after it
	glyphH = 5
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "castsheet:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("castsheet", flag.ContinueOnError)
	themeName := fs.String("theme", "", "theme and variant: "+strings.Join(config.ThemeNames(), ", ")+
		"; a theme alone is its first variant")
	scale := fs.Int("scale", 4, "the side of the square block each scene pixel is drawn as")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() != 1 || *themeName == "" {
		return errUsage
	}
	if *scale < 1 {
		return errScale
	}
	chosen, ok := config.ParseTheme(*themeName)
	if !ok {
		return fmt.Errorf("%w %q, choose one of: %s", errTheme, *themeName, strings.Join(config.ThemeNames(), ", "))
	}
	w, err := world.Load(chosen.Name)
	if err != nil {
		return err
	}
	colors, ok := chosen.Of(w)
	if !ok {
		return fmt.Errorf("%w %q: theme %s has no such variant", errTheme, chosen.String(), w.Name)
	}
	if w.Figures.Characters == nil {
		return fmt.Errorf("theme %s %w", w.Name, errCast)
	}
	return writePNG(sheet(w, colors), *scale, fs.Arg(0))
}

// sheet is the cast of w drawn in the variant colors: a row a character, a
// column a pose.
func sheet(w *world.World, colors *theme.Theme) *pix.Buffer {
	cast := w.Figures.Characters
	room := w.Pack.Room()
	labelW := 0
	for _, ch := range cast.Characters {
		labelW = max(labelW, len(ch.Name)*(glyphW+1))
	}
	cellW, cellH := room.CharacterSpriteW, room.CharacterSpriteH
	sheetW := gap + labelW + gap + len(world.PoseNames)*(cellW+gap)
	sheetH := gap + len(cast.Characters)*(cellH+gap)
	bg := colors.Surface.CarpetDark
	buf := pix.NewBuffer(sheetW, sheetH, bg)
	ink := inkOn(bg)
	for row, ch := range cast.Characters {
		top := gap + row*(cellH+gap)
		write(buf, ch.Name, gap, top+(cellH-glyphH)/2, ink)
		for col, pose := range world.PoseNames {
			left := gap + labelW + gap + col*(cellW+gap)
			fill(buf, image.Rect(left, top, left+cellW, top+cellH), colors.Surface.CarpetBase)
			name, _ := cast.Draws(row, pose)
			art.Blit(w.Pack.Named(name).FrameAt(0), left, top, buf)
		}
	}
	return buf
}

// inkOn is black or white, whichever stands off bg the more.
func inkOn(bg pix.RGB) pix.RGB {
	if bg.Lightness() > 0.6 {
		return pix.RGB{}
	}
	return pix.RGB{R: 255, G: 255, B: 255}
}

func fill(buf *pix.Buffer, r image.Rectangle, c pix.RGB) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			buf.Put(x, y, c)
		}
	}
}

// write draws s from x, y in the labels' letters, lower case, a column
// between letters; a character they lack is a filled box.
func write(buf *pix.Buffer, s string, x, y int, c pix.RGB) {
	for i, r := range []rune(strings.ToLower(s)) {
		g, ok := glyphs[r]
		if !ok {
			g = box
		}
		for gy, line := range strings.Split(g, "/") {
			for gx, on := range line {
				if on == '#' {
					buf.Put(x+i*(glyphW+1)+gx, y+gy, c)
				}
			}
		}
	}
}

// writePNG draws buf a scale-sided block to a pixel and writes it to path.
func writePNG(buf *pix.Buffer, scale int, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, buf.W()*scale, buf.H()*scale))
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			c := buf.At(x/scale, y/scale)
			img.SetRGBA(x, y, color.RGBA{c.R, c.G, c.B, 255})
		}
	}
	out, err := os.Create(path) //nolint:gosec // the path is the one the caller asked for
	if err != nil {
		return fmt.Errorf("writing the image: %w", err)
	}
	if err := png.Encode(out, img); err != nil {
		out.Close()
		return fmt.Errorf("writing the image: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("writing the image: %w", err)
	}
	return nil
}

const box = "###/###/###/###/###"

// glyphs are the letters a plain name is written in, glyphW by glyphH, their
// rows parted by '/': '#' is ink.
var glyphs = map[rune]string{
	'a': ".#./#.#/###/#.#/#.#",
	'b': "##./#.#/##./#.#/##.",
	'c': ".##/#../#../#../.##",
	'd': "##./#.#/#.#/#.#/##.",
	'e': "###/#../##./#../###",
	'f': "###/#../##./#../#..",
	'g': ".##/#../#.#/#.#/.##",
	'h': "#.#/#.#/###/#.#/#.#",
	'i': "###/.#./.#./.#./###",
	'j': "..#/..#/..#/#.#/.#.",
	'k': "#.#/#.#/##./#.#/#.#",
	'l': "#../#../#../#../###",
	'm': "#.#/###/###/#.#/#.#",
	'n': "##./#.#/#.#/#.#/#.#",
	'o': ".#./#.#/#.#/#.#/.#.",
	'p': "##./#.#/##./#../#..",
	'q': ".#./#.#/#.#/##./.##",
	'r': "##./#.#/##./#.#/#.#",
	's': ".##/#../.#./..#/##.",
	't': "###/.#./.#./.#./.#.",
	'u': "#.#/#.#/#.#/#.#/###",
	'v': "#.#/#.#/#.#/#.#/.#.",
	'w': "#.#/#.#/###/###/#.#",
	'x': "#.#/#.#/.#./#.#/#.#",
	'y': "#.#/#.#/.#./.#./.#.",
	'z': "###/..#/.#./#../###",
	'0': "###/#.#/#.#/#.#/###",
	'1': ".#./##./.#./.#./###",
	'2': "##./..#/.#./#../###",
	'3': "##./..#/.#./..#/##.",
	'4': "#.#/#.#/###/..#/..#",
	'5': "###/#../##./..#/##.",
	'6': ".##/#../###/#.#/###",
	'7': "###/..#/.#./.#./.#.",
	'8': "###/#.#/###/#.#/###",
	'9': "###/#.#/###/..#/##.",
	'_': ".../.../.../.../###",
	'-': ".../.../###/.../...",
	'.': ".../.../.../.../.#.",
}
