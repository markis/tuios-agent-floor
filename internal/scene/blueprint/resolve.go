package blueprint

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"tuios-office/internal/scene/layout"
)

// Resolving a file at a pane size: each panel takes its box of the floor, each
// axis of each panel stretches and tiles to fill its box, and every grid cell
// lands where its column and its row do.

// maxSide is the widest and tallest floor box a file resolves on. The app
// clamps a terminal to 1000 by 400 cells, so no pane is over 1000 by 800
// pixels.
const maxSide = 1024

// maxPlaced is the most desks and pieces a file resolves to. A tile copies what
// stands in it, and a small tile on a large pane would otherwise copy a desk
// past what any office seats.
const maxPlaced = 1 << 14

// maxBlocked is the most blocked boxes a file resolves to. A tile copies its
// blocked cells too, and small tiles crossing on a large pane would otherwise
// make a box of nearly every other cell.
const maxBlocked = 1 << 14

// What can stop a file resolving at a pane size.
var (
	errNilFile    = errors.New("no layout: it is nil")
	errNoOffice   = errors.New("the pane seats no office")
	errTooLarge   = fmt.Errorf("is over %d pixels on a side, larger than any pane", maxSide)
	errTooSmall   = errors.New("is smaller than the layout's drawn size")
	errFrameShape = errors.New("@frame names each panel once, each with a weight from 1 to 9")
	errPanelShape = errors.New("a panel has marks on both axes, and each of its grids a row for each row mark and a cell for each column mark")
	errBadMark    = errors.New("is no mark: '=', a stretch of weight 1 to 9, or 't'")
	errAxisBare   = errors.New("has no stretch mark: each axis of each panel has one")
	errUnknown    = errors.New("is not in the legend")
	errWrongLayer = errors.New("a regions layer holds no piece, and a furniture layer only pieces and floor")
	errNotFilled  = errors.New("is not one filled rectangle at this size")
	errTooMany    = fmt.Errorf("the tiles copy over %d desks and pieces", maxPlaced)
	errTooBlocked = fmt.Errorf("the tiles copy over %d blocked boxes", maxBlocked)
	errApronShape = fmt.Errorf("with @apron, a panel that holds the apron has more than %d rows, the first %d fixed", apronRows, apronRows)
	errPlaced     = errors.New("is no piece or desk in a cell of its panel")
)

// MinSize is the smallest floor box f fits: each panel's drawn size, summed
// along the frame and the largest across it, less the apron's rows, which lie
// above the floor box, where f draws the apron.
func (f *File) MinSize() layout.Size {
	if f == nil {
		return layout.Size{}
	}
	var along, across int
	for i := range f.Panels {
		w, h := len(f.Panels[i].Cols), len(f.Panels[i].Rows)
		if f.Frame.Rows {
			w, h = h, w
		}
		along += w
		across = max(across, h)
	}
	drawn := layout.Size{W: along, H: across}
	if f.Frame.Rows {
		drawn = layout.Size{W: across, H: along}
	}
	if f.Apron {
		drawn.H = max(drawn.H-apronRows, 0)
	}
	return drawn
}

// Resolve is f at v: every grid stretched and tiled to fill the floor's box, as a Floor.
// It returns an error where the box is smaller than MinSize, or where the stretched grids
// don't make a valid floor (a region that isn't a rectangle; whatever Floor.Check refuses).
// maxDesks is the Floor's cap. It never panics, whatever f holds.
func (f *File) Resolve(v layout.Viewport, maxDesks *int) (*layout.Floor, error) {
	if f == nil {
		return nil, errNilFile
	}
	fl, err := f.resolve(v, maxDesks)
	if err != nil {
		return nil, fmt.Errorf("layout %s at %dx%d: %w", f.Name, v.Size.W, v.Size.H, err)
	}
	return fl, nil
}

func (f *File) resolve(v layout.Viewport, maxDesks *int) (*layout.Floor, error) {
	box, ok := layout.FloorBox(v)
	if !ok {
		return nil, errNoOffice
	}
	laid, err := f.laid(box)
	if err != nil {
		return nil, err
	}
	r, err := gathered(f, laid)
	if err != nil {
		return nil, err
	}
	regions, finishes, err := r.boxes()
	if err != nil {
		return nil, err
	}
	fl := &layout.Floor{
		Viewport: v,
		Desks:    r.sortedDesks(f.DesksAsWritten),
		Pieces:   r.sortedPieces(),
		Regions:  regions,
		Walls:    f.wallEdges(),
		Finishes: finishes,
		Blocked:  r.blocked,
		Lane:     f.Lane,
		MaxDesks: maxDesks,
	}
	err = fl.Check()
	if err != nil {
		return nil, err
	}
	return fl, nil
}

