package blueprint

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"tuios-office/internal/scene/art"
)

// maxFileSize is the most a layout file holds, in bytes.
const maxFileSize = 256 << 10

// The directives.
const (
	dirLayout   = "@layout"
	dirLegend   = "@legend"
	dirLane     = "@lane"
	dirWall     = "@wall"
	dirFallback = "@fallback"
	dirPanel    = "@panel"
	dirCols     = "@cols"
	dirLayer    = "@layer"
	dirFrame    = "@frame"
)

// once is the directives a file gives once at most.
var once = []string{dirLayout, dirLane, dirFallback, dirFrame, dirLegend}

// usage is what each directive takes after its name.
var usage = map[string]string{
	dirLayout:   "one name",
	dirLegend:   "nothing",
	dirLane:     "one region",
	dirFallback: "one layout's name",
	dirWall:     "a region, a side and maybe door <percent>",
	dirPanel:    "one name",
	dirCols:     "its marks",
	dirLayer:    "regions or furniture",
	dirFrame:    "columns or rows, then <panel>:<weight> for each panel",
}

// The kinds of layer.
const (
	layerRegions   = "regions"
	layerFurniture = "furniture"
)

// The words a legend meaning starts with, where it is no catalog entry.
const (
	wordFloor   = "floor"
	wordBlocked = "blocked"
	wordRegion  = "region"
	wordFinish  = "finish"
)

var meaningWords = []string{wordFloor, wordBlocked, wordRegion, wordFinish}

// facings is each facing word's facing: a piece's in the legend, a wall's side.
var facings = map[string]art.Facing{"north": art.North, "south": art.South, "east": art.East, "west": art.West}

// kindNames names the meanings a furniture layer can't hold.
var kindNames = map[MeaningKind]string{Blocked: "blocked floor", Region: "a region", Finish: "a finish"}

// What a LineError's Err can be.
var (
	errTooBig        = fmt.Errorf("the file is over %d KiB", maxFileSize>>10)
	errNotUTF8       = errors.New("the file is not UTF-8")
	errNoLayout      = errors.New("the file has no @layout")
	errLayoutName    = errors.New("is not lowercase letters, digits and '-'")
	errNotFileName   = errors.New("is not the file's name")
	errDirective     = errors.New("unknown directive")
	errTwice         = errors.New("comes once")
	errArgs          = errors.New("takes")
	errStray         = errors.New("this line is not a directive, and no @legend or grid is open to hold it (a grid's rows run unbroken)")
	errOutsidePanel  = errors.New("belongs to a @panel")
	errLegendLine    = errors.New("a legend line is <char> <meaning>")
	errLegendChar    = errors.New("a legend character is a printable character but a space, '#' or '@'")
	errHashChar      = fmt.Errorf("'#' starts a comment and can't be a legend character; %w", errLegendChar)
	errCharTwice     = errors.New("is given twice")
	errNoEntry       = errors.New("the catalog has no entry")
	errFacing        = errors.New("is not a facing (north, south, east or west), optional <rank> or wall")
	errPieceWords    = errors.New("a piece is <entry> [north|south|east|west] [optional <rank>] [wall], each once")
	errRank          = errors.New("optional takes a rank from 1 to 9")
	errRegionWords   = errors.New("a region is region <name> [gather] [wander <share>]")
	errShare         = errors.New("wander takes a share from 1 to 1000")
	errFinishWords   = errors.New("a finish is finish <entry>")
	errNotArea       = errors.New("has no area trait")
	errRegionTwice   = errors.New("two regions are called")
	errDeskFacing    = errors.New("a desk faces north or south")
	errDeskMarks     = errors.New("a desk is neither wall nor optional")
	errBareSeat      = errors.New("is a seat, placed through its body")
	errAreaPiece     = errors.New("is an area, drawn over a box, so the legend gives it as finish <entry>")
	errDecorFacing   = errors.New("faces south, or north too where its entry has flip_back: it has no seats and no dwell")
	errWallStop      = errors.New("is a stop or has seats, so it can't hang on the wall: its rests would be above the floor")
	errNoLane        = errors.New("the file has no @lane")
	errNoRegion      = errors.New("names no region")
	errSide          = errors.New("is not north, south, east or west")
	errDoor          = errors.New("door takes a percent from 0 to 100")
	errNoPanel       = errors.New("the file has no @panel")
	errPanelTwice    = errors.New("two panels are called")
	errColsTwice     = errors.New("@cols comes once a panel")
	errNoCols        = errors.New("has no @cols before its layers")
	errNoRegions     = errors.New("has no regions layer")
	errNoFurniture   = errors.New("has no furniture layer")
	errNoRows        = errors.New("has no rows")
	errMark          = errors.New("is not '=', '1'-'9' or 't'")
	errNoStretch     = errors.New("have no stretch mark")
	errTab           = errors.New("a grid holds no tab")
	errRowShape      = errors.New("a grid row is <mark> <cells>: its mark, spaces, then a character a cell")
	errCellCount     = errors.New("a row has a cell for each mark of @cols")
	errRowCount      = errors.New("a panel's grids are one size")
	errRowMarks      = errors.New("a panel's grids carry the same row marks")
	errNotInLegend   = errors.New("is not in the legend")
	errPieceInRegion = errors.New("is a piece, which a regions layer can't hold")
	errNotFurniture  = errors.New("which only a regions layer holds")
	errWallRow       = errors.New("hangs on the wall, so it stands in the furniture layer's first row")
	errRegionShape   = errors.New("is not one filled rectangle")
	errUndrawn       = errors.New("is in the legend and no grid draws it")
	errWeight        = errors.New("needs a weight from 1 to 9: <panel>:<weight>")
	errFrameTwice    = errors.New("twice")
	errFrameNoPanel  = errors.New("which is no panel")
	errFrameLeaves   = errors.New("@frame leaves out panel")
	errNeedFrame     = errors.New("need a @frame to share the floor")
)

