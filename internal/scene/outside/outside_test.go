package outside

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// notes §9, measured on the layouts. The axis starts at the first glass column
// east of the sign (x 1..30): at 140x84 and 168x116 the second window's glass,
// at 80x60 the column of the second window's glass past the sign; at Need() the
// one window's glass ends at 27, under the sign, and the axis is empty.
func TestTheWallIsTheLayouts(t *testing.T) {
	for _, c := range []struct {
		w, h, bays, glassH int
		run, axis          layout.Span
	}{
		{140, 84, 4, 17, layout.Span{Start: 3, End: 138}, layout.Span{Start: 32, End: 112}},
		{168, 116, 5, 26, layout.Span{Start: 3, End: 166}, layout.Span{Start: 32, End: 140}},
		{80, 60, 2, 12, layout.Span{Start: 3, End: 78}, layout.Span{Start: 31, End: 52}},
		{55, 46, 1, 12, layout.Span{Start: 3, End: 53}, layout.Span{}},
	} {
		wall := WallOf(sceneOf(t, c.w, c.h))
		if wall.Run() != c.run || wall.Axis() != c.axis || len(wall.Bays) != c.bays || wall.GlassH() != c.glassH {
			t.Errorf("%dx%d: run %v axis %v bays %d glassH %d, want %v %v %d %d", c.w, c.h,
				wall.Run(), wall.Axis(), len(wall.Bays), wall.GlassH(), c.run, c.axis, c.bays, c.glassH)
		}
		if wall.GlassTop() != 2 {
			t.Errorf("%dx%d: GlassTop = %d, want 2", c.w, c.h, wall.GlassTop())
		}
	}
	if rows := WallOf(sceneOf(t, 140, 84)).Rows(); rows != (layout.Span{Start: 1, End: 20}) {
		t.Errorf("140x84 Rows = %v, want {1 20}", rows)
	}
	if got := (Wall{}).Axis(); got != (layout.Span{}) {
		t.Errorf("Wall{}.Axis = %v, want {0 0}", got)
	}
}

// The sign hides the glass's rows it hangs over, and only those: a sign under
// the glass, or none, leaves the axis at the westmost glass.
func TestTheAxisStartsEastOfTheSign(t *testing.T) {
	s := sceneOf(t, 140, 84)
	wall := WallOf(s)
	glass := wall.Bays[0].GlassBox(wall.Rows())
	if sign := s.BoardPanel(); sign != (layout.Bounds{X: 1, Y: 1, W: 30, H: 8}) || wall.SignEast != 31 {
		t.Fatalf("premise: the sign is %v, east of it %d; want x 1..30, rows 1..8, and 31", sign, wall.SignEast)
	}
	for _, c := range []struct {
		name  string
		sign  layout.Bounds
		start int
	}{
		{"the sign", s.BoardPanel(), 32},
		{"no sign", layout.Bounds{}, glass.X},
		{"a sign under the glass", layout.Bounds{X: 1, Y: glass.Bottom(), W: 30, H: 8}, glass.X},
		{"a sign over the glass's last row", layout.Bounds{X: 1, Y: glass.Bottom() - 1, W: 30, H: 8}, 32},
		{"a sign over the glass's first row", layout.Bounds{X: 1, Y: glass.Y - 7, W: 30, H: 8}, 32},
		{"a sign over the frame above it", layout.Bounds{X: 1, Y: glass.Y - 8, W: 30, H: 8}, glass.X},
		{"a sign whose edge is in the glass", layout.Bounds{X: 1, Y: 1, W: 9, H: 8}, 10},
	} {
		w := wall
		w.SignEast = w.eastOf(c.sign)
		if got := w.Axis(); got != (layout.Span{Start: c.start, End: 112}) {
			t.Errorf("%s: axis %v, want {%d 112}", c.name, got, c.start)
		}
	}
}