// laid is f's panels laid out in box, the floor's box, and above it the apron
// where f draws it: an error where box is larger than a floor can be or
// smaller than MinSize, or where f's frame or one of its panels is malformed.
func (f *File) laid(box layout.Bounds) ([]laidPanel, error) {
	if box.W > maxSide || box.H > maxSide {
		return nil, fmt.Errorf("the floor %dx%d %w", box.W, box.H, errTooLarge)
	}
	order, err := f.framed()
	if err != nil {
		return nil, err
	}
	if least := f.MinSize(); box.W < least.W || box.H < least.H {
		return nil, fmt.Errorf("the floor %dx%d %w, %dx%d", box.W, box.H, errTooSmall, least.W, least.H)
	}
	if f.Apron {
		box.Y, box.H = box.Y-apronRows, box.H+apronRows
	}
	return f.laidOut(order, box)
}

// gathered is what the grids of f's panels, laid out, hold.
func gathered(f *File, laid []laidPanel) (*resolver, error) {
	r := newResolver(f)
	for i := range laid {
		if err := r.panel(&laid[i]); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// framed is the index in f.Panels of each panel its frame names, in the
// frame's order, each panel checked to have marks on both axes and grids of
// their size.
func (f *File) framed() ([]int, error) {
	fr := f.Frame
	if len(fr.Panels) == 0 || len(fr.Panels) != len(fr.Weights) || len(fr.Panels) != len(f.Panels) {
		return nil, errFrameShape
	}
	order := make([]int, len(fr.Panels))
	for i, name := range fr.Panels {
		k := slices.IndexFunc(f.Panels, func(p Panel) bool { return p.Name == name })
		if k < 0 || fr.Weights[i] < 1 || fr.Weights[i] > 9 || slices.Contains(order[:i], k) {
			return nil, errFrameShape
		}
		order[i] = k
		if err := f.Panels[k].checkShape(); err != nil {
			return nil, err
		}
		if holds := !fr.Rows || i == 0; f.Apron && holds && !f.Panels[k].holdsTheApron() {
			return nil, fmt.Errorf("panel %s: %w", f.Panels[k].Name, errApronShape)
		}
	}
	return order, nil
}

// holdsTheApron reports whether p can hold the apron: it has more rows than the
// apron's, and the apron's are fixed.
func (p *Panel) holdsTheApron() bool {
	return len(p.Rows) > apronRows && !slices.ContainsFunc(p.Rows[:apronRows], func(m Mark) bool { return m.Kind != Fixed })
}

// checkShape finds a panel with no marks on an axis, or a grid not its size.
func (p *Panel) checkShape() error {
	if len(p.Cols) == 0 || len(p.Rows) == 0 {
		return fmt.Errorf("panel %s: %w", p.Name, errPanelShape)
	}
	for _, g := range p.Layers {
		if len(g.Cells) != len(p.Rows) {
			return fmt.Errorf("panel %s: %w", p.Name, errPanelShape)
		}
		for _, row := range g.Cells {
			if len(row) != len(p.Cols) {
				return fmt.Errorf("panel %s: %w", p.Name, errPanelShape)
			}
		}
	}
	return nil
}

// line is where one drawn column, or row, of a panel lands on its axis, from
// the panel's edge: copies of it, each width wide, the first from start and
// each next period on. A tile's lines are one wide, a copy a tile; any other
// line has one copy, a stretch line 1 + its share wide.
type line struct {
	start, width, copies, period int
}

// end is past the last of the line's copies.
func (l line) end() int { return l.start + (l.copies-1)*l.period + l.width }

// span is how many columns or rows the line covers, its copies together.
func (l line) span() int { return l.copies * l.width }

// axis is where each drawn line of a panel's axis lands.
type axis []line

// visit calls fn for each copy of each line in the order they land, with where
// it starts and how wide it is: a tile's lines a copy at a time.
func (a axis) visit(fn func(i, start, width int)) {
	for i := 0; i < len(a); {
		l := a[i]
		if l.copies == 1 {
			fn(i, l.start, l.width)
			i++
			continue
		}
		n := min(l.period, len(a)-i)
		for k := range l.copies {
			for o := range n {
				fn(i+o, a[i+o].start+k*l.period, 1)
			}
		}
		i += n
	}
}

// stretched is marks filling size, as "How a panel fills its box" says: tiles
// take whole copies first, then the stretch marks share what is left by weight.
func stretched(marks []Mark, size int) (axis, error) {
	weights, err := weightsOf(marks)
	if err != nil {
		return nil, err
	}
	tiles := tilesOf(marks)
	left := size - len(marks)
	copies := takeCopies(tiles, left)
	for i, n := range tiles {
		left -= (copies[i] - 1) * n
	}
	shares := shareOut(left, weights)
	a := make(axis, len(marks))
	start, tile, share := 0, 0, 0
	for i := 0; i < len(marks); {
		width := 1
		switch marks[i].Kind {
		case Tile:
			n, length := copies[tile], tiles[tile]
			for o := range length {
				a[i+o] = line{start: start + o, width: 1, copies: n, period: length}
			}
			start += n * length
			i += length
			tile++
			continue
		case Stretch:
			width += shares[share]
			share++
		case Fixed:
		}
		a[i] = line{start: start, width: width, copies: 1}
		start += width
		i++
	}
	return a, nil
}

// weightsOf is each stretch mark's weight, in order; an error names a mark of
// no kind, or a stretch mark whose weight is not 1 to 9, or says there is no
// stretch mark.
func weightsOf(marks []Mark) ([]int, error) {
	var weights []int
	for i, m := range marks {
		switch {
		case m.Kind == Stretch && m.Weight >= 1 && m.Weight <= 9:
			weights = append(weights, m.Weight)
		case m.Kind != Fixed && m.Kind != Tile:
			return nil, fmt.Errorf("mark %d %w", i, errBadMark)
		}
	}
	if len(weights) == 0 {
		return nil, errAxisBare
	}
	return weights, nil
}

// tilesOf is the length of each tile, each maximal run of tile marks, in order.
func tilesOf(marks []Mark) []int {
	var tiles []int
	for i := 0; i < len(marks); i++ {
		if marks[i].Kind != Tile {
			continue
		}
		n := 1
		for i+1 < len(marks) && marks[i+1].Kind == Tile {
			i++
			n++
		}
		tiles = append(tiles, n)
	}
	return tiles
}

// takeCopies is how many copies each tile of the given lengths has once they
// share extra: going round the tiles in order, each takes one more copy while a
// copy still fits in what is left, a tile whose copy doesn't fit passed over,
// until none fits. Whole rounds every fitting tile takes are taken at once.
func takeCopies(tiles []int, extra int) []int {
	copies := make([]int, len(tiles))
	for i := range copies {
		copies[i] = 1
	}
	left := extra
	for {
		fitting := 0
		for _, n := range tiles {
			if n <= left {
				fitting += n
			}
		}
		if fitting == 0 {
			return copies
		}
		if fitting <= left {
			rounds := left / fitting
			for i, n := range tiles {
				if n <= left {
					copies[i] += rounds
				}
			}
			left -= rounds * fitting
			continue
		}
		for i, n := range tiles {
			if n <= left {
				copies[i]++
				left -= n
			}
		}
	}
}

// shareOut is extra shared by weight: each takes floor(extra * weight /
// total), and the pixels still left go one each to the first ones in order.
func shareOut(extra int, weights []int) []int {
	shares := make([]int, len(weights))
	total := 0
	for _, w := range weights {
		total += w
	}
	if extra <= 0 || total <= 0 {
		return shares
	}
	given := 0
	for i, w := range weights {
		shares[i] = extra * w / total
		given += shares[i]
	}
	for i := range extra - given {
		shares[i%len(shares)]++
	}
	return shares
}

// laidPanel is a panel in its box of the floor: the box's corner, where its
// columns and rows land in it, and the count of the file's blocks of furniture
// (a furniture layer or a @place line) written before its own.
type laidPanel struct {
	*Panel
	x, y       int
	cols, rows axis
	blocks     int
}

// laidOut is each panel in its box, as "How panels share the floor" says:
// along the frame each takes its drawn size and a share of the extra by its
// weight, across it the whole floor. The first panel's corner is the floor
// box's.
func (f *File) laidOut(order []int, box layout.Bounds) ([]laidPanel, error) {
	stacked := f.Frame.Rows
	along, across := box.W, box.H
	if stacked {
		along, across = box.H, box.W
	}
	drawn := 0
	for _, k := range order {
		drawn += f.Panels[k].drawnAlong(stacked)
	}
	shares := shareOut(along-drawn, f.Frame.Weights)
	laid := make([]laidPanel, len(order))
	offset := 0
	for i, k := range order {
		p := &f.Panels[k]
		size := p.drawnAlong(stacked) + shares[i]
		lp := laidPanel{Panel: p, x: box.X + offset, y: box.Y, blocks: f.blocksBefore(k)}
		w, h := size, across
		if stacked {
			lp.x, lp.y = box.X, box.Y+offset
			w, h = across, size
		}
		offset += size
		var err error
		if lp.cols, err = stretched(p.Cols, w); err != nil {
			return nil, fmt.Errorf("panel %s's columns: %w", p.Name, err)
		}
		if lp.rows, err = stretched(p.Rows, h); err != nil {
			return nil, fmt.Errorf("panel %s's rows: %w", p.Name, err)
		}
		laid[i] = lp
	}
	return laid, nil
}

// drawnAlong is the panel's drawn size along a frame: its height in a stacked
// one, its width otherwise.
func (p *Panel) drawnAlong(stacked bool) int {
	if stacked {
		return len(p.Rows)
	}
	return len(p.Cols)
}

// blocksBefore is how many blocks of furniture, furniture layers and @place
// lines, the panels written before panel k hold.
func (f *File) blocksBefore(k int) int {
	n := 0
	for _, p := range f.Panels[:k] {
		n += len(p.Places)
		for _, g := range p.Layers {
			if g.Furniture {
				n++
			}
		}
	}
	return n
}

// extent is the cells of one region or finish character on the floor: their
// box, half-open, and how many there are.
type extent struct {
	x0, y0, x1, y1 int
	cells          int
}

func (e *extent) add(x0, y0, x1, y1, cells int) {
	if e.cells == 0 {
		e.x0, e.y0, e.x1, e.y1 = x0, y0, x1, y1
	}
	e.x0, e.y0, e.x1, e.y1 = min(e.x0, x0), min(e.y0, y0), max(e.x1, x1), max(e.y1, y1)
	e.cells += cells
}

// fault is why the cells don't fill their box; nil where they do.
func (e *extent) fault() error {
	if area := (e.x1 - e.x0) * (e.y1 - e.y0); e.cells != area {
		return fmt.Errorf("%w: its cells cover %d of its %dx%d box", errNotFilled, e.cells, e.x1-e.x0, e.y1-e.y0)
	}
	return nil
}

func (e *extent) bounds() layout.Bounds {
	return layout.Bounds{X: e.x0, Y: e.y0, W: e.x1 - e.x0, H: e.y1 - e.y0}
}

// piece is a placed piece and the block of furniture it is written in, a
// furniture layer or a @place line, counted through the file's panels in the
// order they are written.
type piece struct {
	block int
	layout.Placed
}

// desk is a desk and the block of furniture it is written in.
type desk struct {
	block int
	layout.HomeDesk
}

// cellRun is a run of columns on the floor, x0 to x1-1.
type cellRun struct{ x0, x1 int }

// resolver gathers what a file's grids hold at one pane size, panel by panel.
type resolver struct {
	chars   []rune    // the legend's characters, in its order
	meaning []Meaning // each one's meaning
	ascii   [128]int  // an ASCII character's index in chars, plus 1; 0 where the legend lacks it
	other   map[rune]int
	extents []extent // each character's cells, where it is a region or a finish
	desks   []desk
	pieces  []piece
	blocked []layout.Bounds
}

// newResolver is a resolver for f's legend, in the legend's order: File.Order,
// then any character the legend has that Order lacks, by value.
func newResolver(f *File) *resolver {
	r := &resolver{other: map[rune]int{}}
	add := func(c rune) {
		if _, seen := r.index(c); seen {
			return
		}
		if c >= 0 && c < 128 {
			r.ascii[c] = len(r.chars) + 1
		} else {
			r.other[c] = len(r.chars)
		}
		r.chars = append(r.chars, c)
		r.meaning = append(r.meaning, f.Legend[c])
	}
	for _, c := range f.Order {
		if _, ok := f.Legend[c]; ok {
			add(c)
		}
	}
	for _, c := range slices.Sorted(maps.Keys(f.Legend)) {
		add(c)
	}
	r.extents = make([]extent, len(r.chars))
	return r
}

// index is c's index in the legend's order; false where the legend lacks it.
func (r *resolver) index(c rune) (int, bool) {
	if c >= 0 && c < 128 {
		return r.ascii[c] - 1, r.ascii[c] > 0
	}
	i, ok := r.other[c]
	return i, ok
}

// meaningAt is the meaning of the character at a panel's row and column.
func (r *resolver) meaningAt(p *laidPanel, row, col int, c rune) (int, error) {
	i, ok := r.index(c)
	if !ok {
		return 0, fmt.Errorf("panel %s, row %d, column %d: %q %w", p.Name, row, col, c, errUnknown)
	}
	return i, nil
}

// panel gathers what p's grids and @place lines hold: its desks and pieces,
// its regions' and finishes' cells, its blocked boxes. Each furniture layer and
// each @place line is a block of furniture, counted in the order written: a
// place before the layers it is written before.
func (r *resolver) panel(p *laidPanel) error {
	var regions []*Grid // the regions layers read so far
	var blocked [][]bool
	block, placed := p.blocks, 0
	places := func(upTo int) error {
		for ; placed < len(p.Places) && p.Places[placed].After <= upTo; placed++ {
			if err := r.placeLine(p, p.Places[placed], block); err != nil {
				return err
			}
			block++
		}
		return nil
	}
	for i := range p.Layers {
		if err := places(i); err != nil {
			return err
		}
		g := &p.Layers[i]
		if g.Furniture {
			if err := r.furniture(p, g, block); err != nil {
				return err
			}
			block++
			continue
		}
		var err error
		if blocked, err = r.regions(p, g, regions, blocked); err != nil {
			return err
		}
		regions = append(regions, g)
	}
	if err := places(math.MaxInt); err != nil {
		return err
	}
	return r.blockedBoxes(p, blocked)
}

// placeLine stands the piece or desk pl places in p, as if drawn in its cell of
// a furniture layer, its block being block.
func (r *resolver) placeLine(p *laidPanel, pl Place, block int) error {
	i, err := r.meaningAt(p, pl.Row, pl.Col, pl.Char)
	if err != nil {
		return err
	}
	if r.meaning[i].Kind != Piece || pl.Col < 0 || pl.Col >= len(p.cols) || pl.Row < 0 || pl.Row >= len(p.rows) {
		return fmt.Errorf("panel %s: @place %q at column %d, row %d %w", p.Name, pl.Char, pl.Col, pl.Row, errPlaced)
	}
	return r.place(&r.meaning[i], block, p, p.cols[pl.Col], p.rows[pl.Row])
}

// regions gathers a regions layer's cells: each region's and finish's into its
// extent (a cell an earlier regions layer gives the same character counted
// once), each blocked cell into blocked, which it gives back, a row of
// columns made for each row that has one.
func (r *resolver) regions(p *laidPanel, g *Grid, earlier []*Grid, blocked [][]bool) ([][]bool, error) {
	for row, cells := range g.Cells {
		at := p.rows[row]
		for c0 := 0; c0 < len(cells); {
			c1 := c0 + 1
			for c1 < len(cells) && cells[c1] == cells[c0] {
				c1++
			}
			i, err := r.meaningAt(p, row, c0, cells[c0])
			if err != nil {
				return nil, err
			}
			switch r.meaning[i].Kind {
			case Floor:
			case Blocked:
				if blocked == nil {
					blocked = make([][]bool, len(g.Cells))
				}
				if blocked[row] == nil {
					blocked[row] = make([]bool, len(cells))
				}
				for c := c0; c < c1; c++ {
					blocked[row][c] = true
				}
			case Region, Finish:
				r.addCells(&r.extents[i], p, at, cells[c0], row, c0, c1, earlier)
			case Piece:
				return nil, fmt.Errorf("panel %s, row %d, column %d: %q %w", p.Name, row, c0, cells[c0], errWrongLayer)
			default:
				return nil, fmt.Errorf("panel %s, row %d, column %d: %q %w", p.Name, row, c0, cells[c0], errUnknown)
			}
			c0 = c1
		}
	}
	return blocked, nil
}

// addCells adds columns c0 to c1-1 of a row of p, landing at rowAt, to e: the
// whole run at once where no earlier regions layer could have drawn c there,
// else cell by cell, those it has left out.
func (r *resolver) addCells(e *extent, p *laidPanel, rowAt line, c rune, row, c0, c1 int, earlier []*Grid) {
	if len(earlier) == 0 {
		cells := 0
		for col := c0; col < c1; col++ {
			cells += p.cols[col].span()
		}
		e.add(p.x+p.cols[c0].start, p.y+rowAt.start, p.x+p.cols[c1-1].end(), p.y+rowAt.end(), cells*rowAt.span())
		return
	}
	for col := c0; col < c1; col++ {
		if slices.ContainsFunc(earlier, func(g *Grid) bool { return g.Cells[row][col] == c }) {
			continue
		}
		at := p.cols[col]
		e.add(p.x+at.start, p.y+rowAt.start, p.x+at.end(), p.y+rowAt.end(), at.span()*rowAt.span())
	}
}

// furniture gathers a furniture layer's desks and pieces, its block being
// block.
func (r *resolver) furniture(p *laidPanel, g *Grid, block int) error {
	for row, cells := range g.Cells {
		for c0 := 0; c0 < len(cells); {
			c1 := c0 + 1
			for c1 < len(cells) && cells[c1] == cells[c0] {
				c1++
			}
			i, err := r.meaningAt(p, row, c0, cells[c0])
			if err != nil {
				return err
			}
			switch r.meaning[i].Kind {
			case Floor:
			case Piece:
				for col := c0; col < c1; col++ {
					if err := r.place(&r.meaning[i], block, p, p.cols[col], p.rows[row]); err != nil {
						return err
					}
				}
			case Blocked, Region, Finish:
				return fmt.Errorf("panel %s, row %d, column %d: %q %w", p.Name, row, c0, cells[c0], errWrongLayer)
			default:
				return fmt.Errorf("panel %s, row %d, column %d: %q %w", p.Name, row, c0, cells[c0], errUnknown)
			}
			c0 = c1
		}
	}
	return nil
}

// place stands m, anchored where col and row land, in p: at their first copy,
// or at every copy of a tile it stands in, both ways where it stands in a tile
// of each; a piece on the wall or the band at the copies of its column alone.
// block is the block of furniture it is written in.
func (r *resolver) place(m *Meaning, block int, p *laidPanel, col, row line) error {
	rows := row.copies
	if m.OnWall || m.OnBand {
		rows = 1
	}
	if col.copies > (maxPlaced-len(r.desks)-len(r.pieces))/rows {
		return errTooMany
	}
	for j := range rows {
		y := p.y + row.start + j*row.period
		for k := range col.copies {
			at := layout.Point{X: p.x + col.start + k*col.period, Y: y}
			if m.Desk {
				r.desks = append(r.desks, desk{block, layout.HomeDesk{At: at, Facing: m.Facing}})
				continue
			}
			placed := layout.Placed{
				Piece: m.Entry, At: at, Facing: m.Facing, Optional: m.Optional,
				OnWall: m.OnWall, OnBand: m.OnBand, SortSouth: m.SortSouth,
			}
			r.pieces = append(r.pieces, piece{block, placed})
		}
	}
	return nil
}

// blockedBoxes adds p's blocked cells as boxes on the floor: each drawn row's
// runs of blocked columns (blockedRuns), each run merged into the box of the
// same columns just above it. blocked is each drawn row's blocked columns, nil
// where it has none. It stops, with an error, where the boxes would be over
// maxBlocked.
func (r *resolver) blockedBoxes(p *laidPanel, blocked [][]bool) error {
	if blocked == nil {
		return nil
	}
	runs := blockedRuns(p, blocked)
	var open, next []int // the boxes the last band of rows ended, west to east, by index in r.blocked
	over := false
	p.rows.visit(func(row, at, height int) {
		if over {
			return
		}
		next = next[:0]
		k := 0
		for _, run := range runs[row] {
			for k < len(open) && r.blocked[open[k]].X < run.x0 {
				k++
			}
			if k < len(open) && r.blocked[open[k]].X == run.x0 && r.blocked[open[k]].W == run.x1-run.x0 {
				r.blocked[open[k]].H += height
				next = append(next, open[k])
				k++
				continue
			}
			if over = len(r.blocked) == maxBlocked; over {
				return
			}
			r.blocked = append(r.blocked, layout.Bounds{X: run.x0, Y: p.y + at, W: run.x1 - run.x0, H: height})
			next = append(next, len(r.blocked)-1)
		}
		open, next = next, open
	})
	if over {
		return errTooBlocked
	}
	return nil
}

// blockedRuns is each drawn row's blocked columns where they land on the
// floor, in maximal runs west to east; none for a row with none.
func blockedRuns(p *laidPanel, blocked [][]bool) [][]cellRun {
	runs := make([][]cellRun, len(blocked))
	for row, cols := range blocked {
		if cols == nil {
			continue
		}
		p.cols.visit(func(col, at, width int) {
			if !cols[col] {
				return
			}
			x := p.x + at
			if n := len(runs[row]); n > 0 && runs[row][n-1].x1 == x {
				runs[row][n-1].x1 += width
				return
			}
			runs[row] = append(runs[row], cellRun{x, x + width})
		})
	}
	return runs
}

// sortedDesks is the desks top to bottom, then left to right; or, as
// written, by the order of their blocks of furniture first.
func (r *resolver) sortedDesks(asWritten bool) []layout.HomeDesk {
	slices.SortStableFunc(r.desks, func(a, b desk) int {
		block := 0
		if asWritten {
			block = cmp.Compare(a.block, b.block)
		}
		return cmp.Or(block, cmp.Compare(a.At.Y, b.At.Y), cmp.Compare(a.At.X, b.At.X))
	})
	desks := make([]layout.HomeDesk, len(r.desks))
	for i, d := range r.desks {
		desks[i] = d.HomeDesk
	}
	return desks
}

// sortedPieces is the pieces by the order of their blocks of furniture, then
// top to bottom, then left to right.
func (r *resolver) sortedPieces() []layout.Placed {
	slices.SortStableFunc(r.pieces, func(a, b piece) int {
		return cmp.Or(cmp.Compare(a.block, b.block), cmp.Compare(a.At.Y, b.At.Y), cmp.Compare(a.At.X, b.At.X))
	})
	placed := make([]layout.Placed, len(r.pieces))
	for i, p := range r.pieces {
		placed[i] = p.Placed
	}
	return placed
}

// boxes is each region's and each finish's box on the floor, in the legend's
// order, leaving out those no grid draws; an error names one whose cells
// don't fill its box.
func (r *resolver) boxes() ([]layout.Region, []layout.Finish, error) {
	var regions []layout.Region
	var finishes []layout.Finish
	for i, m := range r.meaning {
		e := &r.extents[i]
		if e.cells == 0 {
			continue
		}
		switch m.Kind {
		case Region:
			if err := e.fault(); err != nil {
				return nil, nil, fmt.Errorf("region %q %w", m.Region, err)
			}
			regions = append(regions, layout.Region{Name: m.Region, Bounds: e.bounds(), Gather: m.Gather, Wander: m.Wander})
		case Finish:
			if err := e.fault(); err != nil {
				return nil, nil, fmt.Errorf("finish %q, %s, %w", r.chars[i], entryName(&m), err)
			}
			finishes = append(finishes, layout.Finish{Piece: m.Entry, Bounds: e.bounds(), Sorted: m.Sorted, Lead: m.Lead})
		case Floor, Blocked, Piece:
		}
	}
	return regions, finishes, nil
}

// entryName is m's catalog entry's name, or "no entry".
func entryName(m *Meaning) string {
	if m.Entry == nil {
		return "no entry"
	}
	return m.Entry.Name
}

// wallEdges is f's walls in its order, each with its door or none.
func (f *File) wallEdges() []layout.WallEdge {
	edges := make([]layout.WallEdge, len(f.Walls))
	for i, w := range f.Walls {
		edges[i] = layout.WallEdge{Region: w.Region, Side: w.Side}
		if w.HasDoor {
			edges[i].Doors = []int{w.Door}
		}
	}
	return edges
}