// atLine is what is wrong with the line counted n from 0.
func atLine(n int, err error) error { return &LineError{Line: n + 1, Err: err} }

// panel is a panel being read, with the line of its @panel.
type panel struct {
	Panel
	line int
}

// grid is the grid whose rows are being read: layer of p, opened by the @layer
// on line.
type grid struct {
	p     *panel
	layer int
	line  int
}

// parser reads a layout file line by line, then checks what the lines name.
type parser struct {
	name    string
	file    File
	regions map[string]bool // the legend's regions so far, by name
	legends []int           // the line of each legend character, in File.Order's order
	seen    map[string]int  // the line of each directive given once
	walls   []int           // the line of each @wall
	panels  []*panel
	open    *panel // the panel @cols and @layer belong to; nil outside one
	grid    *grid  // the grid rows belong to; nil where none is open
	legend  bool   // legend lines belong to the @legend
}

// Parse reads a layout file's text. name is the file's name without its extension.
func Parse(name, src string) (*File, error) {
	if len(src) > maxFileSize {
		return nil, atLine(0, errTooBig)
	}
	if !utf8.ValidString(src) {
		return nil, atLine(invalidLine(src), errNotUTF8)
	}
	src = strings.TrimPrefix(src, "\ufeff") // a byte-order mark, as some editors write one
	p := &parser{name: name, file: File{Legend: map[rune]Meaning{}}, regions: map[string]bool{}, seen: map[string]int{}}
	for n, raw := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if err := p.line(n, raw); err != nil {
			return nil, err
		}
	}
	if err := p.endGrid(); err != nil {
		return nil, err
	}
	return p.finish()
}

// invalidLine is the line, counted from 0, of src's first byte that is no UTF-8.
func invalidLine(src string) int {
	n := 0
	for src != "" {
		r, size := utf8.DecodeRuneInString(src)
		if r == utf8.RuneError && size == 1 {
			break
		}
		if r == '\n' {
			n++
		}
		src = src[size:]
	}
	return n
}

