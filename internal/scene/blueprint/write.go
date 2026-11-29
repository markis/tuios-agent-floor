package blueprint

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)

// Writing a floor as a layout file: one panel the size of the floor with the
// apron above it, every column and row fixed but the last of each, which
// stretches; the regions, finishes and blocked floor drawn in as few regions
// layers as a greedy packing needs; and every desk and piece placed by a line
// of its own, in the floor's order, so that reading the file back numbers them
// as the floor does.

// floorChar is the character Write gives floor.
const floorChar = '.'

// writeChars is the characters Write gives the legend's other meanings, in
// turn: ASCII letters and digits, then letters of other scripts, every one a
// legend character of one column.
var writeChars = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789" +
	"αβγδεζηθικλμνξπρστυφχψωΓΔΘΛΞΠΣΦΨΩ" +
	"бвгджзийклмнптфцчшщъыьэюяБГДЖЗИЛПФЦЧШЩЪЫЬЭЮЯ" +
	"àáâãäåæçèéêëìíîïðñòóôõöøùúûüýþÿÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞ")

// deskEntry is the catalog's desk, which a floor's desks are.
const deskEntry = "desk"

// What can stop Write.
var (
	errWriteNil     = errors.New("no floor: it is nil")
	errWriteChars   = fmt.Errorf("are more meanings than the %d characters Write gives them", len(writeChars))
	errWriteOutside = errors.New("lies outside the floor and the apron above it, which are all a file draws")
	errWriteSize    = fmt.Errorf("is over the %d KiB a layout file holds", maxFileSize>>10)
	errWriteBack    = errors.New("reads back other than written")
	errWriteName    = errors.New("is no name a file can write: one word, with no '#' or control character")
	errWriteComment = errors.New("holds a control character, which would end its line")
)

// The ranks of a written legend's lines, in the order it writes them.
const (
	rankFloor = iota
	rankBlocked
	rankDesk
	rankPiece
	rankRegion
	rankFinish
)

// meaningLine is one line of a written legend: what it means, as the legend
// writes it, and its character.
type meaningLine struct {
	rank    int
	meaning string
	char    rune
}

// drawnBox is an area a regions layer draws: a region, a finish or a blocked
// box, named for errors, in the panel's cells.
type drawnBox struct {
	name    string
	line    *meaningLine
	bounds  layout.Bounds // in the panel's cells
	blocked bool
}

// placing is a desk or a piece placed by a line: its meaning's line and its
// cell in the panel.
type placing struct {
	line     *meaningLine
	col, row int
}

// writer is a floor being written.
type writer struct {
	f      *layout.Floor
	apron  int           // the rows of apron in the room of f's pack
	grid   layout.Bounds // the floor's box with the apron above it, a cell a pixel
	lines  []*meaningLine
	pieces map[string]*meaningLine // each desk's and piece's line, by its meaning
	boxes  []drawnBox
	places []placing // each desk, then each piece, in the floor's order
	layers [][]rune  // each regions layer's cells, row by row
}

// Write is f as a layout file's text, drawn at f's own size: one panel, every
// column and row fixed but the last of each, which stretches. The file opens
// with comments, each a line of its own after "# ", then Write's own.
//
// The file draws the apron (@apron) and numbers its desks as written
// (@desks written), placing every desk and piece by a @place line in f's order.
// Its legend gives floor, then blocked floor, the desks, the pieces, the
// regions and the finishes, one character a meaning (a finish a character each,
// one character being one box). Its regions, finishes and blocked boxes are
// packed greedily into regions layers, in that order, two that overlap on
// separate ones. MaxDesks is the caller's cap, no part of a file.
//
// It returns an error, and no text, for what it can't write: a comment holding
// a control character, a floor Check refuses, a region whose name is not one
// word with no '#' or control character, more meanings than it has characters,
// a piece or box outside the floor and its apron, a file over the size a
// layout holds, the comments counted. Before it returns a file, it reads it
// back, Resolving it at f's viewport under f's cap, and returns an error
// naming the first field that differs from f, where one does. It never panics.
func Write(name string, f *layout.Floor, comments ...string) (string, error) {
	if f == nil {
		return "", errWriteNil
	}
	if !isName(name) {
		return "", fmt.Errorf("layout name %q %w", name, errLayoutName)
	}
	for i, c := range comments {
		if hasControl(c) {
			return "", fmt.Errorf("comment %d, %q, %w", i, c, errWriteComment)
		}
	}
	if err := f.Check(); err != nil {
		return "", fmt.Errorf("layout %s: %w", name, err)
	}
	w, err := newWriter(f)
	if err != nil {
		return "", fmt.Errorf("layout %s: %w", name, err)
	}
	text := w.text(name, comments)
	pane := fmt.Sprintf("%dx%d", f.Viewport.Size.W, f.Viewport.Size.H)
	if len(text) > maxFileSize {
		return "", fmt.Errorf("layout %s at %s: the file, %d KiB, %w", name, pane, (len(text)+1023)>>10, errWriteSize)
	}
	if err := readsBack(name, text, f); err != nil {
		return "", fmt.Errorf("layout %s at %s: the file %w", name, pane, err)
	}
	return text, nil
}

