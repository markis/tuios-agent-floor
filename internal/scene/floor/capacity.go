package floor

import (
	"tuios-office/internal/agent"
	"tuios-office/internal/scene/blueprint"
	"tuios-office/internal/scene/layout"
)

// maxPixels is the largest viewport a sweep lays out, past any a painter is asked
// for: the app clamps a terminal to 1000 by 400 cells, which is 800,000 pixels.
// Laying out today's office has no bound of its own, so a screen that claims to
// be larger would take it minutes, or all the memory there is.
const maxPixels = 1 << 20

// Capacities is how many desks each floor has on a screen of v, the whole area
// the office is drawn on (cols by 2*rows pixels, the footer's row left out),
// under the layout called name, "" for none chosen, which is the layout office
// (blueprint.Scene): 0 where no office fits, and never more than most, where that
// is above 0.
//
// It lays every floor out, about 5 ms at 226x148 and 150 ms at 1000x800, and
// keeps none of the layouts: the engine's few are for the floors it draws. It is
// for a screen's change of size, not for every frame (Sweep).
func Capacities(v layout.Viewport, most int, name string) [agent.MaxFloors]int {
	var caps [agent.MaxFloors]int
	if !drawable(v) {
		return caps
	}
	for i := range caps {
		s, ok := blueprint.Scene(name, v, i, nil)
		if !ok {
			continue
		}
		caps[i] = len(s.HomeDesks)
		if most > 0 {
			caps[i] = min(caps[i], most)
		}
	}
	return caps
}

// drawable reports whether v is a viewport a painter can be asked for. On any
// other, laying out today's office may panic (an inset below 0 puts the floor
// outside its own buffer) or not end (a size no screen has), so no layout is
// asked for there. What is left of its panic is a layout bug, which no viewport
// is known to reach.
func drawable(v layout.Viewport) bool {
	in := v.Insets
	if min(in.Top, in.Right, in.Bottom, in.Left) < 0 || min(v.Size.W, v.Size.H) <= 0 {
		return false
	}
	return v.Size.W <= maxPixels/v.Size.H
}

// Sweep is Capacities remembered: a frame of the last one's size and layout
// computes none. The zero Sweep remembers nothing. One goroutine uses it at a
// time.
type Sweep struct {
	swept bool
	view  layout.Viewport
	most  int
	name  string
	caps  [agent.MaxFloors]int
}

// Capacities is Capacities(v, most, name), and whether it was computed: false
// where it is what the last call returned, which is already published.
func (s *Sweep) Capacities(v layout.Viewport, most int, name string) ([agent.MaxFloors]int, bool) {
	if s.swept && s.view == v && s.most == most && s.name == name {
		return s.caps, false
	}
	*s = Sweep{swept: true, view: v, most: most, name: name, caps: Capacities(v, most, name)}
	return s.caps, true
}