// line reads line n. A blank line ends a grid that has rows, and is skipped
// anywhere else.
func (p *parser) line(n int, raw string) error {
	if p.legend && readsAsHashChar(raw) {
		return atLine(n, errHashChar)
	}
	content, _, _ := strings.Cut(raw, "#")
	if strings.TrimSpace(content) == "" {
		if p.grid != nil && len(p.grid.cells()) > 0 {
			return p.endGrid()
		}
		return nil
	}
	if strings.HasPrefix(content, "@") {
		if err := p.endGrid(); err != nil {
			return err
		}
		return p.directive(n, strings.TrimRight(content, " \t"))
	}
	switch {
	case p.grid != nil:
		return p.row(n, content)
	case p.legend:
		return p.legendLine(n, content)
	}
	return atLine(n, errStray)
}

// args is what is wrong with line n, whose directive is not given what it takes.
func args(n int, directive string) error {
	return atLine(n, fmt.Errorf("%s %w %s", directive, errArgs, usage[directive]))
}

// directive reads line n, a directive. Any but @cols and @layer closes the
// panel and the legend.
func (p *parser) directive(n int, line string) error {
	fields := strings.Fields(line)
	word, rest := fields[0], fields[1:]
	if slices.Contains(once, word) {
		if _, twice := p.seen[word]; twice {
			return atLine(n, fmt.Errorf("%s %w", word, errTwice))
		}
		p.seen[word] = n
	}
	if word != dirCols && word != dirLayer {
		p.open, p.legend = nil, false
	}
	switch word {
	case dirLayout:
		return p.layout(n, rest)
	case dirLegend:
		p.legend = true
		return none(n, word, rest)
	case dirLane:
		return one(n, word, rest, &p.file.Lane)
	case dirFallback:
		return one(n, word, rest, &p.file.Fallback)
	case dirWall:
		return p.wall(n, rest)
	case dirPanel:
		return p.panel(n, rest)
	case dirCols:
		return p.cols(n, strings.TrimSpace(strings.TrimPrefix(line, word)))
	case dirLayer:
		return p.layer(n, rest)
	case dirFrame:
		return p.frame(n, rest)
	}
	return atLine(n, fmt.Errorf("%w %q", errDirective, word))
}

// none checks that directive, on line n, is given nothing.
func none(n int, directive string, rest []string) error {
	if len(rest) != 0 {
		return args(n, directive)
	}
	return nil
}

// one sets to the one word directive, on line n, is given.
func one(n int, directive string, rest []string, to *string) error {
	if len(rest) != 1 {
		return args(n, directive)
	}
	*to = rest[0]
	return nil
}

// layout reads `@layout <name>`, the file's own name.
func (p *parser) layout(n int, rest []string) error {
	if len(rest) != 1 {
		return args(n, dirLayout)
	}
	name := rest[0]
	if !isName(name) {
		return atLine(n, fmt.Errorf("@layout %q %w", name, errLayoutName))
	}
	if name != p.name {
		return atLine(n, fmt.Errorf("@layout %q %w, %q", name, errNotFileName, p.name))
	}
	p.file.Name = name
	return nil
}

// isName reports whether s is a layout's name: lowercase letters, digits and '-'.
func isName(s string) bool {
	return s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
}

// number is s read as a whole number from lo to hi: digits only, no sign.
func number(s string, lo, hi int) (int, bool) {
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return 0, false
	}
	v, err := strconv.Atoi(s)
	return v, err == nil && v >= lo && v <= hi
}

// wall reads `@wall <region> <side> [door <percent>]`.
func (p *parser) wall(n int, rest []string) error {
	if len(rest) < 2 {
		return args(n, dirWall)
	}
	side, ok := facings[rest[1]]
	if !ok {
		return atLine(n, fmt.Errorf("@wall side %q %w", rest[1], errSide))
	}
	w := Wall{Region: rest[0], Side: side}
	if door := rest[2:]; len(door) > 0 {
		if door[0] != "door" {
			return args(n, dirWall)
		}
		if len(door) != 2 {
			return atLine(n, errDoor)
		}
		if w.Door, w.HasDoor = number(door[1], 0, 100); !w.HasDoor {
			return atLine(n, errDoor)
		}
	}
	p.file.Walls = append(p.file.Walls, w)
	p.walls = append(p.walls, n)
	return nil
}

// panel reads `@panel <name>`, which opens a panel.
func (p *parser) panel(n int, rest []string) error {
	if len(rest) != 1 {
		return args(n, dirPanel)
	}
	for _, o := range p.panels {
		if o.Name == rest[0] {
			return atLine(n, fmt.Errorf("%w %q", errPanelTwice, rest[0]))
		}
	}
	p.open = &panel{Name: rest[0], line: n}
	p.panels = append(p.panels, p.open)
	return nil
}

// markOf is the mark r writes: '=' fixed, '1' to '9' a stretch of that
// weight, 't' a tile.
func markOf(r rune) (Mark, bool) {
	switch {
	case r == '=':
		return Mark{Kind: Fixed}, true
	case r == 't':
		return Mark{Kind: Tile}, true
	case r >= '1' && r <= '9':
		return Mark{Kind: Stretch, Weight: int(r - '0')}, true
	}
	return Mark{}, false
}

// hasStretch reports whether an axis has a stretch mark.
func hasStretch(marks []Mark) bool {
	return slices.ContainsFunc(marks, func(m Mark) bool { return m.Kind == Stretch })
}

// cols reads the open panel's `@cols <marks>`.
func (p *parser) cols(n int, written string) error {
	switch {
	case p.open == nil:
		return atLine(n, fmt.Errorf("@cols %w", errOutsidePanel))
	case p.open.Cols != nil:
		return atLine(n, errColsTwice)
	case written == "":
		return args(n, dirCols)
	}
	marks := make([]Mark, 0, len(written))
	for _, r := range written {
		m, ok := markOf(r)
		if !ok {
			return atLine(n, fmt.Errorf("mark %q %w", r, errMark))
		}
		marks = append(marks, m)
	}
	if !hasStretch(marks) {
		return atLine(n, fmt.Errorf("the columns %w", errNoStretch))
	}
	p.open.Cols = marks
	return nil
}

// layer reads `@layer regions|furniture`, which opens a grid in the open
// panel, once it has its @cols.
func (p *parser) layer(n int, rest []string) error {
	if p.open == nil {
		return atLine(n, fmt.Errorf("@layer %w", errOutsidePanel))
	}
	if len(rest) != 1 || (rest[0] != layerRegions && rest[0] != layerFurniture) {
		return args(n, dirLayer)
	}
	if p.open.Cols == nil {
		return atLine(p.open.line, fmt.Errorf("panel %s %w", p.open.Name, errNoCols))
	}
	p.open.Layers = append(p.open.Layers, Grid{Furniture: rest[0] == layerFurniture})
	p.grid = &grid{p: p.open, layer: len(p.open.Layers) - 1, line: n}
	return nil
}

// frame reads `@frame columns|rows <panel>:<weight> ...`. That each panel
// it names exists, and that it names them all, is checked once all are read.
func (p *parser) frame(n int, rest []string) error {
	if len(rest) < 2 || (rest[0] != "columns" && rest[0] != "rows") {
		return args(n, dirFrame)
	}
	f := Frame{Rows: rest[0] == "rows"}
	for _, w := range rest[1:] {
		i := strings.LastIndexByte(w, ':')
		if i <= 0 || len(w)-i != 2 || w[i+1] < '1' || w[i+1] > '9' {
			return atLine(n, fmt.Errorf("@frame panel %q %w", w, errWeight))
		}
		name := w[:i]
		if slices.Contains(f.Panels, name) {
			return atLine(n, fmt.Errorf("@frame names %q %w", name, errFrameTwice))
		}
		f.Panels = append(f.Panels, name)
		f.Weights = append(f.Weights, int(w[i+1]-'0'))
	}
	p.file.Frame = f
	return nil
}

// cells is the open grid's rows so far.
func (g *grid) cells() [][]rune { return g.p.Layers[g.layer].Cells }

