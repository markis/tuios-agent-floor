// Command snap writes one frame of the office as a PNG, one 8x8 block per scene
// pixel with no footer, to set beside the reference images by eye: empty, or with
// the first agents of the cast the reference snapshot tool draws.
//
//	snap --cols 168 --rows 59 --theme office/dracula --layout open-floor --at 2026-01-02T17:00:00Z --agents 6 --busy 0.5 out.png
package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"slices"
	"strings"
	"time"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/config"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

const block = 8

// sampleDesks is the snapshot tool's default desks a floor, which its cast is
// seated by.
const sampleDesks = 12

var (
	errUsage    = errors.New("usage: snap [flags] <out.png>")
	errTheme    = errors.New("unknown theme")
	errLayout   = errors.New("unknown layout")
	errTooSmall = errors.New("is too small for an office")
	errAgents   = errors.New("--agents is below 0")
	errBusy     = errors.New("--busy is outside 0..1")
	errTooLarge = fmt.Errorf("is too large for an office: a layout lays out a floor of at most %d pixels a side",
		blueprint.MaxSide)
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "snap:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("snap", flag.ContinueOnError)
	cols := fs.Int("cols", 168, "terminal columns")
	rows := fs.Int("rows", 59, "terminal rows, the footer's included")
	themeName := fs.String("theme", config.DefaultTheme, "theme and variant: "+strings.Join(config.ThemeNames(), ", ")+
		"; a theme alone is its first variant, and today's names (dracula) are the office's")
	layoutName := fs.String("layout", "", "built-in layout name: "+strings.Join(blueprint.Names(), ", ")+" (default: the theme's)")
	at := fs.String("at", "2026-01-02T10:00:00Z", "instant, RFC 3339")
	agents := fs.Int("agents", 0, "how many of the snapshot tool's sample agents sit in it")
	load := fs.Float64("busy", -1, "the CPU's share, 0..1, over the last ten minutes: its clouds; none by default")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() != 1 {
		return errUsage
	}
	if err := checkCounts(*agents, *load); err != nil {
		return err
	}
	chosen, ok := config.ParseTheme(*themeName)
	if !ok {
		return fmt.Errorf("%w %q, choose one of: %s", errTheme, *themeName, strings.Join(config.ThemeNames(), ", "))
	}
	if err := checkLayout(fs, *layoutName); err != nil {
		return err
	}
	now, err := time.Parse(time.RFC3339, *at)
	if err != nil {
		return fmt.Errorf("reading -at: %w", err)
	}
	d, err := loadWorld(chosen, *layoutName)
	if err != nil {
		return err
	}
	w := d.world
	// Two scene pixels to a terminal row, and the footer takes the last row.
	in := &scene.Input{
		Viewport: layout.Full(*cols, 2*(*rows-1)),
		Layout:   d.layout,
		World:    w,
		Theme:    d.colors,
		Timing:   clock.Full.Timing(now),
		Settled:  true,
		Scale:    1,
	}
	if *agents > 0 {
		in.Agents = refimg.SampleScene(now, sampleDesks, *agents)
	}
	if *load >= 0 {
		in.CPU = cpuAt(now, float32(*load))
	}
	f, ok := scene.NewEngine(w.Pack).Render(in)
	if !ok {
		return fmt.Errorf("%dx%d %w", *cols, *rows, noOffice(w.Pack.Room(), in.Viewport))
	}
	return writePNG(f.Pixels, fs.Arg(0))
}

// noOffice is why no office is drawn on v in room: too large where its floor
// would be wider or taller than any layout lays one out (blueprint.MaxSide),
// else too small.
func noOffice(room *art.Room, v layout.Viewport) error {
	if box, ok := layout.FloorBoxIn(room, v); ok && max(box.W, box.H) > blueprint.MaxSide {
		return errTooLarge
	}
	return errTooSmall
}

// writePNG draws px a block to a pixel and writes it to path.
func writePNG(px *pix.Buffer, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, px.W()*block, px.H()*block))
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			c := px.At(x/block, y/block)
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

// checkLayout refuses a name no built-in layout has, which a --layout that is given but empty is.
// It parses no layout (blueprint.Names); loadWorld checks the layout against the theme's pack.
func checkLayout(fs *flag.FlagSet, name string) error {
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == "layout" })
	if !given {
		return nil
	}
	if !slices.Contains(blueprint.Names(), name) {
		return fmt.Errorf("%w %q, choose one of: %s", errLayout, name, strings.Join(blueprint.Names(), ", "))
	}
	return nil
}

// drawing is what the frame is drawn as: a theme, loaded, the variant of it
// whose colors it is in, and the layout it is laid out by.
type drawing struct {
	world  *world.World
	colors *theme.Theme
	layout string
}

// loadWorld is the theme chosen, which the frame is drawn from, its pack the
// one the layouts are resolved against, in the variant chosen, else its first;
// laid out by the layout called name, else the theme's own, once that has been
// checked against the pack (blueprint.Check).
func loadWorld(chosen config.Theme, name string) (drawing, error) {
	w, err := world.Load(chosen.Name)
	if err != nil {
		return drawing{}, err
	}
	colors, ok := chosen.Of(w)
	if !ok {
		return drawing{}, fmt.Errorf("%w %q: theme %s has no such variant", errTheme, chosen.String(), w.Name)
	}
	name = cmp.Or(name, w.Layout)
	if err := blueprint.Check(w.Pack, name); err != nil {
		return drawing{}, err
	}
	return drawing{world: w, colors: colors, layout: name}, nil
}

// cpuAt is forty closed slices at share, the last ending at end truncated to the
// slice span.
func cpuAt(end time.Time, share float32) []busy.Slice {
	last := end.Truncate(busy.SliceSpan)
	out := make([]busy.Slice, 40)
	for i := range out {
		out[i] = busy.Slice{Start: last.Add(time.Duration(i-40) * busy.SliceSpan), Busy: share}
	}
	return out
}

// checkCounts refuses a negative cast and a share that is not -1 (none) and not
// within 0..1, a NaN among them.
func checkCounts(agents int, load float64) error {
	if agents < 0 {
		return errAgents
	}
	if load != -1 && (!(load >= 0) || load > 1) {
		return fmt.Errorf("%w: %v", errBusy, load)
	}
	return nil
}
