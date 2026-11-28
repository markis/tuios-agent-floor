// Package blueprint reads a `.layout` file, a text drawing of an office, into a
// File: its legend, its walls and its panels' grids, each grid a layer of
// characters one scene pixel each, with the stretch marks that say how it fills
// a pane.
package blueprint

import (
	"fmt"

	"tuios-office/internal/scene/art"
)

// Mark is how one column or row of a panel fills a pane.
type Mark struct {
	Kind   MarkKind // Fixed, Stretch or Tile
	Weight int      // a stretch mark's 1..9; 0 otherwise
}

// MarkKind is the way a column or row grows: not at all, by a share of the
// extra, or by whole copies of its tile.
type MarkKind int

// The marks a column or row can carry: `=`, a digit from 1 to 9, `t`.
const (
	Fixed MarkKind = iota
	Stretch
	Tile
)

// Meaning is what a legend character stands for.
type Meaning struct {
	Kind     MeaningKind    // Floor, Blocked, Piece, Region or Finish
	Entry    *art.Furniture // a Piece's or a Finish's catalog entry
	Facing   art.Facing     // a Piece's; South where the legend gives none
	Optional int            // a Piece's drop rank; 0 never drops
	OnWall   bool
	Desk     bool   // a Piece whose entry has the desk trait
	Region   string // a Region's name
	Gather   bool
	Wander   int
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

// Panel is one box of the floor, drawn as layers of one size.
type Panel struct {
	Name   string
	Cols   []Mark
	Rows   []Mark
	Layers []Grid
}

// Wall is a walled edge of a region, with at most one door.
type Wall struct {
	Region  string
	Side    art.Facing
	Door    int // a percent, where HasDoor
	HasDoor bool
}

// Frame is how the panels share the floor: side by side or stacked, in order,
// each with its weight.
type Frame struct {
	Rows    bool // stacked; false is side by side
	Panels  []string
	Weights []int
}

// File is a parsed layout.
type File struct {
	Name     string
	Legend   map[rune]Meaning
	Order    []rune // every legend character, in the order the legend writes them
	Lane     string
	Fallback string
	Walls    []Wall
	Panels   []Panel
	Frame    Frame // one panel, weight 1, where the file has no @frame
}

// LineError is a line of a layout file that is wrong.
type LineError struct {
	Line int // 1-based
	Err  error
}

func (e *LineError) Error() string { return fmt.Sprintf("%s (line %d)", e.Err, e.Line) }
func (e *LineError) Unwrap() error { return e.Err }