// row reads line n, a row of the open grid: its mark, spaces, then its cells.
// The panel's first grid gives its row marks; every other carries the same.
func (p *parser) row(n int, content string) error {
	if strings.ContainsRune(content, '\t') {
		return atLine(n, errTab)
	}
	content = strings.TrimRight(content, " ")
	pn, g := p.grid.p, &p.grid.p.Layers[p.grid.layer]
	r, size := utf8.DecodeRuneInString(content)
	m, ok := markOf(r)
	if !ok {
		return atLine(n, fmt.Errorf("row mark %q %w", r, errMark))
	}
	rest := content[size:]
	cells := strings.TrimLeft(rest, " ")
	if rest != "" && len(cells) == len(rest) {
		return atLine(n, errRowShape)
	}
	at := len(g.Cells)
	if at == 0 {
		g.Line = n + 1
	}
	switch {
	case p.grid.layer == 0:
		pn.Rows = append(pn.Rows, m)
	case at >= len(pn.Rows):
		return rowCount(g, at+1, len(pn.Rows))
	case pn.Rows[at] != m:
		return atLine(n, fmt.Errorf("row mark %q is not %q: %w", r, markRune(pn.Rows[at]), errRowMarks))
	}
	row := []rune(cells)
	if len(row) != len(pn.Cols) {
		return atLine(n, fmt.Errorf("%d cells, not the %d @cols gives: %w", len(row), len(pn.Cols), errCellCount))
	}
	g.Cells = append(g.Cells, row)
	return nil
}

// markRune is the character that writes m.
func markRune(m Mark) rune {
	switch m.Kind {
	case Stretch:
		return '0' + rune(m.Weight) //nolint:gosec // a weight is 1..9
	case Tile:
		return 't'
	case Fixed:
	}
	return '='
}

// endGrid closes the open grid, if any: it has rows, as many as the panel's
// first grid, and the first grid's rows have a stretch mark.
func (p *parser) endGrid() error {
	og := p.grid
	if og == nil {
		return nil
	}
	p.grid = nil
	pn, g := og.p, &og.p.Layers[og.layer]
	switch {
	case len(g.Cells) == 0:
		return atLine(og.line, fmt.Errorf("@layer %s %w", layerName(*g), errNoRows))
	case og.layer == 0 && !hasStretch(pn.Rows):
		return &LineError{Line: g.Line, Err: fmt.Errorf("the rows %w", errNoStretch)}
	case len(g.Cells) != len(pn.Rows):
		return rowCount(g, len(g.Cells), len(pn.Rows))
	}
	return nil
}

// rowCount is what is wrong with g, n rows long where the panel's first grid
// is want: named on its first row.
func rowCount(g *Grid, n, want int) error {
	return &LineError{Line: g.Line, Err: fmt.Errorf("%d rows, not the %d of the panel's first grid: %w", n, want, errRowCount)}
}

// layerName is the word that opens a layer like g.
func layerName(g Grid) string {
	if g.Furniture {
		return layerFurniture
	}
	return layerRegions
}

// readsAsHashChar reports whether raw, a line of an open legend, reads as a
// legend line for '#': '#' first, whitespace, then a word a meaning starts
// with or a catalog entry's name. Any other line starting '#' is a comment.
func readsAsHashChar(raw string) bool {
	s, ok := strings.CutPrefix(strings.TrimLeftFunc(raw, unicode.IsSpace), "#")
	words := strings.Fields(s)
	if r, _ := utf8.DecodeRuneInString(s); !ok || !unicode.IsSpace(r) || len(words) == 0 {
		return false
	}
	return slices.Contains(meaningWords, words[0]) || art.BundledFurniture()[words[0]] != nil
}

// isLegendChar reports whether r can stand for something in the legend: any
// printable character but a space, '#' (a comment) and '@' (a directive).
func isLegendChar(r rune) bool {
	return r != '#' && r != '@' && !unicode.IsSpace(r) && unicode.IsPrint(r)
}

// legendLine reads line n, a legend line: indented, its character, spaces,
// then its meaning.
func (p *parser) legendLine(n int, content string) error {
	s := strings.TrimLeft(content, " \t")
	c, size := utf8.DecodeRuneInString(s)
	if !isLegendChar(c) {
		return atLine(n, fmt.Errorf("%q: %w", c, errLegendChar))
	}
	rest := s[size:]
	words := strings.Fields(rest)
	if sp, _ := utf8.DecodeRuneInString(rest); !unicode.IsSpace(sp) || len(words) == 0 {
		return atLine(n, errLegendLine)
	}
	if _, twice := p.file.Legend[c]; twice {
		return atLine(n, fmt.Errorf("%q %w", c, errCharTwice))
	}
	m, err := meaningOf(words)
	if err != nil {
		return atLine(n, err)
	}
	if m.Kind == Region {
		if p.regions[m.Region] {
			return atLine(n, fmt.Errorf("%w %q", errRegionTwice, m.Region))
		}
		p.regions[m.Region] = true
	}
	p.file.Legend[c] = m
	p.file.Order = append(p.file.Order, c)
	p.legends = append(p.legends, n)
	return nil
}