// outside.rs:627 a view holds the glass and none of the joinery.
func TestAViewHoldsTheGlassAndNoneOfTheJoinery(t *testing.T) {
	wall := WallOf(sceneOf(t, 140, 84))
	c := pix.RGB{R: 10, G: 200, B: 30}
	rows := wall.Rows()
	for _, v := range Plain(wall, officeWindow(), c) {
		bay := v.Bay()
		size := layout.Size{W: bay.W, H: rows.Len()}
		for dy := range size.H {
			for dx := range size.W {
				got, ok := v.At(dx, dy)
				if want := !layout.WindowFrame(officeRoom(), officeTransom(), dx, dy, size); ok != want || (ok && got != c) {
					t.Fatalf("bay %d (%d,%d): %v %v, want ok %v showing %v", bay.Idx, dx, dy, got, ok, want, c)
				}
			}
		}
		for _, at := range [][2]int{{-1, 0}, {bay.W, 0}, {0, rows.Len()}} {
			if _, ok := v.At(at[0], at[1]); ok {
				t.Errorf("bay %d: At%v is ok, off the box", bay.Idx, at)
			}
		}
	}
}

func TestEachVisitsTheGlassRowByRow(t *testing.T) {
	wall := WallOf(sceneOf(t, 140, 84))
	rows := wall.Rows()
	views := Plain(wall, officeWindow(), pix.RGB{})
	v := &views[1]
	bay := v.Bay()
	size := layout.Size{W: bay.W, H: rows.Len()}
	type cell struct{ x, y, gy int }
	var want, got []cell
	for dy := range size.H {
		for dx := range size.W {
			if !layout.WindowFrame(officeRoom(), officeTransom(), dx, dy, size) {
				want = append(want, cell{bay.X + dx, rows.Start + dy, dy - 1})
			}
		}
	}
	shade := func(c cell) pix.RGB { return pix.RGB{R: uint8(c.x), G: uint8(c.y), B: uint8(c.gy)} }
	v.Each(func(x, y, gy int, _ pix.RGB) pix.RGB {
		got = append(got, cell{x, y, gy})
		return shade(cell{x, y, gy})
	})
	if len(got) != len(want) {
		t.Fatalf("%d cells visited, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("visit %d: %v, want %v", i, got[i], want[i])
		}
		if c, ok := v.At(want[i].x-bay.X, want[i].y-rows.Start); !ok || c != shade(want[i]) {
			t.Fatalf("cell %v shows %v %v, want %v", want[i], c, ok, shade(want[i]))
		}
	}
}

type column struct {
	x int
	c pix.RGB
}

func (f column) At(x, _ int) (pix.RGB, bool) { return f.c, x == f.x }

type recorder struct {
	t      *testing.T
	runX   int
	column pix.RGB
	calls  int
}

func (r *recorder) Paint(v *View, front func(x, gy int) bool) {
	r.calls++
	v.Each(func(x, _, gy int, c pix.RGB) pix.RGB {
		isCity := x == r.runX+10
		if front(x, gy) != isCity {
			r.t.Errorf("front(%d, %d) = %v, want %v", x, gy, !isCity, isCity)
		}
		if (c == r.column) != isCity {
			r.t.Errorf("at paint time (%d, %d) shows %v: the fill must come first", x, gy, c)
		}
		return c
	})
}

func TestTheCityStandsBeforeTheSkyAndTheCloudsGoBetween(t *testing.T) {
	th := normal()
	m := momentAt(th, atHour(12))
	wall := WallOf(sceneOf(t, 140, 84))
	city := pix.RGB{R: 1, G: 2, B: 3}
	rec := &recorder{t: t, runX: wall.Run().Start, column: city}
	views := Views(&Input{
		Moment: &m, Wall: wall, Theme: th, View: officeView(), Light: &worldtest.Office().Parts.Light, Window: officeWindow(),
		City: column{x: 10, c: city}, Clouds: rec,
	})
	if len(views) != len(wall.Bays) || rec.calls != len(views) {
		t.Fatalf("%d views and %d paints for %d bays", len(views), rec.calls, len(wall.Bays))
	}
	shown := 0
	for i := range views {
		views[i].Each(func(x, _, _ int, c pix.RGB) pix.RGB {
			if x == wall.Run().Start+10 {
				shown++
				if c != city {
					t.Errorf("column %d shows %v, want the city's %v", x, c, city)
				}
			}
			return c
		})
	}
	// The column's glass rows are all but the transom's.
	bay, rows := wall.Bays[0], wall.Rows()
	want := 0
	for dy := range rows.Len() {
		if !layout.WindowFrame(officeRoom(), officeTransom(), wall.Run().Start+10-bay.X, dy, layout.Size{W: bay.W, H: rows.Len()}) {
			want++
		}
	}
	if shown != want || want == 0 {
		t.Errorf("%d city cells, want %d", shown, want)
	}
}