// readsBack finds where text, read as the layout called name at f's viewport
// under f's cap, is not f: an error from Parse or Resolve, or the first field
// that differs.
func readsBack(name, text string, f *layout.Floor) error {
	file, err := Parse(name, []byte(text), f.Pack)
	if err != nil {
		return fmt.Errorf("%w: %w", errWriteBack, err)
	}
	g, err := file.Resolve(f.Viewport, f.MaxDesks)
	if err != nil {
		return fmt.Errorf("%w: %w", errWriteBack, err)
	}
	if d := floorDifference(f, g); d != "" {
		return fmt.Errorf("%w: %s", errWriteBack, d)
	}
	return nil
}

// newWriter is f, a floor Check takes, ready to write: its legend, its boxes
// packed into regions layers, its desks and pieces placed.
func newWriter(f *layout.Floor) (*writer, error) {
	room := f.Pack.Room()
	box, _ := layout.FloorBoxIn(room, f.Viewport)
	apron := room.WallBandToTopMargin
	w := &writer{
		f:      f,
		apron:  apron,
		grid:   layout.Bounds{X: box.X, Y: box.Y - apron, W: box.W, H: box.H + apron},
		pieces: map[string]*meaningLine{},
	}
	w.lines = append(w.lines, &meaningLine{rank: rankFloor, meaning: wordFloor, char: floorChar})
	if err := w.areas(); err != nil {
		return nil, err
	}
	if err := w.furniture(); err != nil {
		return nil, err
	}
	if err := w.giveChars(); err != nil {
		return nil, err
	}
	w.pack()
	return w, nil
}

// areas gives each region and finish a legend line, and blocked floor one where
// the floor has any, and lists every box a regions layer draws: the regions,
// the finishes, then the blocked boxes, in the floor's order.
func (w *writer) areas() error {
	for _, r := range w.f.Regions {
		if words := strings.Fields(r.Name); len(words) != 1 || words[0] != r.Name || strings.ContainsRune(r.Name, '#') || unprintable(r.Name) {
			return fmt.Errorf("region %q %w", r.Name, errWriteName)
		}
		line := &meaningLine{rank: rankRegion, meaning: regionMeaning(r)}
		w.lines = append(w.lines, line)
		if err := w.addBox(fmt.Sprintf("region %q", r.Name), line, r.Bounds, false); err != nil {
			return err
		}
	}
	for i, fin := range w.f.Finishes {
		line := &meaningLine{rank: rankFinish, meaning: finishMeaning(fin)}
		w.lines = append(w.lines, line)
		if err := w.addBox(fmt.Sprintf("finish %d, %s,", i, fin.Piece.Name), line, fin.Bounds, false); err != nil {
			return err
		}
	}
	var blocked *meaningLine
	for i, b := range w.f.Blocked {
		if b.W <= 0 || b.H <= 0 {
			continue // no cell to block
		}
		if blocked == nil {
			blocked = &meaningLine{rank: rankBlocked, meaning: wordBlocked}
			w.lines = append(w.lines, blocked)
		}
		if err := w.addBox(fmt.Sprintf("blocked box %d", i), blocked, b, true); err != nil {
			return err
		}
	}
	return nil
}