// meaningOf is what a legend line's words, after its character, mean.
func meaningOf(words []string) (Meaning, error) {
	switch words[0] {
	case wordFloor, wordBlocked:
		if len(words) != 1 {
			return Meaning{}, errLegendLine
		}
		if words[0] == wordBlocked {
			return Meaning{Kind: Blocked}, nil
		}
		return Meaning{Kind: Floor}, nil
	case wordRegion:
		return regionOf(words[1:])
	case wordFinish:
		return finishOf(words[1:])
	}
	return pieceOf(words)
}

// regionOf reads `<name> [gather] [wander <share>]`.
func regionOf(words []string) (Meaning, error) {
	if len(words) == 0 {
		return Meaning{}, errRegionWords
	}
	m := Meaning{Kind: Region, Region: words[0]}
	for i := 1; i < len(words); i++ {
		switch {
		case words[i] == "gather" && !m.Gather:
			m.Gather = true
		case words[i] == "wander" && m.Wander == 0:
			if i+1 == len(words) {
				return Meaning{}, errShare
			}
			i++
			share, ok := number(words[i], 1, 1000)
			if !ok {
				return Meaning{}, errShare
			}
			m.Wander = share
		default:
			return Meaning{}, errRegionWords
		}
	}
	return m, nil
}

// finishOf reads `<entry>`, an entry with the area trait.
func finishOf(words []string) (Meaning, error) {
	if len(words) != 1 {
		return Meaning{}, errFinishWords
	}
	e := art.BundledFurniture()[words[0]]
	if e == nil {
		return Meaning{}, fmt.Errorf("%w %q", errNoEntry, words[0])
	}
	if !e.Has(art.TraitArea) {
		return Meaning{}, fmt.Errorf("finish %s %w", e.Name, errNotArea)
	}
	return Meaning{Kind: Finish, Entry: e}, nil
}

// pieceOf reads `<entry> [north|south|east|west] [optional <rank>] [wall]`,
// a piece the floor can place, facing South where no facing is given.
func pieceOf(words []string) (Meaning, error) {
	e := art.BundledFurniture()[words[0]]
	if e == nil {
		return Meaning{}, fmt.Errorf("%w %q", errNoEntry, words[0])
	}
	m := Meaning{Kind: Piece, Entry: e, Facing: art.South, Desk: e.Has(art.TraitDesk)}
	faced := false
	for i := 1; i < len(words); i++ {
		w := words[i]
		facing, isFacing := facings[w]
		switch {
		case isFacing && !faced:
			m.Facing, faced = facing, true
		case w == "optional" && m.Optional == 0:
			if i+1 == len(words) {
				return Meaning{}, errRank
			}
			i++
			rank, ok := number(words[i], 1, 9)
			if !ok {
				return Meaning{}, errRank
			}
			m.Optional = rank
		case w == "wall" && !m.OnWall:
			m.OnWall = true
		case isFacing || w == "optional" || w == "wall":
			return Meaning{}, errPieceWords
		default:
			return Meaning{}, fmt.Errorf("%q %w", w, errFacing)
		}
	}
	return m, pieceFault(m)
}

