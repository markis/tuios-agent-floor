package layout

import "tuios-office/internal/scene/art"

// What the external tests ask of a built office that its readers do not.

// CheckContract is s.checkContract: the first thing s lacks that its readers
// rely on.
func CheckContract(s *Scene) error { return s.checkContract() }

// CutOff is the walkable cells of s no walk from its door reaches.
func CutOff(s *Scene) []Point { return unreachableWalkableCells(s.Walkable, s.DoorThreshold) }

// SouthSeatRoutable reports whether d, a desk of s, has an approach to its South
// seat: the guard's question, where a North desk retreats.
func SouthSeatRoutable(s *Scene, d HomeDesk) bool {
	return deskRoutable(art.Bundled(), d.At, art.South, s.Inner, s.Walkable, s.Reachable)
}

// Digest is digest(s), the golden records' text of s, which layouttest.Digest
// copies for the tests of other packages and is held to.
func Digest(s *Scene) string { return digest(s) }

// GoldenPanes is the golden record's viewports, which layouttest's panes restate.
func GoldenPanes() []Viewport { return goldenViewports() }

// SweepPanes is the sweep's viewports, which layouttest's panes restate.
func SweepPanes() []Viewport { return sweepViewports() }

// The room's unexported constants, which the office theme's [room] restates
// and TestTheOfficeRoomIsTodaysGeometry holds it to.
const (
	WallDepthPct             = wallDepthPct
	PostW                    = postW
	FirstWindowX             = firstWindowX
	WindowEdgeMargin         = windowEdgeMargin
	FrameW                   = frameW
	TransomPct               = transomPct
	DoorThresholdClearancePx = doorThresholdClearancePx
	ClockW                   = clockW
	ClockH                   = clockH
	ClockY                   = clockY
	NoticeBoardSill          = noticeBoardSill
	NoticeBoardGap           = noticeBoardGap
	SeatedZOff               = seatedZOff
)
