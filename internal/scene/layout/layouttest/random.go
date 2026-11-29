// Package layouttest makes floors for the tests of what reads a built office:
// random ones, each from a seed, for the tests that hold layout.Build and its
// readers to never breaking.
package layouttest

import (
	"fmt"
	"maps"
	"slices"
	"sync"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// Viewports is the panes RandomFloor lays its floors on.
var Viewports = []layout.Viewport{
	layout.Full(120, 90),
	layout.Full(120, 60),
	layout.Full(168, 116),
	layout.Full(226, 150),
	{Size: layout.Size{W: 226, H: 150}, Insets: layout.Insets{Top: 2, Right: 3, Bottom: 2, Left: 3}},
}

// pane is what a floor on one of Viewports is drawn within: its inner area and
// its floor, from the top margin down.
type pane struct {
	viewport     layout.Viewport
	inner, floor layout.Bounds
}

// panes is each of Viewports as a pane. Today's office on it, laid out from the
// office pack, gives its top margin, the floor's first row, which Build finds as
// Compute does.
var panes = sync.OnceValue(func() []*pane {
	out := make([]*pane, 0, len(Viewports))
	for _, v := range Viewports {
		s, ok := layout.Compute(worldtest.Office().Pack, v, nil, 0)
		if !ok {
			panic(fmt.Sprintf("layouttest: today's office does not lay out on %v", v))
		}
		floor := layout.Bounds{X: s.Inner.X, Y: s.TopMargin, W: s.Inner.W, H: s.Inner.Bottom() - s.TopMargin}
		out = append(out, &pane{v, s.Inner, floor})
	}
	return out
})

// catalog is the office pack's catalog's entries, each list sorted by name:
// every entry; those a floor places as a piece, which Check takes (no desk, no
// area, no seat with no art of its own); those agents rest at, a stop or a
// body; and those a floor lays as a finish.
type catalog struct{ all, pieces, rests, finishes []*art.Furniture }

var entries = sync.OnceValue(func() catalog {
	cat := worldtest.Office().Pack.Catalog()
	var c catalog
	for _, name := range slices.Sorted(maps.Keys(cat)) {
		e := cat[name]
		c.all = append(c.all, e)
		rest := isStop(e) || len(e.Seats) > 0
		switch {
		case e.Has(art.TraitArea):
			c.finishes = append(c.finishes, e)
		case e.Has(art.TraitDesk), isStop(e) && len(e.Seats) == 0 && !e.HasArt():
		case rest:
			c.pieces = append(c.pieces, e)
			c.rests = append(c.rests, e)
		default:
			c.pieces = append(c.pieces, e)
		}
	}
	return c
})

func isStop(e *art.Furniture) bool { return e.DwellMS != [2]int{} }

// draws is a seeded run of draws.
type draws struct{ s *rng.Stream }

// n is a draw in [0, k).
func (d draws) n(k int) int { return rng.Spread(d.s.Draw(), k) }

// in is a draw in [lo, hi], or lo where hi is below it.
func (d draws) in(lo, hi int) int { return lo + d.n(max(hi-lo+1, 1)) }

// one is true one draw in k.
func (d draws) one(k int) bool { return d.n(k) == 0 }

// of is one of xs.
func of[T any](d draws, xs []T) T { return xs[d.n(len(xs))] }

// RandomFloor is a floor drawn from seed on one of Viewports, of the office
// pack: a lane, a few rooms, some walled with a door, desks, catalog pieces, finishes, blocked
// boxes and now and then a desk cap. What it draws is mostly what Check takes,
// pieces standing where their art and rests stay on the floor, but a floor in
// four has one fault, most of them ones Check refuses (spoilers), and pieces
// stand on each other and seal rooms, so some floors seal and Build drops
// their optional pieces or refuses them. Equal seeds give equal floors.
func RandomFloor(seed uint64) *layout.Floor {
	d := draws{rng.NewStream(seed)}
	p := of(d, panes())
	f := &layout.Floor{Pack: worldtest.Office().Pack, Viewport: p.viewport, Lane: "lane"}
	regions(d, p, f)
	desks(d, p, f)
	c := entries()
	for range d.n(13) {
		f.Pieces = append(f.Pieces, piece(d, p, of(d, c.pieces)))
	}
	for range d.n(4) {
		f.Finishes = append(f.Finishes, layout.Finish{Piece: of(d, c.finishes), Bounds: box(d, p.floor, 4, 40, 3, 16)})
	}
	for range d.n(3) {
		f.Blocked = append(f.Blocked, box(d, p.floor, 2, 20, 2, 10))
	}
	if d.one(4) {
		of(d, spoilers)(d, p, f)
	}
	return f
}

// spoilers is each way RandomFloor gives a floor one fault.
var spoilers = []func(d draws, p *pane, f *layout.Floor){
	// A desk facing neither North nor South.
	func(d draws, _ *pane, f *layout.Floor) { f.Desks[d.n(len(f.Desks))].Facing = art.Facing(d.in(2, 9)) },
	// A cap that seats no one.
	func(d draws, _ *pane, f *layout.Floor) { f.MaxDesks = new(d.in(-1, 0)) },
	// A lane that is no region.
	func(_ draws, _ *pane, f *layout.Floor) { f.Lane = "nowhere" },
	// An entry of any kind, a desk, an area or a seat among them, anywhere.
	func(d draws, p *pane, f *layout.Floor) {
		at := layout.Point{X: d.in(p.inner.X, p.inner.Right()), Y: d.in(p.inner.Y, p.inner.Bottom())}
		f.Pieces = append(f.Pieces, layout.Placed{Piece: of(d, entries().all), At: at, Facing: art.Facing(d.n(4)), OnWall: d.one(3)})
	},
	// A piece facing any way, or none.
	func(d draws, p *pane, f *layout.Floor) {
		pl := piece(d, p, of(d, entries().pieces))
		pl.Facing = art.Facing(d.in(-1, 9))
		f.Pieces = append(f.Pieces, pl)
	},
	// A finish with no width.
	func(d draws, p *pane, f *layout.Floor) {
		box := layout.Bounds{X: p.floor.X + 4, Y: p.floor.Y + 4, W: d.in(-3, 0), H: 5}
		f.Finishes = append(f.Finishes, layout.Finish{Piece: of(d, entries().finishes), Bounds: box})
	},
	// A finish of any entry, an area or not.
	func(d draws, p *pane, f *layout.Floor) {
		f.Finishes = append(f.Finishes, layout.Finish{Piece: of(d, entries().all), Bounds: box(d, p.floor, 4, 40, 3, 16)})
	},
	// A region reaching above the floor.
	func(_ draws, p *pane, f *layout.Floor) {
		f.Regions = append(f.Regions, layout.Region{Name: "off", Bounds: layout.Bounds{X: p.floor.X, Y: p.floor.Y - 6, W: 20, H: 12}})
	},
	// A door off its wall's edge.
	func(d draws, _ *pane, f *layout.Floor) {
		w := wall(d, f.Regions[0].Name, art.Facing(d.n(4)))
		w.Doors = []int{of(d, []int{d.in(-20, -1), d.in(101, 120)})}
		f.Walls = append(f.Walls, w)
	},
	// A wall on no side.
	func(d draws, _ *pane, f *layout.Floor) {
		f.Walls = append(f.Walls, wall(d, f.Regions[0].Name, art.Facing(d.in(4, 9))))
	},
	// Two walls on one side of a region, two doors between them.
	func(d draws, _ *pane, f *layout.Floor) {
		w := wall(d, f.Regions[len(f.Regions)-1].Name, art.Facing(d.n(4)))
		w.Doors = []int{d.in(10, 45), d.in(55, 90)}
		f.Walls = append(f.Walls, w, w)
	},
	// A body against the floor's west edge, turned any way: the island's end
	// stands lie past its art.
	func(d draws, p *pane, f *layout.Floor) {
		var bodies []*art.Furniture
		for _, e := range entries().rests {
			if len(e.Seats) > 0 {
				bodies = append(bodies, e)
			}
		}
		pl := piece(d, p, of(d, bodies))
		pl.At.X = p.inner.X + pl.Piece.Visual.X/2
		f.Pieces = append(f.Pieces, pl)
	},
	// A piece agents rest at, hung on the wall.
	func(d draws, p *pane, f *layout.Floor) {
		pl := piece(d, p, of(d, entries().rests))
		pl.OnWall = true
		f.Pieces = append(f.Pieces, pl)
	},
}

// box is a box of w and h within the ranges given, inside within where it fits.
func box(d draws, within layout.Bounds, minW, maxW, minH, maxH int) layout.Bounds {
	w, h := d.in(minW, min(maxW, within.W)), d.in(minH, min(maxH, within.H))
	return layout.Bounds{X: d.in(within.X, within.Right()-w), Y: d.in(within.Y, within.Bottom()-h), W: w, H: h}
}

// regions draws f's regions and walls: the floor and the lane, each with a
// share of the amble or none, and up to three rooms, gathering or not, some
// walled on a side or two, each wall with a door or none.
func regions(d draws, p *pane, f *layout.Floor) {
	laneH := d.in(8, 14)
	lane := layout.Bounds{X: p.floor.X, Y: p.floor.Bottom() - laneH, W: p.floor.W, H: laneH}
	f.Regions = []layout.Region{
		{Name: "floor", Bounds: p.floor, Wander: d.in(-1, 3)},
		{Name: "lane", Bounds: lane, Wander: d.in(0, 3), Gather: d.one(4)},
	}
	for i := range d.n(4) {
		r := layout.Region{
			Name: fmt.Sprintf("room %d", i), Bounds: box(d, p.floor, 20, p.floor.W/2, 12, p.floor.H/2),
			Gather: d.one(2), Wander: d.in(-1, 3),
		}
		f.Regions = append(f.Regions, r)
		if !d.one(2) {
			continue
		}
		side := d.n(4)
		f.Walls = append(f.Walls, wall(d, r.Name, art.Facing(side)))
		if d.one(2) {
			f.Walls = append(f.Walls, wall(d, r.Name, art.Facing((side+1+d.n(3))%4)))
		}
	}
}

// wall is a wall on side of the region called region, with one door or none.
func wall(d draws, region string, side art.Facing) layout.WallEdge {
	w := layout.WallEdge{Region: region, Side: side}
	if !d.one(4) {
		w.Doors = []int{d.in(10, 90)}
	}
	return w
}

// desks draws f's desks, facing South or North, and now and then a cap on
// them.
func desks(d draws, p *pane, f *layout.Floor) {
	const deskW, deskH = 14, 8
	for range d.in(1, 8) {
		desk := layout.HomeDesk{
			At:     layout.Point{X: d.in(p.floor.X, p.floor.Right()-deskW), Y: d.in(p.floor.Y, p.floor.Bottom()-deskH)},
			Facing: art.South,
		}
		if d.one(3) {
			desk.Facing = art.North
		}
		f.Desks = append(f.Desks, desk)
	}
	if d.one(6) {
		f.MaxDesks = new(d.in(1, len(f.Desks)+1))
	}
}

// piece is e standing on the pane's floor, or, where it is decor, now and then
// on its wall, facing a way it can, at an optional rank of 0, 1 or 2. It stands
// where its art is inside the inner area, the row it stands on the floor's,
// and every rest an agent takes on it on the floor too.
func piece(d draws, p *pane, e *art.Furniture) layout.Placed {
	pl := layout.Placed{Piece: e, Facing: facing(d, e), Optional: d.n(3)}
	w, h := e.Visual.X, e.Visual.Y
	// How far a seat lies off the body's pivot, turned any way.
	reach := 0
	for _, s := range e.Seats {
		reach = max(reach, abs(s.DX), abs(s.DY))
	}
	// The pivot's least and most column and row.
	x0, x1 := p.inner.X, p.inner.Right()-w
	y0, y1 := max(p.inner.Y, p.floor.Y-h+1), p.floor.Bottom()-h
	if e.Pivot != "top_left" {
		x0, x1 = p.inner.X+max(w/2, reach), p.inner.Right()-max(w-w/2, reach+1)
		y0, y1 = max(p.inner.Y+h/2, p.floor.Y+h/2-h+1), p.floor.Bottom()-max(h-h/2, reach+1)
	}
	switch {
	case isStop(e) || len(e.Seats) > 0:
		// Its rests on the floor: a stop is visited at its art's middle, a seat
		// off its body's pivot.
		y0 = max(y0, p.floor.Y+max(h/2, reach))
		if e.Pivot == "top_left" {
			y0 = max(y0, p.floor.Y)
		}
	case d.one(8):
		pl.OnWall = true
	}
	pl.At = layout.Point{X: d.in(x0, x1), Y: d.in(y0, y1)}
	if d.one(30) {
		pl.Optional = -1
	}
	return pl
}

func abs(n int) int { return max(n, -n) }

// facing is a way e can face.
func facing(d draws, e *art.Furniture) art.Facing {
	switch {
	case isStop(e) || len(e.Seats) > 0:
		return art.Facing(d.n(4))
	case e.Has(art.TraitFlipBack) && d.one(2):
		return art.North
	}
	return art.South
}