// addBox lists b, a box of the floor, to be drawn as line's character, or says
// it lies outside the panel.
func (w *writer) addBox(name string, line *meaningLine, b layout.Bounds, blocked bool) error {
	cells := layout.Bounds{X: b.X - w.grid.X, Y: b.Y - w.grid.Y, W: b.W, H: b.H}
	if cells.X < 0 || cells.Y < 0 || cells.Right() > w.grid.W || cells.Bottom() > w.grid.H {
		return fmt.Errorf("%s %v %w", name, b, errWriteOutside)
	}
	w.boxes = append(w.boxes, drawnBox{name: name, line: line, bounds: cells, blocked: blocked})
	return nil
}

// furniture gives each desk's and piece's meaning a legend line, once, and
// places each, the desks in the floor's order, then the pieces in theirs. A
// piece on the wall or the band stands in the first row, as only its column
// counts.
func (w *writer) furniture() error {
	for i, d := range w.f.Desks {
		line := w.pieceLine(rankDesk, deskEntry+" "+facingWord(d.Facing))
		if err := w.place(line, d.At, fmt.Sprintf("desk %d", i)); err != nil {
			return err
		}
	}
	for i, p := range w.f.Pieces {
		line := w.pieceLine(rankPiece, pieceMeaning(p))
		at := p.At
		if p.OnWall || p.OnBand {
			at.Y = w.grid.Y
		}
		if err := w.place(line, at, fmt.Sprintf("piece %d, %s,", i, p.Piece.Name)); err != nil {
			return err
		}
	}
	return nil
}

// pieceLine is the legend line of a desk's or piece's meaning, added the first
// time it is asked for.
func (w *writer) pieceLine(rank int, meaning string) *meaningLine {
	line := w.pieces[meaning]
	if line == nil {
		line = &meaningLine{rank: rank, meaning: meaning}
		w.pieces[meaning] = line
		w.lines = append(w.lines, line)
	}
	return line
}

// place adds a @place of line's character at at, a point of the floor, or says
// it lies outside the panel.
func (w *writer) place(line *meaningLine, at layout.Point, name string) error {
	col, row := at.X-w.grid.X, at.Y-w.grid.Y
	if col < 0 || row < 0 || col >= w.grid.W || row >= w.grid.H {
		return fmt.Errorf("%s at (%d,%d) %w", name, at.X, at.Y, errWriteOutside)
	}
	w.places = append(w.places, placing{line, col, row})
	return nil
}

// giveChars gives each legend line but floor's a character of writeChars: the
// areas first, blocked floor, the regions and the finishes, whose characters
// fill the grids, so that they take the one-byte ones; then the desks and the
// pieces, which only the @place lines name.
func (w *writer) giveChars() error {
	next := 0
	for _, rank := range []int{rankBlocked, rankRegion, rankFinish, rankDesk, rankPiece} {
		for _, line := range w.lines {
			if line.rank != rank {
				continue
			}
			if next == len(writeChars) {
				return fmt.Errorf("%d %w", len(w.lines)-1, errWriteChars)
			}
			line.char = writeChars[next]
			next++
		}
	}
	return nil
}

// pack draws each box in the first regions layer where it covers only floor,
// or blocked floor where it is blocked floor too, adding a layer where none
// has room.
func (w *writer) pack() {
	for _, b := range w.boxes {
		k := 0
		for k < len(w.layers) && !w.fits(w.layers[k], b) {
			k++
		}
		if k == len(w.layers) {
			layer := make([]rune, w.grid.W*w.grid.H)
			for i := range layer {
				layer[i] = floorChar
			}
			w.layers = append(w.layers, layer)
		}
		for r := b.bounds.Y; r < b.bounds.Bottom(); r++ {
			for c := b.bounds.X; c < b.bounds.Right(); c++ {
				w.layers[k][r*w.grid.W+c] = b.line.char
			}
		}
	}
}

// fits reports whether b can be drawn in layer: each of its cells is floor, or
// b's own character where b is blocked floor.
func (w *writer) fits(layer []rune, b drawnBox) bool {
	for r := b.bounds.Y; r < b.bounds.Bottom(); r++ {
		for c := b.bounds.X; c < b.bounds.Right(); c++ {
			if cell := layer[r*w.grid.W+c]; cell != floorChar && (!b.blocked || cell != b.line.char) {
				return false
			}
		}
	}
	return true
}

