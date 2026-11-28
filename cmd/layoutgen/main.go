// Command layoutgen writes today's office of one floor at one pane size as a
// layout file: the floor Compute lays out, lifted into a plain floor and
// written by blueprint.Write, which reads it back before it returns it. The
// file fits that pane and larger ones, which only widen its last column and
// deepen its last row.
//
//	layoutgen --floor 0 --cols 168 --rows 59 [--name floor-0-168x59] out.layout
//
// The layout's name is the file's name without .layout, so name the output
// path after it to load the file as a layout.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"tuios-office/internal/scene/blueprint"
	"tuios-office/internal/scene/layout"
)

// floors is how many floors layoutgen writes today's office of: floors 0 to 9.
const floors = 10

var (
	errUsage    = errors.New("usage: layoutgen [--floor N] [--cols C] [--rows R] [--name NAME] <out.layout>")
	errFloor    = fmt.Errorf("--floor is outside 0..%d", floors-1)
	errTooSmall = errors.New("is too small for an office")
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
	name := fs.String("name", "", "the layout's name (default floor-N-CxR)")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() != 1 {
		return errUsage
	}
	if *floor < 0 || *floor >= floors {
		return fmt.Errorf("%w: %d", errFloor, *floor)
	}
	if *name == "" {
		*name = fmt.Sprintf("floor-%d-%dx%d", *floor, *cols, *rows)
	}
	// Two scene pixels to a terminal row, and the footer takes the last row.
	v := layout.Full(*cols, 2*(*rows-1))
	s, ok := layout.Compute(v, nil, layout.FloorSeed(*floor))
	if !ok {
		return fmt.Errorf("%dx%d %w", *cols, *rows, errTooSmall)
	}
	// The heading is one of Write's comments, so its size cap and read-back
	// cover it too.
	heading := fmt.Sprintf("Today's office, floor %d, at %d by %d terminal cells: written by cmd/layoutgen.", *floor, *cols, *rows)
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
	if _, err = fmt.Fprintf(stdout, "pane %dx%d, %d desks, %d lines: %s\n", v.Size.W, v.Size.H, len(s.HomeDesks), lines, out); err != nil {
		return fmt.Errorf("printing what was written: %w", err)
	}
	return nil
}
