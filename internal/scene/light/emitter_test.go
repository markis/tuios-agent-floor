package light

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
)

// spillAt is the office theme's spill below a window at x from row 10, leaning
// slant.
func spillAt(x int, slant float32) Spill {
	fall := officeLight().Falloff
	return Spill{X: x, W: officeRoom().WindowW, Top: 10, Slant: slant, Depth: fall.SpillDepth, Widen: fall.SpillMaxWiden}
}

// patchAt is the office theme's monitor halo centered on c.
func patchAt(c layout.Point) Patch {
	fall := officeLight().Falloff
	return Patch{Center: c, W: fall.MonitorHaloW, H: fall.MonitorHaloH, Share: fall.MonitorHaloShare}
}

func TestASpillsBoundsHoldEveryRowWhicheverWayItLeans(t *testing.T) {
	depth := officeLight().Falloff.SpillDepth
	for _, slant := range []float32{-0.7, 0, 0.7} {
		sp := spillAt(40, slant)
		spill := Emitter{Kind: WindowSpill, Light: sp, Strength: 1}
		b := spill.Bounds()
		if b.Y != 10 || b.Bottom() != 10+depth {
			t.Errorf("slant %v: rows %d..%d, want 10..%d", slant, b.Y, b.Bottom(), 10+depth)
		}
		tightWest, tightEast := false, false
		for dy := range depth {
			r := sp.row(dy)
			if r.Start < b.X || r.End > b.Right() {
				t.Errorf("slant %v: row %+v outside bounds %+v", slant, r, b)
			}
			tightWest = tightWest || r.Start == b.X
			tightEast = tightEast || r.End == b.Right()
		}
		if !tightWest || !tightEast {
			t.Errorf("slant %v: bounds not tight west %v east %v", slant, tightWest, tightEast)
		}
	}
}

// Every cell an emitter lights lies inside its bounds, and a halo falls off to
// nothing at its rim.
func TestAnEmittersLevelIsZeroOutsideItsBounds(t *testing.T) {
	emitters := []Emitter{
		{Kind: FloorLamp, Light: Halo{Center: layout.Point{X: 30, Y: 30}, Radius: 11, Share: 1}, Strength: 0.5},
		{Kind: NeonGlow, Light: Glow{At: layout.Point{X: 20, Y: 4}, W: 30, H: 6, Reach: 7}, Strength: 0.4},
		{Kind: WindowSpill, Light: spillAt(40, 0.5), Strength: 0.3},
		{Kind: MonitorHalo, Light: patchAt(layout.Point{X: 30, Y: 20}), Strength: 0.8},
		{Kind: MonitorHalo, Light: patchAt(layout.Point{X: 1}), Strength: 0.8},
	}
	for _, e := range emitters {
		b := e.Bounds()
		lit := 0
		for y := range 80 {
			for x := range 120 {
				l := e.LevelAt(x, y)
				if l == 0 {
					continue
				}
				lit++
				if x < b.X || x >= b.Right() || y < b.Y || y >= b.Bottom() {
					t.Fatalf("%v lights (%d,%d) outside %+v", e.Kind, x, y, b)
				}
			}
		}
		if lit == 0 {
			t.Errorf("%v lights nothing", e.Kind)
		}
	}
}

func TestAHalosCentreGetsItsShareAndAGlowLightsNothingInsideItsPanel(t *testing.T) {
	h := Emitter{Light: Halo{Center: layout.Point{X: 10, Y: 10}, Radius: 5, Share: 0.42}, Strength: 0.5}
	if got, want := h.LevelAt(10, 10), h.Peak(); got != want || want != float32(0.5)*0.42 {
		t.Errorf("center %v, peak %v", got, want)
	}
	g := Emitter{Light: Glow{At: layout.Point{X: 10, Y: 10}, W: 4, H: 2, Reach: 7}, Strength: 1}
	if g.LevelAt(11, 10) != 0 {
		t.Error("a glow lit inside its panel")
	}
	if g.LevelAt(9, 10) != g.Peak() {
		t.Errorf("one out from the edge %v, peak %v", g.LevelAt(9, 10), g.Peak())
	}
}