// pieceFault is why the floor could never place m, a piece, wherever it stood:
// a desk facing east or west, or hung on the wall or optional; an area, which
// placed as a piece has no box to draw over and shows nothing; a seat placed
// apart from its body; decor facing a way it has no art for; a stop or a body
// on the wall, its rests above the floor. Floor.Check refuses each but the
// area, which it lets stand as nothing.
func pieceFault(m Meaning) error {
	if m.Desk {
		return deskFault(m)
	}
	e := m.Entry
	dwells := e.DwellMS != [2]int{}
	rests := dwells || len(e.Seats) > 0 // a stop or a body
	switch {
	case e.Has(art.TraitArea):
		return fmt.Errorf("%s %w", e.Name, errAreaPiece)
	case dwells && len(e.Seats) == 0 && !e.HasPiece && e.Painter == "":
		return fmt.Errorf("%s %w", e.Name, errBareSeat)
	case !rests && m.Facing != art.South && (m.Facing != art.North || !e.Has(art.TraitFlipBack)):
		return fmt.Errorf("%s %w", e.Name, errDecorFacing)
	case rests && m.OnWall:
		return fmt.Errorf("%s %w", e.Name, errWallStop)
	}
	return nil
}

// deskFault is why the floor could never seat m, a desk: it faces east or
// west, or hangs on the wall, or may drop.
func deskFault(m Meaning) error {
	switch {
	case m.Facing != art.North && m.Facing != art.South:
		return errDeskFacing
	case m.OnWall || m.Optional != 0:
		return errDeskMarks
	}
	return nil
}

// finish checks what the lines name, now that all are read, and gives the
// file. A fault of the whole file is named on its @layout line.
func (p *parser) finish() (*File, error) {
	whole, ok := p.seen[dirLayout]
	if !ok {
		return nil, atLine(0, errNoLayout)
	}
	if err := p.checkLegendNames(whole); err != nil {
		return nil, err
	}
	if len(p.panels) == 0 {
		return nil, atLine(whole, errNoPanel)
	}
	for _, pn := range p.panels {
		if err := p.checkPanel(pn); err != nil {
			return nil, err
		}
		p.file.Panels = append(p.file.Panels, pn.Panel)
	}
	if err := p.checkFrame(whole); err != nil {
		return nil, err
	}
	if err := p.checkDrawn(); err != nil {
		return nil, err
	}
	f := p.file
	return &f, nil
}

// checkDrawn finds a legend character no grid draws: a piece, a region or a
// finish the file names and never places. Floor and blocked floor are the
// format's own, and a file need not use them.
func (p *parser) checkDrawn() error {
	drawn := map[rune]bool{}
	for _, pn := range p.panels {
		for _, g := range pn.Layers {
			for _, row := range g.Cells {
				for col, c := range row {
					if col == 0 || c != row[col-1] {
						drawn[c] = true
					}
				}
			}
		}
	}
	for i, c := range p.file.Order {
		if k := p.file.Legend[c].Kind; k != Floor && k != Blocked && !drawn[c] {
			return atLine(p.legends[i], fmt.Errorf("%q %w", c, errUndrawn))
		}
	}
	return nil
}

// checkLegendNames finds a missing @lane, and a @lane or @wall naming no
// region of the legend.
func (p *parser) checkLegendNames(whole int) error {
	n, ok := p.seen[dirLane]
	if !ok {
		return atLine(whole, errNoLane)
	}
	if !p.regions[p.file.Lane] {
		return atLine(n, fmt.Errorf("@lane %q %w", p.file.Lane, errNoRegion))
	}
	for i, w := range p.file.Walls {
		if !p.regions[w.Region] {
			return atLine(p.walls[i], fmt.Errorf("@wall %q %w", w.Region, errNoRegion))
		}
	}
	return nil
}

// checkPanel finds what is wrong with pn as a whole: no @cols, no regions or
// no furniture layer, a cell its layer can't hold, a region that is not one
// filled rectangle.
func (p *parser) checkPanel(pn *panel) error {
	if pn.Cols == nil {
		return atLine(pn.line, fmt.Errorf("panel %s %w", pn.Name, errNoCols))
	}
	if !slices.ContainsFunc(pn.Layers, func(g Grid) bool { return !g.Furniture }) {
		return atLine(pn.line, fmt.Errorf("panel %s %w", pn.Name, errNoRegions))
	}
	if !slices.ContainsFunc(pn.Layers, func(g Grid) bool { return g.Furniture }) {
		return atLine(pn.line, fmt.Errorf("panel %s %w", pn.Name, errNoFurniture))
	}
	for _, g := range pn.Layers {
		for r, row := range g.Cells {
			for col, c := range row {
				if err := p.cellFault(g.Furniture, r, c); err != nil {
					return &LineError{Line: g.Line + r, Err: fmt.Errorf("%q at column %d %w", c, col, err)}
				}
			}
		}
	}
	return p.checkRegions(pn)
}

