package blueprint

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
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
	dirDesks    = "@desks"
	dirApron    = "@apron"
	dirPlace    = "@place"
	dirExact    = "@exact"
	dirPieces   = "@pieces"
)

// once is the directives a file gives once at most.
var once = []string{dirLayout, dirLane, dirFallback, dirFrame, dirLegend, dirDesks, dirApron, dirPieces}

// inPanel is the directives that belong to the open panel and leave it open.
var inPanel = []string{dirCols, dirLayer, dirPlace}

// usage is what each directive takes after its name.
var usage = map[string]string{
	dirLayout:   "one name",
	dirLegend:   "nothing",
	dirLane:     "one region, and maybe its share of the floor's height, <n>%",
	dirFallback: "one layout's name",
	dirWall:     "a region, a side and maybe door <percent>",
	dirPanel:    "one name",
	dirCols:     "its marks",
	dirLayer:    "regions or furniture",
	dirFrame:    "columns or rows, then <panel>:<weight> or <panel>:<percent>% for each panel",
	dirDesks:    "drawn, written or pods",
	dirApron:    "nothing",
	dirPlace:    "a legend character, a column and a row",
	dirExact:    "a floor box's <w>x<h> and a layout's name",
	dirPieces:   piecesNumbered,
}

// The ways @desks numbers the desks: by where they stand, as the furniture is
// written, or tile copy by tile copy.
const (
	desksDrawn   = "drawn"
	desksWritten = "written"
	desksPods    = "pods"
)

// deskOrders is each @desks word's order.
var deskOrders = map[string]DeskOrder{desksDrawn: DesksDrawn, desksWritten: DesksWritten, desksPods: DesksByPod}

// apronOf is how many rows of carpet apron lie between the wall band and the
// floor's first row in the room of pack: a file parsed against it with @apron
// draws them first.
func apronOf(pack *art.Pack) int { return pack.Room().WallBandToTopMargin }

// apronRows is apronOf f's pack, the one Parse read it against; none for a file
// with no pack, which Parse never makes.
func (f *File) apronRows() int {
	if f.pack == nil {
		return 0
	}
	return apronOf(f.pack)
}

// The words a piece's or a finish's meaning may add.
const (
	wordOptional  = "optional"
	wordWall      = "wall"
	wordBand      = "band"
	wordSortSouth = "sort-south"
	wordSorted    = "sorted"
	wordFrom      = "from"
	wordUntil     = "until"
)

// piecesNumbered is the word of `@pieces numbered`.
const piecesNumbered = "numbered"

// pieceWordsUsage is the words a piece's meaning may give after its entry.
const pieceWordsUsage = "a facing (north, south, east or west), optional <rank>, wall, band, sort-south, from <w>x<h> or until <w>x<h>"

// pieceUsage is what a piece's meaning in the legend is.
const pieceUsage = "<entry> [north|south|east|west] [optional <rank>] [wall] [band] [sort-south] [from <w>x<h>] [until <w>x<h>]"

// maxLead is the most rows north of its top row a sorted finish sorts at.
const maxLead = 99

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