// A painter asks for a level at every pixel.
func TestALevelAllocatesNothing(t *testing.T) {
	for _, e := range []Emitter{
		{Kind: FloorLamp, Light: Halo{Center: layout.Point{X: 30, Y: 30}, Radius: 11, Share: 1}, Strength: 0.5},
		{Kind: NeonGlow, Light: Glow{At: layout.Point{X: 20, Y: 4}, W: 30, H: 6, Reach: 7}, Strength: 0.4},
		{Kind: WindowSpill, Light: spillAt(40, 0.5), Strength: 0.3},
		{Kind: MonitorHalo, Light: patchAt(layout.Point{X: 45, Y: 15}), Strength: 0.8},
	} {
		if n := testing.AllocsPerRun(100, func() { e.LevelAt(45, 15) }); n != 0 {
			t.Errorf("kind %v: %v allocations a level", e.Kind, n)
		}
	}
}

// A painter steps a light's levels down from its peak, so the peak must be the
// level its brightest cell gets, whatever its shape.
func TestALightsPeakIsItsBrightestCell(t *testing.T) {
	at := func(x, y int) layout.Point { return layout.Point{X: x, Y: y} }
	for _, l := range []Light{
		Halo{Center: at(30, 20), Radius: 11, Share: 1},
		Halo{Center: at(30, 20), Radius: 5, Share: 0.42},
		Glow{At: at(20, 20), W: 30, H: 8, Reach: officeNeon().HaloRadius},
		spillAt(20, 0.3),
		patchAt(at(30, 20)),
		Patch{Center: at(30, 20), W: 1, H: 1, Share: 0.4},
	} {
		e := Emitter{Kind: FloorLamp, Light: l, Strength: 0.6}
		b, brightest := e.Bounds(), float32(0)
		for y := b.Y; y < b.Bottom(); y++ {
			for x := b.X; x < b.Right(); x++ {
				brightest = max(brightest, e.LevelAt(x, y))
			}
		}
		if d := e.Peak() - brightest; d > 1e-6 || d < -1e-6 {
			t.Errorf("%+v: peak %v, brightest cell %v", l, e.Peak(), brightest)
		}
	}
}

// The office's monitor halo is 5 cells wide and 2 tall, its center on the lower
// row, and falls off by a third of itself each step from there; on the canvas's
// edge it is cut at the top and shifts east at the west.
func TestAPatchFallsOffByTheStepsFromItsCentre(t *testing.T) {
	for _, tc := range []struct {
		center layout.Point
		bounds layout.Bounds
		thirds [][]float32 // of the peak lost, by row and column of bounds
	}{
		{layout.Point{X: 30, Y: 20}, layout.Bounds{X: 28, Y: 19, W: 5, H: 2}, [][]float32{{3, 2, 1, 2, 3}, {2, 1, 0, 1, 2}}},
		{layout.Point{X: 30}, layout.Bounds{X: 28, W: 5, H: 1}, [][]float32{{2, 1, 0, 1, 2}}},
		{layout.Point{X: 1, Y: 20}, layout.Bounds{Y: 19, W: 5, H: 2}, [][]float32{{3, 2, 1, 2, 3}, {2, 1, 0, 1, 2}}},
	} {
		e := Emitter{Kind: MonitorHalo, Light: patchAt(tc.center), Strength: 0.8}
		if got := e.Bounds(); got != tc.bounds {
			t.Errorf("%+v: bounds %+v, want %+v", tc.center, got, tc.bounds)
		}
		if d := e.Peak() - 0.32; d > 1e-7 || d < -1e-7 {
			t.Errorf("peak %v, want 0.32", e.Peak())
		}
		for dy, row := range tc.thirds {
			for dx, lost := range row {
				x, y := tc.bounds.X+dx, tc.bounds.Y+dy
				if d := e.LevelAt(x, y) - 0.32*(1-lost/3); d > 1e-6 || d < -1e-6 {
					t.Errorf("%+v: (%d,%d) is at %v, want %v thirds less than 0.32", tc.center, x, y, e.LevelAt(x, y), lost)
				}
			}
		}
	}
	// A level is a share, however strong the light.
	if l := (Emitter{Light: patchAt(layout.Point{X: 30, Y: 20}), Strength: 9}).LevelAt(30, 20); l != 1 {
		t.Errorf("a strength of 9 lights a cell by %v", l)
	}
}
