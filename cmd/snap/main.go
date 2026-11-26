// Command snap writes one frame of the office as a PNG, one 8x8 block per scene
// pixel with no footer, to set beside the reference images by eye: empty, or with
// the first agents of the cast pixtuoid's snapshot tool draws.
//
//	snap --cols 168 --rows 59 --theme dracula --weather rain --at 2026-01-02T17:00:00Z --agents 6 out.png
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"time"

	"tuios-office/internal/refimg"
	"tuios-office/internal/scene"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
)

const block = 8

// sampleDesks is the snapshot tool's default desks a floor, which its cast is
// seated by.
const sampleDesks = 12

var (
	errUsage    = errors.New("usage: snap [flags] <out.png>")
	errTheme    = errors.New("unknown theme")
	errWeather  = errors.New("unknown weather")
	errTooSmall = errors.New("is too small for an office")
	errAgents   = errors.New("--agents is below 0")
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
	themeName := fs.String("theme", "normal", "theme name")
	weather := fs.String("weather", "clear", "weather name")
	at := fs.String("at", "2026-01-02T10:00:00Z", "instant, RFC 3339")
	agents := fs.Int("agents", 0, "how many of the snapshot tool's sample agents sit in it")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() != 1 {
		return errUsage
	}
	if *agents < 0 {
		return errAgents
	}
	th := theme.ByName(*themeName)
	if th == nil {
		return fmt.Errorf("%w %q", errTheme, *themeName)
	}
	w, ok := sky.ParseWeather(*weather)
	if !ok {
		return fmt.Errorf("%w %q", errWeather, *weather)
	}
	now, err := time.Parse(time.RFC3339, *at)
	if err != nil {
		return fmt.Errorf("reading -at: %w", err)
	}
	pack, err := art.LoadBundled()
	if err != nil {
		return fmt.Errorf("loading the bundled art: %w", err)
	}
	// Two scene pixels to a terminal row, and the footer takes the last row.
	in := &scene.Input{
		Viewport: layout.Full(*cols, 2*(*rows-1)),
		Theme:    th,
		Timing:   clock.Full.Timing(now),
		Weather:  sky.Forced(w),
		Settled:  true,
		Scale:    1,
	}
	if *agents > 0 {
		in.Agents = refimg.SampleScene(now, sampleDesks, *agents)
	}
	f, ok := scene.NewEngine(pack).Render(in)
	if !ok {
		return fmt.Errorf("%dx%d %w", *cols, *rows, errTooSmall)
	}
	img := image.NewRGBA(image.Rect(0, 0, f.Pixels.W()*block, f.Pixels.H()*block))
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			c := f.Pixels.At(x/block, y/block)
			img.SetRGBA(x, y, color.RGBA{c.R, c.G, c.B, 255})
		}
	}
	out, err := os.Create(fs.Arg(0))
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