// kindNames names each meaning that is no piece, for the errors of a furniture
// layer or a @place that holds one.
var kindNames = map[MeaningKind]string{Floor: "floor", Blocked: "blocked floor", Region: "a region", Finish: "a finish"}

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
	errNoPack        = errors.New("no pack: a layout's pieces are the entries of a pack's catalog")
	errFacing        = errors.New("is not " + pieceWordsUsage)
	errPieceWords    = errors.New("a piece is " + pieceUsage + ", each once")
	errFrom          = fmt.Errorf("from takes <w>x<h>, each from 0 to %d", maxSide)
	errRank          = errors.New("optional takes a rank from 1 to 9")
	errRegionWords   = errors.New("a region is region <name> [gather] [wander <share>]")
	errControl       = errors.New("holds a control character")
	errShare         = errors.New("wander takes a share from 1 to 1000")
	errFinishWords   = errors.New("a finish is finish <entry> [sorted [<lead>]] [from <w>x<h>] [until <w>x<h>], each once")
	errLead          = fmt.Errorf("sorted takes a lead from 0 to %d", maxLead)
	errNotArea       = errors.New("has no area trait")
	errRegionTwice   = errors.New("two regions are called")
	errDeskFacing    = errors.New("a desk faces north or south")
	errDeskMarks     = errors.New("a desk is not wall, band, optional or sort-south")
	errDeskFrom      = errors.New("a desk takes no from or until: a desk is there where its tile is")
	errUntil         = fmt.Errorf("until takes <w>x<h>, each from 0 to %d", maxSide)
	errUntilNever    = errors.New("until 0x0 is never: every floor is at least that")
	errNeverPlaced   = errors.New("so it is never placed")
	errBareSeat      = errors.New("is a seat, placed through its body")
	errAreaPiece     = errors.New("is an area, drawn over a box, so the legend gives it as finish <entry>")
	errDecorFacing   = errors.New("faces south, or north too where its entry has flip_back: it has no seats and no dwell")
	errWallStop      = errors.New("is a stop or has seats, so it can't hang on the wall: its rests would be above the floor")
	errBandStop      = errors.New("is a stop or has seats, so it can't hang on the band: agents rest on the floor")
	errBandWall      = errors.New("hangs on the wall or on the band, not both")
	errSortSouth     = errors.New("sorts south of its sitters, and nobody sits on it")
	errNoLane        = errors.New("the file has no @lane")
	errNoRegion      = errors.New("names no region")
	errSide          = errors.New("is not north, south, east or west")
	errDesksWord     = errors.New("is not drawn, written or pods")
	errNoPods        = errors.New("@desks pods numbers the desks tile copy by tile copy, and no panel has a tile")
	errDoor          = errors.New("door takes a percent from 0 to 100")
	errNoPanel       = errors.New("the file has no @panel")
	errPanelTwice    = errors.New("two panels are called")
	errColsTwice     = errors.New("@cols comes once a panel")
	errNoCols        = errors.New("has no @cols before its layers")
	errNoRegions     = errors.New("has no regions layer")
	errNoFurniture   = errors.New("has no furniture layer and no @place")
	errNoRows        = errors.New("has no rows")
	errMark          = errors.New("is not '=', '1'-'9', 't' or 'T'")
	errCutAtEnd      = errors.New("ends its tile, where a copy cut after it is a whole one: a cut stands inside a tile run")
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
	errBandRow       = errors.New("hangs on the band, so it stands in the furniture layer's first row")
	errPlaceKind     = errors.New("@place places a piece or a desk")
	errPlaceCell     = errors.New("is outside the panel's")
	errApronShort    = errors.New("needs more than the apron's") // rows, counted where it is said
	errApronMarks    = errors.New("are the apron's, fixed")      // what the apron's first rows, counted, are
	errRegionShape   = errors.New("is not one filled rectangle")
	errUndrawn       = errors.New("is in the legend and no grid draws it")
	errWeight        = errors.New("needs a weight from 1 to 9: <panel>:<weight>")
	errPercent       = errors.New("needs a percent from 1 to 99: <panel>:<n>%")
	errPercentSum    = errors.New("which leaves the panels with a weight no room: keep them under 100 together")
	errNoWeighted    = errors.New("@frame gives every panel a percent: one at least has a weight, to take what the percents leave")
	errExactSize     = fmt.Errorf("@exact's floor box is <w>x<h>, each from 1 to %d", maxSide)
	errExactTwice    = errors.New("one floor box has one drawing")
	errLaneShare     = errors.New("@lane's share is a percent from 1 to 99: @lane <region> <n>%")
	errLaneStacked   = errors.New("@lane's share grows the lane in panels side by side, and @frame stacks them")
	errLaneRow       = errors.New("draws the lane, so with @lane's share it is fixed")
	errPiecesWord    = errors.New("is not " + piecesNumbered)
	errNumber        = fmt.Errorf("@place's number is from 1 to %d", maxPlaced)
	errNumberNeeds   = errors.New("@place's number needs @pieces numbered")
	errNumberMissing = errors.New("with @pieces numbered, a piece's @place line carries its number")
	errDeskNumber    = errors.New("a desk's @place line takes no number: @desks numbers the desks")
	errNumberTwice   = errors.New("is given twice")
	errFrameTwice    = errors.New("twice")
	errFrameNoPanel  = errors.New("which is no panel")
	errFrameLeaves   = errors.New("@frame leaves out panel")
	errNeedFrame     = errors.New("need a @frame to share the floor")
)

// lackError is a legend line's entry that the catalog of the pack the file is
// parsed against lacks: a piece of another theme's, or a name no catalog has.
type lackError struct{ entry string }

func (e *lackError) Error() string { return fmt.Sprintf("%v %q", errNoEntry, e.entry) }
func (e *lackError) Unwrap() error { return errNoEntry }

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
	pack    *art.Pack // whose catalog the legend's entries are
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
// The legend's pieces and finishes are entries of pack's catalog, and an entry it
// lacks is an error of its line.
func Parse(name string, src []byte, pack *art.Pack) (*File, error) {
	if pack == nil {
		return nil, errNoPack
	}
	return parse(name, string(src), pack)
}

