package text

import (
	"strconv"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/theme"
)

// Indicator is the floor indicator naming place's floor over s's elevator: its
// number between the arrows up and down, each hollow and dim where no floor is its
// way, centered on the door in the whole cell row above it, bold on the plate
// every badge sits on.
func Indicator(s *layout.Scene, place Place, th *theme.Theme) Run {
	up, upInk := NoUp, th.UI.TooltipDim
	if place.Index+1 < place.Floors {
		up, upInk = Up, th.UI.NeonBrand
	}
	down, downInk := NoDown, th.UI.TooltipDim
	if place.Index > 0 {
		down, downInk = Down, th.UI.NeonBrand
	}
	return Run{
		At:    layout.Point{X: s.Door.X + layout.ElevatorW/2, Y: layout.FloorIndicatorRows(s.Door.Y, s.Inner.Y).Start},
		Align: Center,
		Spans: []Span{
			{Icon: up, Ink: upInk},
			{Text: " F" + strconv.Itoa(place.Index+1) + " ", Ink: th.UI.NeonBrand},
			{Icon: down, Ink: downInk},
		},
		Plate: new(th.UI.TooltipBg),
		Bold:  true,
	}
}

// Signs are the room's signs over s, in paint order: b's lines on its board, then
// the floor indicator naming place's floor over its elevator.
func Signs(b *Board, s *layout.Scene, place Place, th *theme.Theme) []Run {
	return append(b.Runs(th, s.Board()), Indicator(s, place, th))
}
