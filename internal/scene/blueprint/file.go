// Package blueprint reads a `.layout` file, a text drawing of an office, into a
// File: its legend, its walls and its panels' grids, each grid a layer of
// characters one scene pixel each, with the stretch marks that say how it fills
// a pane.
package blueprint

import (
	"fmt"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)

// Mark is how one column or row of a panel fills a pane.
type Mark struct {
	Kind   MarkKind // Fixed, Stretch or Tile
	Weight int      // a stretch mark's 1..9; 0 otherwise
	// Cut is a tile mark written 'T': a last, partial copy of its tile may end
	// after it. A tile whose marks are all cuts has none.
	Cut bool
}

// MarkKind is the way a column or row grows: not at all, by a share of the
// extra, or by whole copies of its tile.
type MarkKind int

// The marks a column or row can carry: `=`, a digit from 1 to 9, `t` or `T`.
const (
	Fixed MarkKind = iota
	Stretch
	Tile
)

// Meaning is what a legend character stands for.
type Meaning struct {
	Kind      MeaningKind    // Floor, Blocked, Piece, Region or Finish
	Entry     *art.Furniture // a Piece's or a Finish's catalog entry
	Facing    art.Facing     // a Piece's; South where the legend gives none
	Optional  int            // a Piece's drop rank; 0 never drops
	OnWall    bool
	OnBand    bool   // a Piece hung on the window band, above its sill
	SortSouth bool   // a Piece agents sit on, sorting at its art's south row
	Desk      bool   // a Piece whose entry has the desk trait
	Region    string // a Region's name
	Gather    bool
	Wander    int
	Sorted    bool // a Finish that sorts among the pieces, not under everything
	Lead      int  // the rows north of its top row a sorted Finish sorts at
	// From is the least floor box a Piece or a Finish is placed on (`from
	// <w>x<h>`): it is left out where the floor is narrower or shorter. 0 is
	// any.
	From layout.Size
	// Until is the floor box from which a Piece or a Finish is left out
	// (`until <w>x<h>`): it stands only where the floor is narrower than W or
	// shorter than H, a 0 never ending it. 0x0 is no until.
	Until layout.Size
}

// MeaningKind is the kind of thing a legend character stands for.
type MeaningKind int

// The meanings a legend line can give.
const (
	Floor   MeaningKind = iota // walkable floor; "nothing here" on a furniture or second regions layer
	Blocked                    // floor nobody walks on
	Piece                      // a catalog piece, a desk among them
	Region                     // a named box
	Finish                     // a flat area drawn by an entry with the area trait
)

// Grid is one layer of a panel: Cells[row][col], each a legend character.
type Grid struct {
	Furniture bool // a furniture layer; false is a regions layer
	Cells     [][]rune
	Line      int // the file line of its first row, for errors
}

// Panel is one box of the floor, drawn as layers of one size, with pieces and
// desks placed by line.
type Panel struct {
	Name   string
	Cols   []Mark
	Rows   []Mark
	Layers []Grid
	Places []Place // in the order written
}

// Place is a piece or a desk placed by a line, `@place <char> <col> <row>`:
// as if Char stood in that cell of a furniture layer.
type Place struct {
	Char     rune
	Col, Row int // the cell, counted from 0 in the panel's drawn grid
	After    int // how many of the panel's Layers are written before it
	Line     int // the file line, from 1, for errors
	// Number is the piece's place in the file's piece order, under
	// `@pieces numbered`: 1 or more; 0 where the line gives none.
	Number int
}

// Wall is a walled edge of a region, with at most one door.
type Wall struct {
	Region  string
	Side    art.Facing
	Door    int // a percent, where HasDoor
	HasDoor bool
}

// Frame is how the panels share the floor: side by side or stacked, in order,
// each with its weight or its percent.
type Frame struct {
	Rows    bool // stacked; false is side by side
	Panels  []string
	Weights []int // each panel's weight, 1..9; 0 for a panel with a percent
	// Percents is each panel's share of the frame's box along its axis as a
	// percent, 1..99, where it is written <panel>:<n>%; 0 for a panel with a
	// weight. Nil where no panel has one.
	Percents []int
}

// percent is the percent of the frame's i'th panel; 0 where it has a weight.
func (fr *Frame) percent(i int) int {
	if i < len(fr.Percents) {
		return fr.Percents[i]
	}
	return 0
}

// DeskOrder is how a file numbers its desks (`@desks`).
type DeskOrder int

// The orders `@desks drawn`, `@desks written` and `@desks pods` give.
const (
	// DesksDrawn numbers the desks by where they stand once the file is
	// stretched to the pane: top to bottom, then left to right.
	DesksDrawn DeskOrder = iota
	// DesksWritten numbers them in the order the furniture is written, as the
	// pieces are ordered: block by block, then top to bottom and left to right.
	DesksWritten
	// DesksByPod numbers them tile copy by tile copy, in two groups: whole pods
	// and the row at the foot first, then the part-pods at the east edge. The
	// copies whole along the columns, whole or partial along the rows, go top
	// to bottom, then left to right by where each starts; then those partial
	// along the columns, top to bottom, the one partial along both last.
	// Within a copy the desks go as written; the desks in no tile come after
	// all, as written.
	DesksByPod
)

// Exact is a drawing for one pane (`@exact <w>x<h> <layout>`): on a pane whose
// floor box is Size, the layout called Layout is tried first.
type Exact struct {
	Size   layout.Size
	Layout string
	Line   int // the file line, from 1, for errors
}

// File is a parsed layout.
type File struct {
	Name   string
	Legend map[rune]Meaning
	Order  []rune // every legend character, in the order the legend writes them
	Lane   string
	// LaneShare is the lane's height as a percent of the floor's, 1 to 99
	// (`@lane <region> <n>%`): never fewer rows than drawn. 0 is its drawn
	// height.
	LaneShare int
	Fallback  string
	Walls     []Wall
	Panels    []Panel
	Frame     Frame // one panel, weight 1, where the file has no @frame
	// Apron says the grids draw the carpet apron above the floor: their first
	// apronRows rows are the apron's, the floor's first row after them.
	Apron bool
	// Desks is how the desks are numbered: DesksDrawn where the file gives no
	// @desks.
	Desks DeskOrder
	// Exacts is the file's drawings for one pane each, in the order written.
	Exacts []Exact
	// PiecesNumbered orders the pieces placed by @place lines by the numbers
	// the lines give, across panels (`@pieces numbered`); the pieces of
	// furniture layers come after them, as written.
	PiecesNumbered bool
	// pack is the pack Parse read the file against: the legend's entries are
	// its catalog's, and the floors Resolve makes carry it.
	pack *art.Pack
}

// LineError is a line of a layout file that is wrong.
type LineError struct {
	Line int // 1-based
	Err  error
}

func (e *LineError) Error() string { return fmt.Sprintf("%s (line %d)", e.Err, e.Line) }
func (e *LineError) Unwrap() error { return e.Err }
