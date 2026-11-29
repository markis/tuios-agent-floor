package paint

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// layout.Differences compares a field of two fixtures only where the painter
// reads it of either (layout.PainterReads). This holds that rule to the
// painter: on floors 0 to 4 at two panes, today's and the one Build makes of it
// lifted, every field the rule says it does not read of a fixture, set to each
// of a few other values the rule also leaves unread, paints that fixture to the
// same pixels. A field that changes a pixel means the rule is wrong, not this
// test.
func TestAFieldThePainterDoesNotReadPaintsNothing(t *testing.T) {
	tried := map[string]int{}
	for _, wh := range [][2]int{{226, 150}, {100, 80}} {
		for floor := range 5 {
			s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(wh[0], wh[1]), nil, layout.FloorSeed(floor))
			if !ok {
				t.Fatalf("%dx%d floor %d must lay out", wh[0], wh[1], floor)
			}
			built, err := layout.Build(layout.Lift(s))
			if err != nil {
				t.Fatalf("%dx%d floor %d lifted does not build: %v", wh[0], wh[1], floor, err)
			}
			name := fmt.Sprintf("%dx%d floor %d", wh[0], wh[1], floor)
			unreadPaintsNothing(t, name, s, tried)
			unreadPaintsNothing(t, name+" built", built, tried)
		}
	}
	for _, name := range []string{"Station", "Room", "Item", "Seat", "FacesAway", "Kind", "Waypoint", "Facing", "Piece", "HasPiece", "At"} {
		if tried[name] == 0 {
			t.Errorf("no fixture's %s was changed: the rule leaves it unread of none, or this test skips it", name)
		}
	}
}

// unreadPaintsNothing fails t where a field of a fixture of s the painter does
// not read, changed, changes a pixel of it, counting in tried each field it
// changes.
func unreadPaintsNothing(t *testing.T, name string, s *layout.Scene, tried map[string]int) {
	t.Helper()
	// Every other stop busy, at an instant the busy loops and the steam are under
	// way, the door half open: a Waypoint read would show.
	ctx := emptyOffice(t, s, normal(), atHour(9).Add(5678*time.Millisecond), sky.Clear)
	ctx.Busy = make([]bool, len(s.Waypoints)+8)
	for i := range ctx.Busy {
		ctx.Busy[i] = i%2 == 0
	}
	ctx.Door = 1
	fields := reflect.VisibleFields(reflect.TypeFor[layout.Fixture]())
	blankBuf := pix.NewBuffer(s.BufW, s.BufH, blank)
	want := pix.NewBuffer(s.BufW, s.BufH, blank)
	got := pix.NewBuffer(s.BufW, s.BufH, blank)
	fixtures := s.Fixtures()
	for i := range fixtures {
		f := &fixtures[i]
		copy(want.Pix(), blankBuf.Pix())
		paintFixture(ctx, want, f)
		for _, field := range fields {
			if !field.IsExported() || layout.PainterReads(worldtest.Office().Pack, f, field.Name) {
				continue
			}
			for _, other := range othersOf(t, f, &field) {
				g := *f
				reflect.ValueOf(&g).Elem().FieldByIndex(field.Index).Set(other)
				if layout.PainterReads(worldtest.Office().Pack, &g, field.Name) {
					continue // compared: another value the painter reads
				}
				copy(got.Pix(), blankBuf.Pix())
				paintFixture(ctx, got, &g)
				tried[field.Name]++
				if !slices.Equal(got.Pix(), want.Pix()) {
					expectEqual(t, fmt.Sprintf("%s fixture %d %s with %s %v, not %v",
						name, i, nameOf(f), field.Name, other, reflect.ValueOf(*f).FieldByIndex(field.Index)), got, want)
				}
			}
		}
	}
}

// nameOf is f's catalog entry, or the engine's kind.
func nameOf(f *layout.Fixture) string {
	if f.Furniture != "" {
		return f.Furniture
	}
	return fmt.Sprintf("kind %d", f.Kind)
}

// othersOf is other values of f's field, by its type: every other kind, station
// and facing; a few other pieces, points, numbers; the other flag.
func othersOf(t *testing.T, f *layout.Fixture, field *reflect.StructField) []reflect.Value {
	t.Helper()
	cur := reflect.ValueOf(*f).FieldByIndex(field.Index)
	var vals []any
	switch field.Type {
	case reflect.TypeFor[layout.FixtureKind]():
		for k := layout.FixtureDesk; k <= layout.FixturePiece; k++ {
			vals = append(vals, k)
		}
	case reflect.TypeFor[layout.Station]():
		for s := layout.StationPantryCounter; s <= layout.StationSnackShelf; s++ {
			vals = append(vals, s)
		}
	case reflect.TypeFor[art.Facing]():
		vals = []any{art.North, art.South, art.East, art.West}
	case reflect.TypeFor[art.Piece]():
		vals = []any{art.Desk, art.Door, art.Pantry, art.PantrySmall, art.MeetingSofaNorth, art.NoticeBoard}
	case reflect.TypeFor[layout.Point]():
		p := cur.Interface().(layout.Point)
		vals = []any{layout.Point{X: p.X + 1, Y: p.Y}, layout.Point{X: p.X, Y: p.Y + 1}, layout.Point{X: p.X - 3, Y: p.Y - 2}}
	case reflect.TypeFor[int]():
		n := int(cur.Int())
		vals = []any{n + 1, n + 7, -1}
	case reflect.TypeFor[bool]():
		vals = []any{!cur.Bool()}
	default:
		t.Fatalf("no other values for Fixture.%s, a %v: give this test some", field.Name, field.Type)
	}
	var out []reflect.Value
	for _, v := range vals {
		if rv := reflect.ValueOf(v); !rv.Equal(cur) {
			out = append(out, rv)
		}
	}
	return out
}
