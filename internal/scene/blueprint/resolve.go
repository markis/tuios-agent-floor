package blueprint

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"tuios-agent-floor/internal/scene/layout"
)

// Resolving a file at a pane size: each panel takes its box of the floor, each
// axis of each panel stretches and tiles to fill its box, and every grid cell
// lands where its column and its row do.

// maxSide is the widest and tallest floor box a file resolves on. The app
// clamps a terminal to 1000 by 400 cells, so no pane is over 1000 by 800
// pixels.
const maxSide = 1024

// MaxSide is maxSide for the commands that say why a pane has no office: one
// whose floor box is wider or taller lays out none under any layout.
const MaxSide = maxSide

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
	errFrameShape = errors.New("@frame names each panel once, each with a weight from 1 to 9 or a percent from 1 to 99, " +
		"the percents under 100 together and a panel at least with a weight")
	errPanelShape = errors.New("a panel has marks on both axes, and each of its grids a row for each row mark and a cell for each column mark")
	errBadMark    = errors.New("is no mark: '=', a stretch of weight 1 to 9, 't' or 'T'")
	errAxisBare   = errors.New("has no stretch mark: each axis of each panel has one")
	errUnknown    = errors.New("is not in the legend")
	errWrongLayer = errors.New("a regions layer holds no piece, and a furniture layer only pieces and floor")
	errNotFilled  = errors.New("is not one filled rectangle at this size")
	errTooMany    = fmt.Errorf("the tiles copy over %d desks and pieces", maxPlaced)
	errTooBlocked = fmt.Errorf("the tiles copy over %d blocked boxes", maxBlocked)
	errApronShape = errors.New("with @apron, a panel that holds the apron has more than") // the apron's rows, counted where it is said
	errPlaced     = errors.New("is no piece or desk in a cell of its panel")
	errLaneGrows  = errors.New("with @lane's share, the lane is drawn in fixed rows one after another, in panels side by side")
)

// MinSize is the smallest floor box f fits: each panel's drawn size, summed
// along the frame and the largest across it, less the apron's rows, which lie
// above the floor box, where f draws the apron. Where a panel takes a percent,
// the size along the frame is the least from which every larger one gives each
// panel its drawn size (leastAlong); where the lane takes a share, the height
// is the least from which each panel's other rows keep their drawn size as the
// lane grows (leastHeight).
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
	along = f.leastAlong(along)
	drawn := layout.Size{W: along, H: across}
	if f.Frame.Rows {
		drawn = layout.Size{W: across, H: along}
	}
	if f.Apron {
		drawn.H = max(drawn.H-f.apronRows(), 0)
	}
	drawn.H = f.leastHeight(drawn.H)
	return drawn
}

// laneRun is the rows of a panel a regions layer draws the lane in: the first
// and how many, none where the panel draws no lane.
type laneRun struct{ first, n int }

// laneRows is the rows of p a regions layer draws the lane in; false where
// they are not one run of fixed rows.
func (f *File) laneRows(p *Panel) (laneRun, bool) {
	lane := laneCharOf(f)
	run := laneRun{first: -1}
	for r := range p.Rows {
		if !drawsRow(p, lane, r) {
			continue
		}
		if run.first < 0 {
			run.first = r
		}
		if r != run.first+run.n || p.Rows[r].Kind != Fixed {
			return laneRun{}, false
		}
		run.n++
	}
	run.first = max(run.first, 0)
	return run, true
}

// laneGrowth is the rows a lane drawn n rows tall gains on a floor h tall:
// up to its share of h, never fewer than drawn.
func (f *File) laneGrowth(h, n int) int {
	if f.LaneShare == 0 || n == 0 {
		return 0
	}
	return max(h*f.LaneShare/100-n, 0)
}

// leastHeight is the least floor height from h on at which each panel that
// draws the lane, its lane grown, keeps its other rows' drawn height (as the
// lane's share grows by at most a row a row of floor, every taller floor does
// too); h where the lane takes no share, or the lane can't grow (laidOut says
// why).
func (f *File) leastHeight(h int) int {
	if f.LaneShare == 0 || f.Frame.Rows {
		return h
	}
	apron := 0
	if f.Apron {
		apron = f.apronRows()
	}
	least := h
	for i := range f.Panels {
		p := &f.Panels[i]
		run, ok := f.laneRows(p)
		if !ok || run.n == 0 {
			continue
		}
		for least <= maxSide && least+apron-f.laneGrowth(least, run.n) < len(p.Rows) {
			least++
		}
	}
	return least
}