// parse is Parse of src, read as text, against pack, which is not nil.
func parse(name, src string, pack *art.Pack) (*File, error) {
	if len(src) > maxFileSize {
		return nil, atLine(0, errTooBig)
	}
	if !utf8.ValidString(src) {
		return nil, atLine(invalidLine(src), errNotUTF8)
	}
	src = strings.TrimPrefix(src, "\ufeff") // a byte-order mark, as some editors write one
	p := &parser{
		name: name, pack: pack, file: File{Legend: map[rune]Meaning{}, pack: pack},
		regions: map[string]bool{}, seen: map[string]int{},
	}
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
	if p.legend && readsAsHashChar(p.pack, raw) {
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

// readers is the directives read from their line's number and words alone,
// each by its method.
var readers = map[string]func(p *parser, n int, rest []string) error{
	dirLayout: (*parser).layout,
	dirWall:   (*parser).wall,
	dirPanel:  (*parser).panel,
	dirLayer:  (*parser).layer,
	dirFrame:  (*parser).frame,
	dirDesks:  (*parser).desks,
	dirPlace:  (*parser).place,
	dirExact:  (*parser).exact,
	dirLane:   (*parser).lane,
	dirPieces: (*parser).pieces,
}

// directive reads line n, a directive. Any but @cols, @layer and @place closes
// the panel, and any closes the legend.
func (p *parser) directive(n int, line string) error {
	fields := strings.Fields(line)
	word, rest := fields[0], fields[1:]
	if err := p.onlyOnce(n, word); err != nil {
		return err
	}
	if !slices.Contains(inPanel, word) {
		p.open, p.legend = nil, false
	}
	if read, ok := readers[word]; ok {
		return read(p, n, rest)
	}
	switch word {
	case dirLegend:
		p.legend = true
		return none(n, word, rest)
	case dirFallback:
		return one(n, word, rest, &p.file.Fallback)
	case dirCols:
		return p.cols(n, strings.TrimSpace(strings.TrimPrefix(line, word)))
	case dirApron:
		p.file.Apron = true
		return none(n, word, rest)
	}
	return atLine(n, fmt.Errorf("%w %q", errDirective, word))
}

// onlyOnce records that word, a directive given once at most, is on line n, or
// says it is given twice.
func (p *parser) onlyOnce(n int, word string) error {
	if !slices.Contains(once, word) {
		return nil
	}
	if _, twice := p.seen[word]; twice {
		return atLine(n, fmt.Errorf("%s %w", word, errTwice))
	}
	p.seen[word] = n
	return nil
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
// weight, 't' a tile, 'T' a tile's cut.
func markOf(r rune) (Mark, bool) {
	switch {
	case r == '=':
		return Mark{Kind: Fixed}, true
	case r == 't':
		return Mark{Kind: Tile}, true
	case r == 'T':
		return Mark{Kind: Tile, Cut: true}, true
	case r >= '1' && r <= '9':
		return Mark{Kind: Stretch, Weight: int(r - '0')}, true
	}
	return Mark{}, false
}

// hasStretch reports whether an axis has a stretch mark.
func hasStretch(marks []Mark) bool {
	return slices.ContainsFunc(marks, func(m Mark) bool { return m.Kind == Stretch })
}

// misplacedCut is the index of a cut that ends a tile run holding a 't', where
// a copy cut after it would be a whole copy; -1 where none does. A run of cuts
// alone is a plain tile.
func misplacedCut(marks []Mark) int {
	for i := 0; i < len(marks); i++ {
		if marks[i].Kind != Tile {
			continue
		}
		plain := false
		for ; i < len(marks) && marks[i].Kind == Tile; i++ {
			plain = plain || !marks[i].Cut
		}
		if plain && marks[i-1].Cut {
			return i - 1
		}
	}
	return -1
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
	if i := misplacedCut(marks); i >= 0 {
		return atLine(n, fmt.Errorf("mark 'T' at column %d %w", i, errCutAtEnd))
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

// desks reads `@desks drawn|written|pods`, how the desks are numbered. That
// a file numbering them pods has a tile is checked once all is read.
func (p *parser) desks(n int, rest []string) error {
	if len(rest) != 1 {
		return args(n, dirDesks)
	}
	order, ok := deskOrders[rest[0]]
	if !ok {
		return atLine(n, fmt.Errorf("@desks %q %w", rest[0], errDesksWord))
	}
	p.file.Desks = order
	return nil
}

// sizeOf is s read as <w>x<h>, each a whole number from lo to hi.
func sizeOf(s string, lo, hi int) (layout.Size, bool) {
	ws, hs, ok := strings.Cut(s, "x")
	w, okW := number(ws, lo, hi)
	h, okH := number(hs, lo, hi)
	return layout.Size{W: w, H: h}, ok && okW && okH
}

// exact reads `@exact <w>x<h> <layout>`, a drawing for the pane whose floor
// box is w by h. That the layout exists, and can be one, is checked when the
// layouts are loaded together.
func (p *parser) exact(n int, rest []string) error {
	if len(rest) != 2 {
		return args(n, dirExact)
	}
	size, ok := sizeOf(rest[0], 1, maxSide)
	if !ok {
		return atLine(n, fmt.Errorf("%q: %w", rest[0], errExactSize))
	}
	if !isName(rest[1]) {
		return atLine(n, fmt.Errorf("@exact %q %w", rest[1], errLayoutName))
	}
	if slices.ContainsFunc(p.file.Exacts, func(e Exact) bool { return e.Size == size }) {
		return atLine(n, fmt.Errorf("two @exact lines name %dx%d: %w", size.W, size.H, errExactTwice))
	}
	p.file.Exacts = append(p.file.Exacts, Exact{Size: size, Layout: rest[1], Line: n + 1})
	return nil
}

// place reads `@place <char> <col> <row>`, a piece or a desk placed in the open
// panel, once it has its @cols. What the character means, and that the cell
// is in the panel, is checked once the panel's rows are read.
func (p *parser) place(n int, rest []string) error {
	if p.open == nil {
		return atLine(n, fmt.Errorf("@place %w", errOutsidePanel))
	}
	if p.open.Cols == nil {
		return atLine(p.open.line, fmt.Errorf("panel %s %w", p.open.Name, errNoCols))
	}
	if (len(rest) != 3 && len(rest) != 4) || utf8.RuneCountInString(rest[0]) != 1 {
		return args(n, dirPlace)
	}
	col, okCol := number(rest[1], 0, maxSide)
	row, okRow := number(rest[2], 0, maxSide)
	if !okCol || !okRow {
		return args(n, dirPlace)
	}
	c, _ := utf8.DecodeRuneInString(rest[0])
	pl := Place{Char: c, Col: col, Row: row, After: len(p.open.Layers), Line: n + 1}
	if len(rest) == 4 {
		var ok bool
		if pl.Number, ok = number(rest[3], 1, maxPlaced); !ok {
			return atLine(n, errNumber)
		}
	}
	p.open.Places = append(p.open.Places, pl)
	return nil
}

// lane reads `@lane <region> [<n>%]`: the lane, and its height as a share of
// the floor's. That the region exists, and that the lane can grow, is checked
// once all is read.
func (p *parser) lane(n int, rest []string) error {
	if len(rest) != 1 && len(rest) != 2 {
		return args(n, dirLane)
	}
	p.file.Lane = rest[0]
	if len(rest) == 2 {
		digits, isPercent := strings.CutSuffix(rest[1], "%")
		share, ok := number(digits, 1, 99)
		if !isPercent || !ok {
			return atLine(n, errLaneShare)
		}
		p.file.LaneShare = share
	}
	return nil
}

// pieces reads `@pieces numbered`. That the @place lines are numbered as it
// says is checked once all is read.
func (p *parser) pieces(n int, rest []string) error {
	if len(rest) != 1 {
		return args(n, dirPieces)
	}
	if rest[0] != piecesNumbered {
		return atLine(n, fmt.Errorf("@pieces %q %w", rest[0], errPiecesWord))
	}
	p.file.PiecesNumbered = true
	return nil
}

// frame reads `@frame columns|rows <panel>:<weight>|<panel>:<percent>% ...`:
// the percents under 100 together, and a panel at least with a weight. That
// each panel it names exists, and that it names them all, is checked once all
// are read.
func (p *parser) frame(n int, rest []string) error {
	if len(rest) < 2 || (rest[0] != "columns" && rest[0] != "rows") {
		return args(n, dirFrame)
	}
	f := Frame{Rows: rest[0] == "rows"}
	percents, sum, weighted := make([]int, 0, len(rest)-1), 0, false
	for _, w := range rest[1:] {
		sh, err := frameShare(w)
		if err != nil {
			return atLine(n, fmt.Errorf("@frame panel %q %w", w, err))
		}
		if slices.Contains(f.Panels, sh.panel) {
			return atLine(n, fmt.Errorf("@frame names %q %w", sh.panel, errFrameTwice))
		}
		f.Panels = append(f.Panels, sh.panel)
		f.Weights = append(f.Weights, sh.weight)
		percents = append(percents, sh.percent)
		sum, weighted = sum+sh.percent, weighted || sh.weight > 0
	}
	switch {
	case sum >= 100:
		return atLine(n, fmt.Errorf("@frame's percents sum to %d, %w", sum, errPercentSum))
	case !weighted:
		return atLine(n, errNoWeighted)
	case sum > 0:
		f.Percents = percents
	}
	p.file.Frame = f
	return nil
}

// panelShare is a panel's share in a @frame: its weight or its percent, 0 for the
// one it lacks.
type panelShare struct {
	panel           string
	weight, percent int
}

// frameShare reads w, a panel's share in a @frame: <panel>:<weight>, a weight
// from 1 to 9, or <panel>:<percent>%, a percent from 1 to 99.
func frameShare(w string) (panelShare, error) {
	i := strings.LastIndexByte(w, ':')
	if i <= 0 {
		return panelShare{}, errWeight
	}
	sh, written := panelShare{panel: w[:i]}, w[i+1:]
	if digits, isPercent := strings.CutSuffix(written, "%"); isPercent {
		var ok bool
		if sh.percent, ok = number(digits, 1, 99); !ok {
			return panelShare{}, errPercent
		}
		return sh, nil
	}
	if len(written) != 1 || written[0] < '1' || written[0] > '9' {
		return panelShare{}, errWeight
	}
	sh.weight = int(written[0] - '0')
	return sh, nil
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
		if m.Cut {
			return 'T'
		}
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
	case og.layer == 0 && misplacedCut(pn.Rows) >= 0:
		return &LineError{Line: g.Line + misplacedCut(pn.Rows), Err: fmt.Errorf("row mark 'T' %w", errCutAtEnd)}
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
// with or the name of an entry of pack's catalog. Any other line starting '#'
// is a comment.
func readsAsHashChar(pack *art.Pack, raw string) bool {
	s, ok := strings.CutPrefix(strings.TrimLeftFunc(raw, unicode.IsSpace), "#")
	words := strings.Fields(s)
	if r, _ := utf8.DecodeRuneInString(s); !ok || !unicode.IsSpace(r) || len(words) == 0 {
		return false
	}
	return slices.Contains(meaningWords, words[0]) || pack.Catalog()[words[0]] != nil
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
	m, err := meaningOf(p.pack, words)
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

// meaningOf is what a legend line's words, after its character, mean, its
// entry one of pack's catalog.
func meaningOf(pack *art.Pack, words []string) (Meaning, error) {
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
		return finishOf(pack, words[1:])
	}
	return pieceOf(pack, words)
}

// hasControl reports whether s holds a control character, one below a space.
func hasControl(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return r < ' ' })
}

// unprintable reports whether s holds a character that does not print: one
// below a space, DEL and the other control characters, or an invisible one such
// as a zero-width space. A region's name is printable characters only.
func unprintable(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) })
}

// regionOf reads `<name> [gather] [wander <share>]`.
func regionOf(words []string) (Meaning, error) {
	if len(words) == 0 {
		return Meaning{}, errRegionWords
	}
	if unprintable(words[0]) {
		return Meaning{}, fmt.Errorf("region %q %w", words[0], errControl)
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

// finishOf reads `<entry> [sorted [<lead>]]`, an entry of pack's catalog with
// the area trait.
func finishOf(pack *art.Pack, words []string) (Meaning, error) {
	if len(words) == 0 {
		return Meaning{}, errFinishWords
	}
	e := pack.Catalog()[words[0]]
	if e == nil {
		return Meaning{}, &lackError{words[0]}
	}
	if !e.Has(art.TraitArea) {
		return Meaning{}, fmt.Errorf("finish %s %w", e.Name, errNotArea)
	}
	m := Meaning{Kind: Finish, Entry: e}
	given := map[string]bool{}
	for i := 1; i < len(words); i++ {
		w := words[i]
		if given[w] {
			return Meaning{}, errFinishWords
		}
		given[w] = true
		var err error
		switch w {
		case wordSorted:
			m.Sorted = true
			if i+1 < len(words) && words[i+1] != wordFrom && words[i+1] != wordUntil {
				m.Lead, err = valueAfter(words, &i, errLead, func(s string) (int, bool) { return number(s, 0, maxLead) })
			}
		case wordFrom, wordUntil:
			err = readRange(&m, words, &i)
		default:
			return Meaning{}, errFinishWords
		}
		if err != nil {
			return Meaning{}, err
		}
	}
	if err := rangeFault(&m, given[wordUntil]); err != nil {
		return Meaning{}, err
	}
	return m, nil
}

// readRange reads into m the size after words[*i], from or until, *i moved
// onto it.
func readRange(m *Meaning, words []string, i *int) error {
	size := func(s string) (layout.Size, bool) { return sizeOf(s, 0, maxSide) }
	var err error
	if words[*i] == wordFrom {
		m.From, err = valueAfter(words, i, errFrom, size)
	} else {
		m.Until, err = valueAfter(words, i, errUntil, size)
	}
	return err
}

// rangeFault is why m, a piece or a finish with from and until (where until
// is given), could stand on no floor: until 0x0, or an until no further than
// its from on either axis.
func rangeFault(m *Meaning, until bool) error {
	switch {
	case !until:
	case m.Until == layout.Size{}:
		return errUntilNever
	case m.Until.W <= m.From.W && m.Until.H <= m.From.H:
		return fmt.Errorf("until %dx%d is not past from %dx%d, %w", m.Until.W, m.Until.H, m.From.W, m.From.H, errNeverPlaced)
	}
	return nil
}

// pieceOf reads `<entry> [north|south|east|west] [optional <rank>] [wall]
// [band] [sort-south] [from <w>x<h>]`, a piece of pack's catalog the floor can
// place, facing South where no facing is given.
func pieceOf(pack *art.Pack, words []string) (Meaning, error) {
	e := pack.Catalog()[words[0]]
	if e == nil {
		return Meaning{}, &lackError{words[0]}
	}
	m := Meaning{Kind: Piece, Entry: e, Facing: art.South, Desk: e.Has(art.TraitDesk)}
	given, err := pieceWords(&m, words)
	if err != nil {
		return Meaning{}, err
	}
	if (given[wordFrom] || given[wordUntil]) && m.Desk {
		return Meaning{}, errDeskFrom
	}
	if err := rangeFault(&m, given[wordUntil]); err != nil {
		return Meaning{}, err
	}
	if err := pieceFault(pack, &m); err != nil {
		return Meaning{}, err
	}
	return m, nil
}

// pieceWords reads into m the words of a piece's meaning after its entry,
// words[0], each once: a facing, optional <rank>, wall, band, sort-south,
// from <w>x<h> and until <w>x<h>. It gives the words it read.
func pieceWords(m *Meaning, words []string) (map[string]bool, error) {
	const facing = " facing" // what every facing word is, as no word can be
	flags := map[string]*bool{wordWall: &m.OnWall, wordBand: &m.OnBand, wordSortSouth: &m.SortSouth}
	given := map[string]bool{}
	for i := 1; i < len(words); i++ {
		w, kind := words[i], words[i]
		if _, ok := facings[w]; ok {
			kind = facing
		}
		if given[kind] {
			return nil, errPieceWords
		}
		given[kind] = true
		var err error
		switch {
		case kind == facing:
			m.Facing = facings[w]
		case w == wordOptional:
			m.Optional, err = valueAfter(words, &i, errRank, func(s string) (int, bool) { return number(s, 1, 9) })
		case w == wordFrom || w == wordUntil:
			err = readRange(m, words, &i)
		case flags[w] != nil:
			*flags[w] = true
		default:
			return nil, fmt.Errorf("%q %w", w, errFacing)
		}
		if err != nil {
			return nil, err
		}
	}
	return given, nil
}

// valueAfter is the word after words[*i] as read reads it, *i moved onto it;
// fault where there is none, or read refuses it.
func valueAfter[T any](words []string, i *int, fault error, read func(string) (T, bool)) (T, error) {
	var none T
	if *i+1 == len(words) {
		return none, fault
	}
	*i++
	v, ok := read(words[*i])
	if !ok {
		return none, fault
	}
	return v, nil
}

// pieceFault is why the floor could never place m, a piece, wherever it stood:
// a desk facing east or west, or hung on the wall or the band, optional or
// sorting south; an area, which placed as a piece has no box to draw over and
// shows nothing; a seat placed apart from its body; decor facing a way it has
// no art for; a stop or a body on the wall or the band, its rests off the
// floor; a piece on both; a piece nobody sits on sorting south of its sitters.
// Floor.Check refuses each but the area, which it lets stand as nothing. m's
// entry is one of pack's catalog.
func pieceFault(pack *art.Pack, m *Meaning) error {
	if m.Desk {
		return deskFault(m)
	}
	e := m.Entry
	dwells := e.DwellMS != [2]int{}
	rests := dwells || len(e.Seats) > 0 // a stop or a body
	switch {
	case e.Has(art.TraitArea):
		return fmt.Errorf("%s %w", e.Name, errAreaPiece)
	case dwells && len(e.Seats) == 0 && !e.HasArt():
		return fmt.Errorf("%s %w", e.Name, errBareSeat)
	case !rests && m.Facing != art.South && (m.Facing != art.North || !e.Has(art.TraitFlipBack)):
		return fmt.Errorf("%s %w", e.Name, errDecorFacing)
	case m.SortSouth && !layout.SitsOn(pack, e):
		return fmt.Errorf("%s %w", e.Name, errSortSouth)
	}
	if err := hangingFault(m, rests); err != nil {
		return fmt.Errorf("%s %w", e.Name, err)
	}
	return nil
}

// hangingFault is why m, a piece, can't hang as its legend says: a stop or a
// body (rests) on the wall or the band, its rests off the floor, or a piece on
// both.
func hangingFault(m *Meaning, rests bool) error {
	switch {
	case rests && m.OnWall:
		return errWallStop
	case m.OnWall && m.OnBand:
		return errBandWall
	case rests && m.OnBand:
		return errBandStop
	}
	return nil
}

// deskFault is why the floor could never seat m, a desk: it faces east or
// west, hangs on the wall or the band, may drop, or sorts south.
func deskFault(m *Meaning) error {
	switch {
	case m.Facing != art.North && m.Facing != art.South:
		return errDeskFacing
	case m.OnWall || m.OnBand || m.Optional != 0 || m.SortSouth:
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
	if err := p.checkApron(); err != nil {
		return nil, err
	}
	if err := p.checkDrawn(); err != nil {
		return nil, err
	}
	if n, ok := p.seen[dirDesks]; ok && p.file.Desks == DesksByPod && !p.hasTile() {
		return nil, atLine(n, errNoPods)
	}
	if err := p.checkLaneShare(); err != nil {
		return nil, err
	}
	if err := p.checkNumbers(); err != nil {
		return nil, err
	}
	f := p.file
	return &f, nil
}

// checkLaneShare finds what stops a lane with a share growing: panels stacked,
// or a row drawing the lane that is not fixed.
func (p *parser) checkLaneShare() error {
	if p.file.LaneShare == 0 {
		return nil
	}
	if p.file.Frame.Rows {
		return atLine(p.seen[dirLane], errLaneStacked)
	}
	lane := laneCharOf(&p.file)
	for _, pn := range p.panels {
		for r, m := range pn.Rows {
			if m.Kind != Fixed && drawsRow(&pn.Panel, lane, r) {
				return &LineError{Line: pn.Layers[0].Line + r, Err: fmt.Errorf("row %d of panel %s %w", r, pn.Name, errLaneRow)}
			}
		}
	}
	return nil
}

// laneCharOf is the legend character of the region f's lane names; 0 where
// none is.
func laneCharOf(f *File) rune {
	for _, c := range f.Order {
		if m := f.Legend[c]; m.Kind == Region && m.Region == f.Lane {
			return c
		}
	}
	return 0
}

// drawsRow reports whether a regions layer of pn draws c in row r.
func drawsRow(pn *Panel, c rune, r int) bool {
	return slices.ContainsFunc(pn.Layers, func(g Grid) bool {
		return !g.Furniture && r < len(g.Cells) && slices.Contains(g.Cells[r], c)
	})
}

// checkNumbers finds a @place line numbered as the file doesn't say: a number
// with no @pieces numbered; with it, a piece's line with none, a desk's line
// with one, or a number given twice.
func (p *parser) checkNumbers() error {
	seen := map[int]bool{}
	for _, pn := range p.panels {
		for _, pl := range pn.Places {
			desk := p.file.Legend[pl.Char].Desk
			switch {
			case !p.file.PiecesNumbered && pl.Number > 0:
				return &LineError{Line: pl.Line, Err: errNumberNeeds}
			case !p.file.PiecesNumbered:
			case desk && pl.Number > 0:
				return &LineError{Line: pl.Line, Err: errDeskNumber}
			case !desk && pl.Number == 0:
				return &LineError{Line: pl.Line, Err: errNumberMissing}
			case pl.Number > 0 && seen[pl.Number]:
				return &LineError{Line: pl.Line, Err: fmt.Errorf("number %d %w", pl.Number, errNumberTwice)}
			}
			if pl.Number > 0 {
				seen[pl.Number] = true
			}
		}
	}
	return nil
}

// hasTile reports whether a panel has a tile on either axis.
func (p *parser) hasTile() bool {
	isTile := func(m Mark) bool { return m.Kind == Tile }
	return slices.ContainsFunc(p.panels, func(pn *panel) bool {
		return slices.ContainsFunc(pn.Cols, isTile) || slices.ContainsFunc(pn.Rows, isTile)
	})
}

// checkDrawn finds a legend character no grid draws and no @place places: a
// piece, a region or a finish the file names and never places. Floor and
// blocked floor are the format's own, and a file need not use them.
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
		for _, pl := range pn.Places {
			drawn[pl.Char] = true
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

// checkPanel finds what is wrong with pn as a whole: no @cols, no regions
// layer, no furniture layer and no @place, a cell its layer can't hold, a
// @place that can't stand, a region that is not one filled rectangle.
func (p *parser) checkPanel(pn *panel) error {
	if pn.Cols == nil {
		return atLine(pn.line, fmt.Errorf("panel %s %w", pn.Name, errNoCols))
	}
	if !slices.ContainsFunc(pn.Layers, func(g Grid) bool { return !g.Furniture }) {
		return atLine(pn.line, fmt.Errorf("panel %s %w", pn.Name, errNoRegions))
	}
	if !slices.ContainsFunc(pn.Layers, func(g Grid) bool { return g.Furniture }) && len(pn.Places) == 0 {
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
	for _, pl := range pn.Places {
		if err := p.placeFault(pn, pl); err != nil {
			return &LineError{Line: pl.Line, Err: err}
		}
	}
	return p.checkRegions(pn)
}

// placeFault is what is wrong with pl, a @place of pn: its character in no
// legend line, or no piece or desk; its cell outside the panel's drawn grid; a
// piece on the wall or the band below its first row.
func (p *parser) placeFault(pn *panel, pl Place) error {
	m, ok := p.file.Legend[pl.Char]
	switch {
	case !ok:
		return fmt.Errorf("@place %q %w", pl.Char, errNotInLegend)
	case m.Kind != Piece:
		return fmt.Errorf("@place %q is %s: %w", pl.Char, kindNames[m.Kind], errPlaceKind)
	case pl.Col >= len(pn.Cols) || pl.Row >= len(pn.Rows):
		return fmt.Errorf("@place %q at column %d, row %d %w %d columns by %d rows",
			pl.Char, pl.Col, pl.Row, errPlaceCell, len(pn.Cols), len(pn.Rows))
	}
	if err := rowFault(&m, pl.Row); err != nil {
		return fmt.Errorf("@place %q at column %d, row %d %w", pl.Char, pl.Col, pl.Row, err)
	}
	return nil
}

// rowFault is what is wrong with m, a piece hung on the wall or the band, in
// row r of a panel: hung, it stands in the first row.
func rowFault(m *Meaning, r int) error {
	switch {
	case r == 0:
	case m.OnWall:
		return errWallRow
	case m.OnBand:
		return errBandRow
	}
	return nil
}

// checkApron finds a panel that, with @apron, can't hold the apron: no more
// rows than the apron's, or a row of the apron's that is not fixed. Side by
// side, every panel holds the apron; stacked, the first the frame names.
func (p *parser) checkApron() error {
	if !p.file.Apron {
		return nil
	}
	apron := apronOf(p.pack)
	for _, pn := range p.panels {
		if p.file.Frame.Rows && pn.Name != p.file.Frame.Panels[0] {
			continue
		}
		if len(pn.Rows) <= apron {
			return atLine(pn.line, fmt.Errorf("with @apron, panel %s %w %d rows: it has %d", pn.Name, errApronShort, apron, len(pn.Rows)))
		}
		for r, m := range pn.Rows[:apron] {
			if m.Kind != Fixed {
				return &LineError{Line: pn.Layers[0].Line + r, Err: fmt.Errorf("with @apron, panel %s's first %d rows %w: row %d is %q",
					pn.Name, apron, errApronMarks, r, markRune(m))}
			}
		}
	}
	return nil
}

// cellFault is what is wrong with c in row r of a layer: not in the legend, a
// piece in a regions layer, anything but floor and pieces in a furniture layer,
// a piece on the wall or the band below the first row.
func (p *parser) cellFault(furniture bool, r int, c rune) error {
	m, ok := p.file.Legend[c]
	switch {
	case !ok:
		return errNotInLegend
	case !furniture && m.Kind == Piece:
		return errPieceInRegion
	case furniture && m.Kind != Piece && m.Kind != Floor:
		return fmt.Errorf("is %s, %w", kindNames[m.Kind], errNotFurniture)
	}
	return rowFault(&m, r)
}

// box is the cells a region spans in one panel, and the line of the first
// grid it is drawn in: row r of the box is on that line plus r.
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
			return &LineError{Line: b.line + at.row, Err: fmt.Errorf("%s in panel %s %w: column %d, row %d is not it",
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