// cellFault is what is wrong with c in row r of a layer: not in the legend, a
// piece in a regions layer, anything but floor and pieces in a furniture layer,
// a wall piece below the first row.
func (p *parser) cellFault(furniture bool, r int, c rune) error {
	m, ok := p.file.Legend[c]
	switch {
	case !ok:
		return errNotInLegend
	case !furniture && m.Kind == Piece:
		return errPieceInRegion
	case furniture && m.Kind != Piece && m.Kind != Floor:
		return fmt.Errorf("is %s, %w", kindNames[m.Kind], errNotFurniture)
	case m.OnWall && r > 0:
		return errWallRow
	}
	return nil
}

// box is the cells a region spans in one panel, and the line of the first
// grid it is drawn in.
type box struct {
	top, left, bottom, right int // inclusive
	line                     int
}

// checkRegions finds a region or a finish whose cells in pn's regions layers,
// together, are not one filled rectangle. They are looked at in the order
// they are first drawn.
func (p *parser) checkRegions(pn *panel) error {
	var order []rune
	boxes := map[rune]*box{}
	for _, g := range pn.Layers {
		if g.Furniture {
			continue
		}
		for r, row := range g.Cells {
			for col, c := range row {
				if k := p.file.Legend[c].Kind; k != Region && k != Finish {
					continue
				}
				b := boxes[c]
				if b == nil {
					b = &box{top: r, left: col, bottom: r, right: col, line: g.Line}
					boxes[c] = b
					order = append(order, c)
				}
				b.top, b.left, b.bottom, b.right = min(b.top, r), min(b.left, col), max(b.bottom, r), max(b.right, col)
			}
		}
	}
	for _, c := range order {
		b := boxes[c]
		if at, holed := hole(pn, c, b); holed {
			return &LineError{Line: b.line, Err: fmt.Errorf("%s in panel %s %w: column %d, row %d is not it",
				p.boxName(c), pn.Name, errRegionShape, at.col, at.row)}
		}
	}
	return nil
}

// boxName names c, a region's or a finish's character: region "lounge", or
// finish 'r' (runner).
func (p *parser) boxName(c rune) string {
	m := p.file.Legend[c]
	if m.Kind == Region {
		return fmt.Sprintf("region %q", m.Region)
	}
	return fmt.Sprintf("finish %q (%s)", c, m.Entry.Name)
}

// cell is a cell of a grid.
type cell struct{ row, col int }

// hole is the first cell of b that no regions layer of pn draws as c.
func hole(pn *panel, c rune, b *box) (cell, bool) {
	for r := b.top; r <= b.bottom; r++ {
		for k := b.left; k <= b.right; k++ {
			if !slices.ContainsFunc(pn.Layers, func(g Grid) bool { return !g.Furniture && g.Cells[r][k] == c }) {
				return cell{r, k}, true
			}
		}
	}
	return cell{}, false
}

// checkFrame finds a @frame naming a panel the file lacks or leaving one out,
// and a file of several panels with no @frame. A file of one panel with none
// gets one: that panel, weight 1.
func (p *parser) checkFrame(whole int) error {
	n, ok := p.seen[dirFrame]
	if !ok {
		if len(p.panels) > 1 {
			return atLine(whole, fmt.Errorf("%d panels %w", len(p.panels), errNeedFrame))
		}
		p.file.Frame = Frame{Panels: []string{p.panels[0].Name}, Weights: []int{1}}
		return nil
	}
	for _, name := range p.file.Frame.Panels {
		if !slices.ContainsFunc(p.panels, func(pn *panel) bool { return pn.Name == name }) {
			return atLine(n, fmt.Errorf("@frame names %q, %w", name, errFrameNoPanel))
		}
	}
	for _, pn := range p.panels {
		if !slices.Contains(p.file.Frame.Panels, pn.Name) {
			return atLine(n, fmt.Errorf("%w %q", errFrameLeaves, pn.Name))
		}
	}
	return nil
}