// leastAlong is the least length of the frame's box along its axis from which,
// at every length up to the largest a floor can be, each panel's share holds
// its drawn size (frameFits): drawn, the panels' drawn sizes summed, where no
// panel takes a percent, as every length from it on then does. With percents
// what the panels with a weight are left need not grow with the box (at 94 a
// frame of 30% and 29% leaves 39, at 93 40), so a length that fits below a
// longer one that doesn't is no least.
func (f *File) leastAlong(drawn int) int {
	if !slices.ContainsFunc(f.Frame.Percents, func(n int) bool { return n > 0 }) {
		return drawn
	}
	order, err := f.framed()
	if err != nil {
		return drawn
	}
	top := maxSide
	if f.Apron && f.Frame.Rows {
		top += f.apronRows()
	}
	for along := top; along >= drawn; along-- {
		if !f.frameFits(order, along) {
			return along + 1
		}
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
	if f.pack == nil {
		return nil, errNoPack
	}
	box, ok := layout.FloorBoxIn(f.pack.Room(), v)
	if !ok {
		return nil, errNoOffice
	}
	laid, err := f.laid(box)
	if err != nil {
		return nil, err
	}
	r, err := gathered(f, laid, box)
	if err != nil {
		return nil, err
	}
	regions, finishes, err := r.boxes()
	if err != nil {
		return nil, err
	}
	fl := &layout.Floor{
		// The pack Parse resolved the entries in.
		Pack:     f.pack,
		Viewport: v,
		Desks:    r.sortedDesks(f.Desks),
		Pieces:   r.sortedPieces(f.PiecesNumbered),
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
	floorH := box.H
	if f.Apron {
		apron := f.apronRows()
		box.Y, box.H = box.Y-apron, box.H+apron
	}
	return f.laidOut(order, box, floorH)
}

// gathered is what the grids of f's panels, laid out on the floor box, hold.
func gathered(f *File, laid []laidPanel, floor layout.Bounds) (*resolver, error) {
	r := newResolver(f, floor)
	for i := range laid {
		if err := r.panel(&laid[i]); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// framed is the index in f.Panels of each panel its frame names, in the
// frame's order, each panel checked to have marks on both axes and grids of
// their size, the frame to share the floor out (sharesOut).
func (f *File) framed() ([]int, error) {
	fr := f.Frame
	if !fr.sharesOut(len(f.Panels)) {
		return nil, errFrameShape
	}
	order := make([]int, len(fr.Panels))
	for i, name := range fr.Panels {
		k := slices.IndexFunc(f.Panels, func(p Panel) bool { return p.Name == name })
		if k < 0 || slices.Contains(order[:i], k) {
			return nil, errFrameShape
		}
		order[i] = k
		if err := f.Panels[k].checkShape(); err != nil {
			return nil, err
		}
		if holds := !fr.Rows || i == 0; f.Apron && holds && !f.Panels[k].holdsTheApron(f.apronRows()) {
			apron := f.apronRows()
			return nil, fmt.Errorf("panel %s: %w %d rows, the first %d fixed", f.Panels[k].Name, errApronShape, apron, apron)
		}
	}
	return order, nil
}

// sharesOut reports whether fr names n panels, each with a weight from 1 to 9
// or a percent from 1 to 99, the percents under 100 together and a panel at
// least with a weight.
func (fr *Frame) sharesOut(n int) bool {
	if n == 0 || len(fr.Panels) != n || len(fr.Weights) != n || (fr.Percents != nil && len(fr.Percents) != n) {
		return false
	}
	percents, weighted := 0, false
	for i, w := range fr.Weights {
		switch pct := fr.percent(i); {
		case pct == 0 && w >= 1 && w <= 9:
			weighted = true
		case w == 0 && pct >= 1 && pct <= 99:
			percents += pct
		default:
			return false
		}
	}
	return percents < 100 && weighted
}

// holdsTheApron reports whether p can hold an apron of rows rows: it has more
// rows than the apron's, and the apron's are fixed.
func (p *Panel) holdsTheApron(rows int) bool {
	return len(p.Rows) > rows && !slices.ContainsFunc(p.Rows[:rows], func(m Mark) bool { return m.Kind != Fixed })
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
	// tiled marks a line of a tile, whose first copy starts at origin. A tile's
	// last copy may be partial: its lines up to the cut have a copy more than
	// those after it. whole is how many of the tile's copies are whole, so a
	// copy from whole on is the partial one.
	tiled         bool
	origin, whole int
}

// end is past the last of the line's copies.
func (l line) end() int { return l.start + (l.copies-1)*l.period + l.width }

// span is how many columns or rows the line covers, its copies together.
func (l line) span() int { return l.copies * l.width }

// axis is where each drawn line of a panel's axis lands.
type axis []line

// visit calls fn for each copy of each line in the order they land, with where
// it starts and how wide it is: a tile's lines a copy at a time, its partial
// copy, the lines up to its cut, last. A tile's first line has the most copies.
func (a axis) visit(fn func(i, start, width int)) {
	for i := 0; i < len(a); {
		l := a[i]
		if !l.tiled {
			fn(i, l.start, l.width)
			i++
			continue
		}
		n := min(l.period, len(a)-i)
		for k := range l.copies {
			for o := range n {
				if k < a[i+o].copies {
					fn(i+o, a[i+o].start+k*l.period, 1)
				}
			}
		}
		i += n
	}
}

// stretched is marks filling size, as "How a panel fills its box" says: tiles
// take whole copies first; then, tile by tile, a partial copy up to the
// furthest of its cuts that fits in what is left; then the stretch marks share
// what is left by weight.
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
	partial := make([]int, len(tiles))
	for i, cuts := range cutsOf(marks) {
		for _, c := range cuts {
			if c <= left {
				partial[i] = c
			}
		}
		left -= partial[i]
	}
	shares := shareOut(left, weights)
	a := make(axis, len(marks))
	start, tile, share := 0, 0, 0
	for i := 0; i < len(marks); {
		width := 1
		switch marks[i].Kind {
		case Tile:
			n, length, cut := copies[tile], tiles[tile], partial[tile]
			for o := range length {
				l := line{start: start + o, width: 1, copies: n, period: length, tiled: true, origin: start, whole: n}
				if o < cut {
					l.copies++
				}
				a[i+o] = l
			}
			start += n*length + cut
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

// cutsOf is, for each tile, each maximal run of tile marks in order, the
// lengths its partial copy may have, ascending: one after each of its cuts but
// its last mark, none where every mark of the run is a cut.
func cutsOf(marks []Mark) [][]int {
	var cuts [][]int
	for i := 0; i < len(marks); i++ {
		if marks[i].Kind != Tile {
			continue
		}
		start, plain := i, false
		for ; i < len(marks) && marks[i].Kind == Tile; i++ {
			plain = plain || !marks[i].Cut
		}
		var run []int
		for o := range i - 1 - start {
			if plain && marks[start+o].Cut {
				run = append(run, o+1)
			}
		}
		cuts = append(cuts, run)
		i--
	}
	return cuts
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
// along the frame each takes its size (frameSizes), across it the whole floor,
// a lane with a share grown on a floor floorH tall (laneRowsLaid). The first
// panel's corner is the floor box's. It is an error where a panel's size is
// under its drawn size.
func (f *File) laidOut(order []int, box layout.Bounds, floorH int) ([]laidPanel, error) {
	stacked := f.Frame.Rows
	along, across := box.W, box.H
	if stacked {
		along, across = box.H, box.W
	}
	sizes, ok := f.frameSizes(order, along)
	if !ok {
		return nil, fmt.Errorf("the frame's box, %d along its axis, %w: a panel's share is under its drawn size", along, errTooSmall)
	}
	laid := make([]laidPanel, len(order))
	offset := 0
	for i, k := range order {
		p := &f.Panels[k]
		size := sizes[i]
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
		if lp.rows, err = f.laneRowsLaid(p, h, floorH); err != nil {
			return nil, fmt.Errorf("panel %s's rows: %w", p.Name, err)
		}
		laid[i] = lp
	}
	return laid, nil
}

// laneRowsLaid is p's rows filling h, on a floor floorH tall: where p draws a
// lane with a share, the lane's first row is as many rows taller as the lane
// gains (laneGrowth), and the rest of the rows stretch and tile in what is
// left, so the rows below it keep their place from the foot.
func (f *File) laneRowsLaid(p *Panel, h, floorH int) (axis, error) {
	if f.LaneShare == 0 {
		return stretched(p.Rows, h)
	}
	run, ok := f.laneRows(p)
	if !ok || (run.n > 0 && f.Frame.Rows) {
		return nil, errLaneGrows
	}
	grow := f.laneGrowth(floorH, run.n)
	if h-grow < len(p.Rows) {
		return nil, fmt.Errorf("%d rows, the lane's %d more taken, %w, %d", h, grow, errTooSmall, len(p.Rows))
	}
	a, err := stretched(p.Rows, h-grow)
	if err != nil || grow == 0 {
		return a, err
	}
	a[run.first].width += grow
	for i := run.first + 1; i < len(a); i++ {
		a[i].start += grow
		if a[i].tiled {
			a[i].origin += grow
		}
	}
	return a, nil
}

// frameFits reports whether a frame's box along long gives each panel its
// drawn size: a panel with a percent floor(along * percent / 100) of it, the
// panels with a weight what those leave.
func (f *File) frameFits(order []int, along int) bool {
	rest, drawn := along, 0
	for i, k := range order {
		d := f.Panels[k].drawnAlong(f.Frame.Rows)
		pct := f.Frame.percent(i)
		if pct == 0 {
			drawn += d
			continue
		}
		if along*pct/100 < d {
			return false
		}
		rest -= along * pct / 100
	}
	return rest >= drawn
}

// frameSizes is each panel's size along a frame's box along long, in the
// frame's order: a panel with a percent floor(along * percent / 100), and each
// with a weight its drawn size and a share, by weight, of what the panels with
// a percent and the drawn sizes leave. False where that is not each panel's
// drawn size at least (frameFits).
func (f *File) frameSizes(order []int, along int) ([]int, bool) {
	if !f.frameFits(order, along) {
		return nil, false
	}
	rest, drawn := along, 0
	var weights []int
	for i, k := range order {
		if pct := f.Frame.percent(i); pct > 0 {
			rest -= along * pct / 100
			continue
		}
		drawn += f.Panels[k].drawnAlong(f.Frame.Rows)
		weights = append(weights, f.Frame.Weights[i])
	}
	shares := shareOut(rest-drawn, weights)
	sizes := make([]int, len(order))
	for i, k := range order {
		if pct := f.Frame.percent(i); pct > 0 {
			sizes[i] = along * pct / 100
			continue
		}
		sizes[i], shares = f.Panels[k].drawnAlong(f.Frame.Rows)+shares[0], shares[1:]
	}
	return sizes, true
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
	block  int
	number int // its @place line's number, under @pieces numbered; 0 where none
	layout.Placed
}

// standsOn reports whether m, a piece or a finish, stands on a floor box
// floor: at least its From, and narrower or shorter than its Until, where it
// has one.
func (m *Meaning) standsOn(floor layout.Bounds) bool {
	until := m.Until == layout.Size{} || floor.W < m.Until.W || floor.H < m.Until.H
	return floor.W >= m.From.W && floor.H >= m.From.H && until
}

// desk is a desk and the block of furniture it is written in; where it stands
// in a tile, on either axis, the corner of its copy (where the copy starts on
// each axis it is tiled on, the panel's edge on the other) and the group of
// its copy that @desks pods numbers it in.
type desk struct {
	block  int
	group  podGroup
	copyAt layout.Point
	layout.HomeDesk
}

// podGroup is which of @desks pods' groups a desk is numbered in, in their
// order: whole pods and the row at the foot first, then the part-pods at the
// east edge, their corner last; the desks in no tile after all.
type podGroup int

// The groups of @desks pods.
const (
	podWhole    podGroup = iota // a copy whole along the columns, whole or partial along the rows
	podEastPart                 // a copy partial along the columns, whole along the rows
	podCorner                   // a copy partial along both
	podUntiled                  // no tile on either axis
)

// podGroupOf is the group of the desk at copy k of col and copy j of row.
func podGroupOf(col, row line, k, j int) podGroup {
	eastPart, footPart := col.tiled && k >= col.whole, row.tiled && j >= row.whole
	switch {
	case !col.tiled && !row.tiled:
		return podUntiled
	case eastPart && footPart:
		return podCorner
	case eastPart:
		return podEastPart
	}
	return podWhole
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
	floor   layout.Bounds // the floor box, which a piece's From is held against
}

// newResolver is a resolver for f's legend, in the legend's order: File.Order,
// then any character the legend has that Order lacks, by value; on the floor
// box floor.
func newResolver(f *File, floor layout.Bounds) *resolver {
	r := &resolver{other: map[rune]int{}, floor: floor}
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
	return r.place(&r.meaning[i], block, pl.Number, p, p.cols[pl.Col], p.rows[pl.Row])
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
			case Finish:
				if r.meaning[i].standsOn(r.floor) {
					r.addCells(&r.extents[i], p, at, cells[c0], row, c0, c1, earlier)
				}
			case Region:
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
// else cell by cell, those it has left out. A run's columns reach as far east
// as the furthest of them: a tile's partial copy takes its first columns past
// the copies of its last.
func (r *resolver) addCells(e *extent, p *laidPanel, rowAt line, c rune, row, c0, c1 int, earlier []*Grid) {
	if len(earlier) == 0 {
		cells, end := 0, 0
		for col := c0; col < c1; col++ {
			cells += p.cols[col].span()
			end = max(end, p.cols[col].end())
		}
		e.add(p.x+p.cols[c0].start, p.y+rowAt.start, p.x+end, p.y+rowAt.end(), cells*rowAt.span())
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
					if err := r.place(&r.meaning[i], block, 0, p, p.cols[col], p.rows[row]); err != nil {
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
// of each; a piece on the wall or the band at the copies of its column alone;
// nowhere, a piece the floor box is out of its range for (standsOn). block is
// the block of furniture it is written in, number its @place line's number.
func (r *resolver) place(m *Meaning, block, number int, p *laidPanel, col, row line) error {
	if !m.standsOn(r.floor) {
		return nil
	}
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
				d := desk{block: block, group: podGroupOf(col, row, k, j), copyAt: layout.Point{X: p.x, Y: p.y}, At: at, Facing: m.Facing}
				if col.tiled {
					d.copyAt.X += col.origin + k*col.period
				}
				if row.tiled {
					d.copyAt.Y += row.origin + j*row.period
				}
				r.desks = append(r.desks, d)
				continue
			}
			placed := layout.Placed{
				Piece: m.Entry, At: at, Facing: m.Facing, Optional: m.Optional,
				OnWall: m.OnWall, OnBand: m.OnBand, SortSouth: m.SortSouth,
			}
			r.pieces = append(r.pieces, piece{block, number, placed})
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

// sortedDesks is the desks in order: drawn, top to bottom, then left to
// right; written, by the order of their blocks of furniture first; by pod,
// group by group (podGroup), and within a group copy by copy, top to bottom
// then left to right, each copy's desks as written; the desks in no tile as
// written.
func (r *resolver) sortedDesks(order DeskOrder) []layout.HomeDesk {
	slices.SortStableFunc(r.desks, func(a, b desk) int {
		drawn := cmp.Or(cmp.Compare(a.At.Y, b.At.Y), cmp.Compare(a.At.X, b.At.X))
		switch order {
		case DesksWritten:
			return cmp.Or(cmp.Compare(a.block, b.block), drawn)
		case DesksByPod:
			written := cmp.Or(cmp.Compare(a.block, b.block), drawn)
			switch {
			case a.group != b.group:
				return cmp.Compare(a.group, b.group)
			case a.group == podUntiled:
				return written
			}
			return cmp.Or(cmp.Compare(a.copyAt.Y, b.copyAt.Y), cmp.Compare(a.copyAt.X, b.copyAt.X), written)
		case DesksDrawn:
		}
		return drawn
	})
	desks := make([]layout.HomeDesk, len(r.desks))
	for i, d := range r.desks {
		desks[i] = d.HomeDesk
	}
	return desks
}

// sortedPieces is the pieces by the order of their blocks of furniture, then
// top to bottom, then left to right; numbered, those placed by numbered @place
// lines first, by number.
func (r *resolver) sortedPieces(numbered bool) []layout.Placed {
	rank := func(p piece) int {
		if !numbered || p.number == 0 {
			return math.MaxInt
		}
		return p.number
	}
	slices.SortStableFunc(r.pieces, func(a, b piece) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.block, b.block), cmp.Compare(a.At.Y, b.At.Y), cmp.Compare(a.At.X, b.At.X))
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
