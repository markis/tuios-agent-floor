// Command png2sprite turns cells of a sprite-sheet PNG into a `.sprite` file, a
// developer tool: it never runs with the office.
//
//	go run ./cmd/png2sprite --sheet FILE.png [--cell 48x48] --frames "C,R C,R ..." \
//	    [--size WxH] [--merge 6] [--palette pack.toml ...] [--keys U+1401-U+166C,U+1200-U+135A] \
//	    [--head front|back|side|crown] --name NAME [--comment TEXT] -o DIR
//	go run ./cmd/png2sprite --sheet FILE.png --frames "..." --measure
//
// Cells count from 1, column then row. Each is merged of near-duplicate colors,
// halved, and cropped to one box with the feet on the last row; DIR/NAME.sprite
// is written and the palette lines for the colors no --palette file has go to
// stdout. --measure prints the union box, WxH, and writes nothing.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/png" // the sheets are PNGs
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var (
	errSize     = errors.New("is not a size written WxH")
	errFrame    = errors.New("is not a frame written COLUMN,ROW")
	errNoFrames = errors.New("--frames names no cell")
	errNoSheet  = errors.New("--sheet and --frames are required")
	errNoOutput = errors.New("--name and -o are required")
	errHead     = errors.New("is not a view: use front, back, side or crown")
	errBlank    = errors.New("the cells have no opaque pixel")
)

type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, ",") }
func (l *listFlag) Set(s string) error { *l = append(*l, s); return nil }

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "png2sprite:", err)
		os.Exit(1)
	}
}

// parseDims is a size written WxH: X is the width and Y the height.
func parseDims(s string) (image.Point, error) {
	var w, h int
	if _, err := fmt.Sscanf(s, "%dx%d", &w, &h); err != nil || w < 1 || h < 1 {
		return image.Point{}, fmt.Errorf("%q %w", s, errSize)
	}
	return image.Pt(w, h), nil
}

func parseFrames(s string) ([][2]int, error) {
	var cells [][2]int
	for f := range strings.FieldsSeq(s) {
		var c, r int
		if _, err := fmt.Sscanf(f, "%d,%d", &c, &r); err != nil {
			return nil, fmt.Errorf("%q %w", f, errFrame)
		}
		cells = append(cells, [2]int{c, r})
	}
	if len(cells) == 0 {
		return nil, errNoFrames
	}
	return cells, nil
}

// readSheet cuts, merges and halves the frames' cells of the sheet.
func readSheet(path, cell, frames string, merge int) ([]*Grid, error) {
	size, err := parseDims(cell)
	if err != nil {
		return nil, err
	}
	cells, err := parseFrames(frames)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path) //nolint:gosec // the sheet the caller asked for
	if err != nil {
		return nil, fmt.Errorf("opening the sheet: %w", err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	grids := make([]*Grid, len(cells))
	for i, c := range cells {
		if grids[i], err = Cut(img, size.X, size.Y, c[0], c[1]); err != nil {
			return nil, err
		}
	}
	Merge(grids, merge)
	for i, g := range grids {
		grids[i] = Halve(g)
	}
	return grids, nil
}

// options are the flags of a run.
type options struct {
	sheet, cell, frames, size string
	merge                     int
	keys, head, name, comment string
	out                       string
	measure                   bool
	palettes                  listFlag
}

func parseOptions(args []string) (*options, error) {
	var o options
	fs := flag.NewFlagSet("png2sprite", flag.ContinueOnError)
	fs.StringVar(&o.sheet, "sheet", "", "the sprite-sheet PNG")
	fs.StringVar(&o.cell, "cell", "48x48", "a cell's size in the sheet, WxH")
	fs.StringVar(&o.frames, "frames", "", `cells to cut, "COLUMN,ROW COLUMN,ROW ...", counted from 1`)
	fs.StringVar(&o.size, "size", "", "the frames' size after halving, WxH (default: the union of their opaque boxes)")
	fs.IntVar(&o.merge, "merge", 6, "colors whose channels all differ by at most this become the more frequent one")
	fs.StringVar(&o.keys, "keys", "U+1401-U+166C,U+1200-U+135A", "the keys new colors take, in order")
	fs.StringVar(&o.head, "head", "front", "the head mark's view: front, back, side or crown")
	fs.StringVar(&o.name, "name", "", "the sprite's name: the file is NAME.sprite")
	fs.StringVar(&o.comment, "comment", "", "text for the file's header")
	fs.StringVar(&o.out, "o", "", "the directory to write into")
	fs.BoolVar(&o.measure, "measure", false, "print the union box at half size, WxH, and write nothing")
	fs.Var(&o.palettes, "palette", "a pack.toml whose keys the sprite reuses (repeatable)")
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("flags: %w", err)
	}
	if o.sheet == "" || o.frames == "" {
		return nil, errNoSheet
	}
	return &o, nil
}

func run(args []string, stdout io.Writer) error {
	o, err := parseOptions(args)
	if err != nil {
		return err
	}
	grids, err := readSheet(o.sheet, o.cell, o.frames, o.merge)
	if err != nil {
		return err
	}
	u := UnionBox(grids)
	if !u.OK {
		return errBlank
	}
	if o.measure {
		if _, werr := fmt.Fprintf(stdout, "%dx%d\n", u.W(), u.H()); werr != nil {
			return fmt.Errorf("writing the size: %w", werr)
		}
		return nil
	}
	if o.name == "" || o.out == "" {
		return errNoOutput
	}
	if !slices.Contains([]string{"front", "back", "side", "crown"}, o.head) {
		return fmt.Errorf("--head %q %w", o.head, errHead)
	}
	return write(o, grids, stdout)
}

// write crops the frames, keys them, writes the sprite file and prints the new
// palette lines.
func write(o *options, grids []*Grid, stdout io.Writer) error {
	var box image.Point
	if o.size != "" {
		var err error
		if box, err = parseDims(o.size); err != nil {
			return err
		}
	}
	grids = Crop(grids, box.X, box.Y)
	pal := NewPalette()
	for _, p := range o.palettes {
		src, err := os.ReadFile(p) //nolint:gosec // the palette file the caller named
		if err != nil {
			return fmt.Errorf("reading the palette: %w", err)
		}
		pal.Read(string(src))
	}
	keyList, err := ParseKeys(o.keys)
	if err != nil {
		return err
	}
	of, added, err := Assign(grids, pal, keyList)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(o.out, 0o750); err != nil {
		return fmt.Errorf("making the directory: %w", err)
	}
	text := Sprite(grids, of, o.head, o.comment)
	if err := os.WriteFile(filepath.Join(o.out, o.name+".sprite"), []byte(text), 0o600); err != nil {
		return fmt.Errorf("writing the sprite: %w", err)
	}
	for _, n := range added {
		if _, err := fmt.Fprintln(stdout, n.Line()); err != nil {
			return fmt.Errorf("writing the palette lines: %w", err)
		}
	}
	return nil
}
