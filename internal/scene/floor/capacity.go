package floor

import (
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/layout"
)

// maxPixels is the largest viewport a sweep lays out, past any a painter is asked
// for: the app clamps a terminal to 1000 by 400 cells, which is 800,000 pixels.
// A screen that claims to be larger is not laid out at all. A layout file bounds
// only each side of its floor (1024 pixels), and laying a floor out takes time and
// memory in proportion to its area.
const maxPixels = 1 << 20

// Capacities is how many desks each floor has on a screen of v, the whole area
// the office is drawn on (cols by 2*rows pixels, the footer's row left out),
// under the layout called name, "" for none chosen, which is the layout office,
// resolved against pack, the engine's (blueprint.Scene): 0 where no office
// fits, and never more than most, where that is above 0.
//
// It lays every floor out, about 10 ms at 226x148 and 150 ms at 1000x800, and
// keeps none of the layouts: the engine's few are for the floors it draws. It is
// for a screen's change of size, not for every frame (Sweep).
func Capacities(pack *art.Pack, v layout.Viewport, most int, name string) [agent.MaxFloors]int {
	var caps [agent.MaxFloors]int
	if !drawable(v) {
		return caps
	}
	for i := range caps {
		s, ok := blueprint.Scene(pack, name, v, i, nil)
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

// drawable reports whether v is a viewport a painter can be asked for: no inset
// below 0, no side of 0 or less, and no more than maxPixels. No layout is asked
// for on any other, so it seats no one, whatever a layout would make of it.
func drawable(v layout.Viewport) bool {
	in := v.Insets
	if min(in.Top, in.Right, in.Bottom, in.Left) < 0 || min(v.Size.W, v.Size.H) <= 0 {
		return false
	}
	return v.Size.W <= maxPixels/v.Size.H
}

// Sweep is Capacities remembered: a frame of the last one's pack, size and
// layout computes none. The zero Sweep remembers nothing. One goroutine uses it
// at a time.
type Sweep struct {
	swept bool
	pack  *art.Pack
	view  layout.Viewport
	most  int
	name  string
	caps  [agent.MaxFloors]int
}

// Capacities is Capacities(pack, v, most, name), and whether it was computed:
// false where it is what the last call returned, which is already published.
func (s *Sweep) Capacities(pack *art.Pack, v layout.Viewport, most int, name string) ([agent.MaxFloors]int, bool) {
	if s.swept && s.pack == pack && s.view == v && s.most == most && s.name == name {
		return s.caps, false
	}
	*s = Sweep{swept: true, pack: pack, view: v, most: most, name: name, caps: Capacities(pack, v, most, name)}
	return s.caps, true
}
