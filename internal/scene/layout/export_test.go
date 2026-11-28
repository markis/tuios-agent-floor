package layout

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/world/worldtest"
)

// What the external tests ask of a built office that its readers do not.

// CheckContract is s.checkContract: the first thing s lacks that its readers
// rely on.
func CheckContract(s *Scene) error { return s.checkContract() }

// CutOff is the walkable cells of s no walk from its door reaches.
func CutOff(s *Scene) []Point { return unreachableWalkableCells(s.Walkable, s.DoorThreshold) }

// SouthSeatRoutable reports whether d, a desk of s, has an approach to its South
// seat: the guard's question, where a North desk retreats.
func SouthSeatRoutable(s *Scene, d HomeDesk) bool {
	return deskRoutable(worldtest.Office().Pack, d.At, art.South, s.Inner, s.Walkable, s.Reachable)
}

// Digest is digest(s), the golden records' text of s, which layouttest.Digest
// copies for the tests of other packages and is held to.
func Digest(s *Scene) string { return digest(s) }

// GoldenPanes is the golden record's viewports, which layouttest's panes restate.
func GoldenPanes() []Viewport { return goldenViewports() }

// SweepPanes is the sweep's viewports, which layouttest's panes restate.
func SweepPanes() []Viewport { return sweepViewports() }

// Today's room, as the constants it was before the office theme's [room] held
// it: TestTheOfficeRoomIsTodaysGeometry holds the room to them. Nothing but the
// tests reads them; the office reads its pack's room.
const (
	WallBandToTopMargin = 4

	WallDepthPct = 30
	TrimH        = 1

	WindowTop        = 1
	WindowW          = 22
	PostW            = 3
	FirstWindowX     = 3
	WindowEdgeMargin = 2
	FrameW           = 1

	NeonPanelX      = 1
	NeonPanelY      = 1
	NeonPanelW      = 30
	NeonPanelH      = 8
	NeonPanelBorder = 1
	NeonPanelInnerW = NeonPanelW - 2*NeonPanelBorder
	NeonPanelInnerH = NeonPanelH - 2*NeonPanelBorder
	NeonDoorWallW   = NeonPanelX + NeonPanelW + WindowW + WindowEdgeMargin

	ElevatorW                = 16
	ElevatorH                = 14
	DoorThresholdClearancePx = 4

	ClockW = 7
	ClockH = 7
	ClockY = 1

	NoticeBoardSill = 2
	NoticeBoardGap  = 1

	DeskWalkYOff        = 4
	DeskWalkYOffBack    = WalkingYOff
	WalkingYOff         = 12
	SeatRenderYOff      = 7
	SeatedZOff          = 2
	ScreenGlassColStart = 4
	ScreenGlassColEnd   = 9
	CharacterSpriteW    = 8
	CharacterSpriteH    = 12
	DeskW               = 10
)

// TransomPct is where the office theme's window part crosses a window with its
// transom, which the tests' windows are framed by.
const TransomPct = 70

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }
