// Command layoutgen writes today's office of one floor at one pane size as a
// layout file: the floor Compute lays out, lifted into a plain floor and
// written by blueprint.Write, which reads it back before it returns it. The
// file fits that pane and larger ones, which only widen its last column and
// deepen its last row.
//
//	layoutgen --floor 0 --cols 168 --rows 59 [--name floor-0-168x59] out.layout
//	layoutgen --floor 0 --px 137x121 [--name floor-0-137x121px] out.layout
//
// --px names the pane in pixels, a terminal column one pixel wide and a row
// two tall, so it reaches the odd heights --rows can't; give it or --cols and
// --rows, not both. The layout's name is the file's name without .layout, so
// name the output path after it to load the file as a layout.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world"
)

// floors is how many floors layoutgen writes today's office of: floors 0 to 9.
const floors = 10

var (
	errUsage     = errors.New("usage: layoutgen [--floor N] [--cols C --rows R | --px WxH] [--name NAME] <out.layout>")
	errFloor     = fmt.Errorf("--floor is outside 0..%d", floors-1)
	errTooSmall  = errors.New("is too small for an office")
	errPaneTwice = errors.New("give --px or --cols and --rows, not both")
	errPx        = errors.New("--px is <w>x<h>, a width and a height in pixels, each 1 or more")
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "layoutgen:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("layoutgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	floor := fs.Int("floor", 0, "the floor of today's office, 0 to 9")
	cols := fs.Int("cols", 168, "terminal columns")
	rows := fs.Int("rows", 59, "terminal rows, the footer's included")
	px := fs.String("px", "", "the pane in pixels, <w>x<h>, in place of --cols and --rows")
	name := fs.String("name", "", "the layout's name (default floor-N-CxR, or floor-N-WxHpx)")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() != 1 {
		return errUsage
	}
	if *floor < 0 || *floor >= floors {
		return fmt.Errorf("%w: %d", errFloor, *floor)
	}
	p, err := paneOf(fs, *cols, *rows, *px)
	if err != nil {
		return err
	}
	if *name == "" {
		*name = fmt.Sprintf("floor-%d-%s", *floor, p.name)
	}
	office, err := world.Load("office")
	if err != nil {
		return fmt.Errorf("loading the office theme: %w", err)
	}
	s, ok := layout.Compute(office.Pack, p.v, nil, layout.FloorSeed(*floor))
	if !ok {
		return fmt.Errorf("%s %w", p.size, errTooSmall)
	}
	// The heading is one of Write's comments, so its size cap and read-back
	// cover it too.
	heading := fmt.Sprintf("Today's office, floor %d, at %s: written by cmd/layoutgen.", *floor, p.heading)
	text, err := blueprint.Write(*name, layout.Lift(s), heading)
	if err != nil {
		return err
	}
	out := fs.Arg(0)
	//nolint:gosec // a layout file anyone may read, at the path the caller asked for
	if werr := os.WriteFile(out, []byte(text), 0o644); werr != nil {
		return fmt.Errorf("writing the layout: %w", werr)
	}
	lines := strings.Count(text, "\n")
	if _, err = fmt.Fprintf(stdout, "pane %dx%d, %d desks, %d lines: %s\n", p.v.Size.W, p.v.Size.H, len(s.HomeDesks), lines, out); err != nil {
		return fmt.Errorf("printing what was written: %w", err)
	}
	return nil
}

// pane is the pane layoutgen writes today's office at: its viewport, and how
// the file's default name, its heading and an error name it.
type pane struct {
	v                   layout.Viewport
	name, heading, size string
}

// paneOf is the pane the flags name: --px in pixels, or else --cols and
// --rows in terminal cells, two pixels to a row and the footer's row not the
// office's. It is an error to give --px and either of the others.
func paneOf(fs *flag.FlagSet, cols, rows int, px string) (pane, error) {
	cells := false
	fs.Visit(func(f *flag.Flag) { cells = cells || f.Name == "cols" || f.Name == "rows" })
	if px == "" {
		size := fmt.Sprintf("%dx%d", cols, rows)
		return pane{layout.Full(cols, 2*(rows-1)), size, fmt.Sprintf("%d by %d terminal cells", cols, rows), size}, nil
	}
	if cells {
		return pane{}, errPaneTwice
	}
	ws, hs, _ := strings.Cut(px, "x")
	w, errW := strconv.Atoi(ws)
	h, errH := strconv.Atoi(hs)
	if errW != nil || errH != nil || w < 1 || h < 1 {
		return pane{}, fmt.Errorf("%w: %q", errPx, px)
	}
	size := fmt.Sprintf("%dx%d", w, h)
	return pane{layout.Full(w, h), size + "px", fmt.Sprintf("%d by %d pixels", w, h), size}, nil
}
