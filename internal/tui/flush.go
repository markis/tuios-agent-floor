// Package tui turns the scene's pixel buffer into terminal cells.
package tui

import (
	"tuios-agent-floor/internal/scene/pix"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

const halfBlock = "▀"

// Flush writes buf into the screen's cells, two pixel rows per cell: the top
// pixel is the half block's foreground, the bottom pixel its background. At
// most rows cell rows are written, clipped to the screen. The caller calls Show.
func Flush(s tcell.Screen, buf *pix.Buffer, rows int) {
	cols, screenRows := s.Size()
	cellRows := min(buf.H()/2, rows, screenRows)
	for cy := range cellRows {
		for cx := range min(buf.W(), cols) {
			s.Put(cx, cy, halfBlock, pixelStyle(buf, cx, cy))
		}
	}
}

// pixelStyle is the style of cell (cx, cy)'s half block: its top pixel the
// foreground, its bottom one the background.
func pixelStyle(buf *pix.Buffer, cx, cy int) tcell.Style {
	return tcell.StyleDefault.Foreground(rgbColor(buf.At(cx, 2*cy))).Background(rgbColor(buf.At(cx, 2*cy+1)))
}

func rgbColor(c pix.RGB) color.Color {
	return tcell.NewRGBColor(int32(c.R), int32(c.G), int32(c.B))
}