// text is the file, called name, opening with comments.
func (w *writer) text(name string, comments []string) string {
	f, g := w.f, w.grid
	var b strings.Builder
	for _, c := range comments {
		fmt.Fprintf(&b, "# %s\n", c)
	}
	in := f.Viewport.Insets
	fmt.Fprintf(&b, "# %s: a floor written by blueprint.Write at one pane size.\n", name)
	fmt.Fprintf(&b, "# Pane %dx%d, insets %d %d %d %d (top, right, bottom, left): the floor is %dx%d from (%d,%d),\n",
		f.Viewport.Size.W, f.Viewport.Size.H, in.Top, in.Right, in.Bottom, in.Left, g.W, g.H-w.apron, g.X, g.Y+w.apron)
	fmt.Fprintf(&b, "# and the %d rows of apron above it are drawn too.\n", w.apron)
	fmt.Fprintf(&b, "# %d desks, %d pieces, %d regions, %d finishes, %d blocked boxes and %d walls.\n",
		len(f.Desks), len(f.Pieces), len(f.Regions), len(f.Finishes), len(f.Blocked), len(f.Walls))
	b.WriteString("# Every column and row is fixed but the last of each, which stretches: the file fits this pane,\n" +
		"# and a larger one only widens its last column and deepens its last row.\n\n")
	fmt.Fprintf(&b, "%s %s\n%s %s\n%s\n%s %s\n", dirLayout, name, dirLane, f.Lane, dirApron, dirDesks, desksWritten)
	for _, wall := range f.Walls {
		fmt.Fprintf(&b, "%s %s %s", dirWall, wall.Region, facingWord(wall.Side))
		if len(wall.Doors) > 0 {
			fmt.Fprintf(&b, " door %d", wall.Doors[0])
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "\n%s\n", dirLegend)
	for rank := rankFloor; rank <= rankFinish; rank++ {
		for _, line := range w.lines {
			if line.rank == rank {
				fmt.Fprintf(&b, "  %c  %s\n", line.char, line.meaning)
			}
		}
	}
	fmt.Fprintf(&b, "\n%s floor\n%s  %s1\n", dirPanel, dirCols, strings.Repeat("=", g.W-1))
	for _, layer := range w.layers {
		fmt.Fprintf(&b, "%s %s\n", dirLayer, layerRegions)
		for r := range g.H {
			mark := '='
			if r == g.H-1 {
				mark = '1'
			}
			fmt.Fprintf(&b, "%c  %s\n", mark, string(layer[r*g.W:(r+1)*g.W]))
		}
		b.WriteByte('\n')
	}
	for _, p := range w.places {
		fmt.Fprintf(&b, "%s %c %d %d\n", dirPlace, p.line.char, p.col, p.row)
	}
	return b.String()
}

// facingWord is the word a legend or a @wall writes f as.
func facingWord(f art.Facing) string {
	for word, facing := range facings {
		if facing == f {
			return word
		}
	}
	return fmt.Sprintf("facing-%d", f)
}

// pieceMeaning is p's meaning as a legend writes it: its entry, its facing
// where it is not South, then its rank, wall, band and sort-south where it has
// them.
func pieceMeaning(p layout.Placed) string {
	words := []string{p.Piece.Name}
	if p.Facing != art.South {
		words = append(words, facingWord(p.Facing))
	}
	if p.Optional != 0 {
		words = append(words, fmt.Sprintf("%s %d", wordOptional, p.Optional))
	}
	for _, w := range []struct {
		set  bool
		word string
	}{{p.OnWall, wordWall}, {p.OnBand, wordBand}, {p.SortSouth, wordSortSouth}} {
		if w.set {
			words = append(words, w.word)
		}
	}
	return strings.Join(words, " ")
}

// regionMeaning is r's meaning as a legend writes it.
func regionMeaning(r layout.Region) string {
	words := []string{wordRegion, r.Name}
	if r.Gather {
		words = append(words, "gather")
	}
	if r.Wander != 0 {
		words = append(words, fmt.Sprintf("wander %d", r.Wander))
	}
	return strings.Join(words, " ")
}

// finishMeaning is fin's meaning as a legend writes it.
func finishMeaning(fin layout.Finish) string {
	words := []string{wordFinish, fin.Piece.Name}
	if fin.Sorted {
		words = append(words, wordSorted)
	}
	if fin.Lead != 0 {
		words = append(words, strconv.Itoa(fin.Lead))
	}
	return strings.Join(words, " ")
}
