package scene

import (
	"flag"
	"image"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/layout/layouttest"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// hawkthorne is the hawkthorne theme, loaded once for every test, as the
// program loads it once.
var hawkthorne = sync.OnceValues(func() (*world.World, error) { return world.Load("hawkthorne") })

func hawkthorneWorld(tb testing.TB) *world.World {
	tb.Helper()
	w, err := hawkthorne()
	if err != nil {
		tb.Fatalf("the hawkthorne theme does not load: %v", err)
	}
	return w
}

// The hawkthorne theme loads: built on the study room and laid out by its own
// layout, hawkthorne, in two variants of its own, day and night.
func TestTheHawkthorneThemeLoads(t *testing.T) {
	w := hawkthorneWorld(t)
	if w.Name != "hawkthorne" || w.Base != "study-room" || w.Layout != "hawkthorne" {
		t.Errorf("theme %q on %q laid out by %q; want hawkthorne on study-room, laid out by hawkthorne", w.Name, w.Base, w.Layout)
	}
	names := make([]string, 0, len(w.Variants))
	for _, v := range w.Variants {
		names = append(names, v.Name)
	}
	if want := []string{"day", "night"}; !slices.Equal(names, want) {
		t.Errorf("variants %v; want %v", names, want)
	}
}

// The hawkthorne theme's variants are the study room's but for their names and
// the room's own colors.
func TestTheHawkthorneVariantsTakeTheRoomsColors(t *testing.T) {
	w, study := hawkthorneWorld(t), studyRoomWorld(t)
	for _, v := range w.Variants {
		theirs, ok := study.Variant(v.Name)
		if !ok {
			t.Fatalf("the study room has no variant %s", v.Name)
		}
		mine, same := *v, *theirs
		mine.DisplayName, same.DisplayName = "", ""
		// The room's colors are this theme's: its surfaces, its furniture, its
		// runner and walking dust, and the office trim and shadow that go with
		// them.
		mine.Surface, same.Surface = theme.SurfaceColors{}, theme.SurfaceColors{}
		mine.Furniture, same.Furniture = theme.FurnitureColors{}, theme.FurnitureColors{}
		mine.Effects.WalkingDust, same.Effects.WalkingDust = pix.RGB{}, pix.RGB{}
		mine.Office.RunnerBase, same.Office.RunnerBase = pix.RGB{}, pix.RGB{}
		mine.Office.RunnerStripe, same.Office.RunnerStripe = pix.RGB{}, pix.RGB{}
		mine.Office.RunnerEdge, same.Office.RunnerEdge = pix.RGB{}, pix.RGB{}
		mine.Office.RoomWallTrimLight, same.Office.RoomWallTrimLight = pix.RGB{}, pix.RGB{}
		mine.Office.RoomWallTrimDark, same.Office.RoomWallTrimDark = pix.RGB{}, pix.RGB{}
		mine.Office.Shadow, same.Office.Shadow = pix.RGB{}, pix.RGB{}
		if !reflect.DeepEqual(mine, same) {
			t.Errorf("variant %s differs from the study room's beyond the room's colors", v.Name)
		}
		if !strings.HasPrefix(v.DisplayName, "Hawkthorne") {
			t.Errorf("variant %s is called %q", v.Name, v.DisplayName)
		}
	}
}

// The hawkthorne room is the fan game's and the rest is the study room's: its
// floor, wall, window, door, sign and clock are the game's, and the other
// parts, the light and the signals are the study room's.
func TestTheHawkthorneRoomIsTheGamesAndTheRestTheStudyRooms(t *testing.T) {
	w, study := hawkthorneWorld(t), studyRoomWorld(t)
	if f := w.Parts.Floor.Tiles; f == nil || f.Sprite != "greendale_carpet" {
		t.Errorf("the floor part is %+v; want tiles drawn from greendale_carpet", w.Parts.Floor)
	}
	if a := w.Parts.Wall.Tiles; a == nil || a.Sprite != "greendale_wall" {
		t.Errorf("the wall part is %+v; want tiles drawn from greendale_wall", w.Parts.Wall)
	}
	if a := w.Parts.Window.Sprite; a == nil || a.Sprite != "blinds" {
		t.Errorf("the window part is %+v; want a sprite drawn from blinds", w.Parts.Window)
	}
	if d := w.Parts.Door.Elevator; d == nil || d.Sprite != "greendale_door" {
		t.Errorf("the door part is %+v; want an elevator drawn from greendale_door", w.Parts.Door)
	}
	if s := w.Parts.Sign.Sprite; s == nil || s.Sprite != "greendale_sign" {
		t.Errorf("the sign part is %+v; want a sprite drawn from greendale_sign", w.Parts.Sign)
	}
	if c := w.Parts.Clock.SpriteHands; c == nil || c.Sprite != "greendale_clock" {
		t.Errorf("the clock part is %+v; want sprite hands drawn from greendale_clock", w.Parts.Clock)
	}
	parts := w.Parts
	parts.Door, parts.Floor, parts.Wall, parts.Window = study.Parts.Door, study.Parts.Floor, study.Parts.Wall, study.Parts.Window
	parts.Sign, parts.Clock = study.Parts.Sign, study.Parts.Clock
	if !reflect.DeepEqual(parts, study.Parts) || w.Signals != study.Signals {
		t.Error("the parts but the room's, or the signals, are not the study room's")
	}
}

// The hawkthorne cast begins with Jeff, who draws every pose in art of his
// own; there are no recolour sets, and four cap inks.
func TestTheHawkthorneCastBeginsWithJeff(t *testing.T) {
	w := hawkthorneWorld(t)
	c := w.Figures.Characters
	if w.Figures.Kind != "characters" || c == nil {
		t.Fatalf("figures of kind %q; want characters", w.Figures.Kind)
	}
	if c.Characters[0].Name != "jeff" {
		t.Errorf("the cast begins with %q; want jeff", c.Characters[0].Name)
	}
	for _, pose := range world.PoseNames {
		if drew, _ := c.Draws(0, pose); drew != "jeff_"+pose {
			t.Errorf("jeff draws %s with %q; want jeff_%s", pose, drew, pose)
		}
	}
	if len(c.RecolourKeys) != 0 || len(c.RecolourSets) != 0 || len(c.CapInks) != 4 {
		t.Errorf("%d recolour keys, %d sets and %d cap inks; want none, none and four",
			len(c.RecolourKeys), len(c.RecolourSets), len(c.CapInks))
	}
}

// The hawkthorne cast is thirty-four, in order: the first twenty, then a second
// costume for fourteen of them. Each draws every pose in art of its own; there
// are no recolour sets.
func TestTheHawkthorneCastIsThirtyFourInOrder(t *testing.T) {
	c := hawkthorneWorld(t).Figures.Characters
	want := []string{
		"jeff", "britta", "abed", "troy", "annie", "shirley", "pierce", "dean", "chang", "buddy",
		"vicki", "garrett", "leonard", "fatneil", "rich", "vaughn", "vicedean", "duncan", "gilbert", "guzman",
		"jeff_astronaut", "britta_paintball", "abed_camo", "troy_paintball", "annie_asylum", "shirley_space",
		"pierce_astronaut", "dean_devil", "chang_safety", "vicki_knight", "garrett_alien", "leonard_asylum",
		"fatneil_coach", "vicedean_ghost",
	}
	got := make([]string, len(c.Characters))
	for i, ch := range c.Characters {
		got[i] = ch.Name
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the cast is %v; want %v", got, want)
	}
	for i, name := range want {
		for _, pose := range world.PoseNames {
			if drew, _ := c.Draws(i, pose); drew != name+"_"+pose {
				t.Errorf("%s draws %s with %q; want %s_%s", name, pose, drew, name, pose)
			}
		}
	}
	if len(c.RecolourKeys) != 0 || len(c.RecolourSets) != 0 {
		t.Errorf("%d recolour keys and %d sets; want none", len(c.RecolourKeys), len(c.RecolourSets))
	}
}

// hawkthorneOffice is a live frame of floor of the hawkthorne theme's office of
// agents at nightfall, at a size where a floor seats eighteen.
func hawkthorneOffice(t *testing.T, agents *agent.Scene, floor int) *Input {
	t.Helper()
	w := hawkthorneWorld(t)
	in := hawkthorneIn(w, w.Layout, layout.Full(226, 2*74), 0)
	in.Settled, in.Floor, in.Agents, in.Timing = false, floor, agents, clock.Full.Timing(nightfall)
	return in
}

// hawkthorneDraws fails t unless e draws s standing as the hawkthorne
// character named name, in its own colors.
func hawkthorneDraws(t *testing.T, e *Engine, s *agent.Slot, name string) {
	t.Helper()
	want := hawkthorneWorld(t).Pack.Sprite(name + "_standing").FrameAt(0)
	if !sameArt(worn(e, s), want) {
		t.Errorf("agent %d (arrived %d) is not drawn as %s", s.ID, s.Seq, name)
	}
}

// Past the last of the thirty-four the cast comes round again, in the same
// colors: the 34th main agent draws the Vice Dean's ghost, the 35th Jeff.
func TestTheThirtyFifthAgentWearsJeffAgain(t *testing.T) {
	e := hawkthorneEngine(t)
	office := agent.UniformScene(40)
	slots := make([]*agent.Slot, 0, 35)
	for id := range agent.ID(35) {
		slots = append(slots, arrive(office, 1000+id))
	}
	castRender(t, e, hawkthorneOffice(t, office, 0))
	hawkthorneDraws(t, e, slots[0], "jeff")
	hawkthorneDraws(t, e, slots[33], "vicedean_ghost")
	hawkthorneDraws(t, e, slots[34], "jeff")
	if sameArt(worn(e, slots[33]), worn(e, slots[34])) {
		t.Error("the 34th and 35th agents are drawn alike")
	}
}

// A subagent wears its parent's costume, here Jeff's astronaut suit (the 21st
// character), with its team's cap; the next main agent to arrive takes the 22nd.
func TestAHawkthorneSubagentWearsItsParentsCostume(t *testing.T) {
	e := hawkthorneEngine(t)
	office := agent.UniformScene(18)
	var parent *agent.Slot
	for id := range agent.ID(21) {
		parent = arrive(office, 100+id)
	}
	sub := dispatch(office, 500, parent.ID)
	next := arrive(office, 600)
	f := castRender(t, e, hawkthorneOffice(t, office, sub.Desk.Floor))
	hawkthorneDraws(t, e, parent, "jeff_astronaut")
	hawkthorneDraws(t, e, sub, "jeff_astronaut")
	hawkthorneDraws(t, e, next, "britta_paintball")
	inks := hawkthorneWorld(t).Figures.CapInks()
	capped := map[agent.ID]pix.RGB{}
	for _, p := range f.Placements {
		for _, fx := range p.Effects {
			if fx.Kind == figure.SubagentCap {
				capped[p.ID] = fx.Ink
			}
		}
	}
	if len(capped) != 1 || capped[sub.ID] != figure.CapInk(parent.ID, inks) {
		t.Errorf("caps %v; want only the subagent's, in its team's ink %v", capped, figure.CapInk(parent.ID, inks))
	}
}

// Every frame of every pose of every character of the cast has a head mark
// inside it, so that a subagent's cap always lands on its head.
func TestEveryHawkthorneFrameHasAHeadMark(t *testing.T) {
	w := hawkthorneWorld(t)
	c := w.Figures.Characters
	for i, ch := range c.Characters {
		for _, pose := range world.PoseNames {
			name, _ := c.Draws(i, pose)
			s := w.Pack.Named(name)
			for f, frame := range s.Frames() {
				head, _, ok := s.Head(f)
				switch {
				case !ok:
					t.Errorf("%s %s (%s) frame %d has no head mark", ch.Name, pose, name, f)
				case head.X < 0 || head.Y < 0 || head.X >= frame.W() || head.Y >= frame.H():
					t.Errorf("%s %s (%s) frame %d has its head mark at %v, outside its %dx%d",
						ch.Name, pose, name, f, head, frame.W(), frame.H())
				}
			}
		}
	}
}

// standingPoses are the poses a figure is drawn on its feet in, whose frames
// are walking_y_off tall, the feet on the last row; the others sit.
var standingPoses = []string{"standing", "walking", "walking_back", "holding_coffee", "walking_coffee"}

// Every frame of the cast is cut to the room's figure box, so that a figure
// stands in one place whatever its pose: as wide as character_sprite_w, which
// the office centers on where it stands or sits; walking_y_off tall on its
// feet, which the office places by their top; and two rows shorter seated, its
// legs cut, as the office's own figures are.
func TestEveryHawkthorneFrameIsCutToTheRoomsBox(t *testing.T) {
	w := hawkthorneWorld(t)
	c, room := w.Figures.Characters, w.Pack.Room()
	if room.WalkingYOff != room.CharacterSpriteH {
		t.Errorf("walking_y_off %d and character_sprite_h %d differ", room.WalkingYOff, room.CharacterSpriteH)
	}
	for i, ch := range c.Characters {
		for _, pose := range world.PoseNames {
			name, _ := c.Draws(i, pose)
			wantH := room.WalkingYOff - 2
			if slices.Contains(standingPoses, pose) {
				wantH = room.WalkingYOff
			}
			for f, frame := range w.Pack.Named(name).Frames() {
				if frame.W() != room.CharacterSpriteW || frame.H() != wantH {
					t.Errorf("%s %s (%s) frame %d is %dx%d; want %dx%d",
						ch.Name, pose, name, f, frame.W(), frame.H(), room.CharacterSpriteW, wantH)
				}
			}
		}
	}
}

// The credits ship with the theme, in the embedded files: whose the art is,
// the game's copyright notice, which the license asks to be kept, where its
// source is, its license and where that is written, that it is for
// non-commercial use, and what was changed.
func TestTheHawkthorneCreditsShipWithTheTheme(t *testing.T) {
	b, err := fs.ReadFile(assets.FS, "themes/hawkthorne/CREDITS.md")
	if err != nil {
		t.Fatal(err)
	}
	credits := string(b)
	for _, want := range []string{
		"Project Hawkthorne",
		"Copyright (c) 2012-2014 Project Hawkthorne",
		"https://github.com/hawkthorne/hawkthorne-journey",
		"CC BY-NC 4.0",
		"https://creativecommons.org/licenses/by-nc/4.0/",
		"non-commercial",
		"## What was changed",
		"halved",
		"cut to the office's poses",
		"re-paletted",
		"by hand",
	} {
		if !strings.Contains(credits, want) {
			t.Errorf("CREDITS.md does not say %q", want)
		}
	}
}

// hawkthorneEngine is an engine that draws with the hawkthorne theme's pack,
// its layouts parsed against it.
func hawkthorneEngine(tb testing.TB) *Engine {
	tb.Helper()
	p := hawkthorneWorld(tb).Pack
	if err := blueprint.Load(p); err != nil {
		tb.Fatal(err)
	}
	return NewEngine(p)
}

// hawkthorneIn is a still of the hawkthorne theme's first variant at noon on
// v, under the layout called name, with n of the sample cast at their desks.
func hawkthorneIn(w *world.World, name string, v layout.Viewport, n int) *Input {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	in := &Input{
		Viewport: v,
		Layout:   name,
		World:    w,
		Theme:    w.Variants[0],
		Timing:   clock.Full.Timing(now),
		Settled:  true,
		Scale:    1,
	}
	if n > 0 {
		in.Agents = refimg.SampleScene(now, sampleDesks, n)
	}
	return in
}

// hawkthorneChain is the hawkthorne layout and its fallbacks, in the order the
// office tries them.
var hawkthorneChain = []string{"hawkthorne", "hawkthorne-2"}

// sitterPoses are the poses an agent at its desk is drawn in, by the way its
// seat faces (figure's atHome and deskView): facing us it types, waits upright
// or sleeps in either of two poses; from behind it types or sits still.
var sitterPoses = map[art.Facing][]string{
	art.South: {"seated", "typing", "seated_sleeping", "seated_sleeping_alt"},
	art.North: {"seated_back", "typing_back"},
}

// sitterReach is every pixel some character of c can cover sitting at a seat
// facing f, as offsets from where the office places its sprite's top-left: the
// opaque pixels of every frame of every pose a sitter there takes, and of each
// a row higher, where its breath lifts it.
func sitterReach(p *art.Pack, c *world.CharacterFigures, f art.Facing) []image.Point {
	reach := map[image.Point]bool{}
	for i := range c.Characters {
		for _, pose := range sitterPoses[f] {
			name, _ := c.Draws(i, pose)
			for _, fr := range p.Named(name).Frames() {
				for y := range fr.H() {
					for x := range fr.W() {
						if px, _ := fr.Get(x, y); px.Opaque {
							reach[image.Pt(x, y)], reach[image.Pt(x, y-1)] = true, true
						}
					}
				}
			}
		}
	}
	return slices.Collect(maps.Keys(reach))
}

// TestNoOneSitsInsideTheDeepTablesEnds holds the owner's fix of 2026-11-30: the
// map's red chairs at the table's ends are decoration, not seats. Each end
// blocks all of its own width, so no agent can stand on the chair, and no
// waypoint lies inside either end's art, where a sitter would straddle the
// tabletop.
func TestNoOneSitsInsideTheDeepTablesEnds(t *testing.T) {
	w := hawkthorneWorld(t)
	ends := map[string]bool{
		"study_table_deep_end_west": true,
		"study_table_deep_end_east": true,
	}
	for name := range ends {
		e, ok := w.Pack.Furniture(name)
		if !ok {
			t.Fatalf("the hawkthorne pack has no %q", name)
		}
		if e.Footprint.X != e.Visual.X {
			t.Errorf("%s blocks %d of its %d columns: an agent can stand inside its end",
				name, e.Footprint.X, e.Visual.X)
		}
	}
	laidOut := 0
	for _, v := range layouttest.ShortPanes() {
		sc, ok := blueprint.Scene(w.Pack, "hawkthorne", v, 0, nil)
		if !ok {
			continue
		}
		laidOut++
		for _, f := range sc.Fixtures() {
			if !ends[f.Furniture] {
				continue
			}
			for i, wp := range sc.Waypoints {
				if f.Visual.Contains(wp.Pos) {
					t.Errorf("at %v, insets %v: waypoint %d (%v, %s) lies inside %s at %v",
						v.Size, v.Insets, i, wp.Pos, wp.Piece.Name, f.Furniture, f.Visual)
				}
			}
		}
	}
	if laidOut == 0 {
		t.Fatal("the hawkthorne layout laid out on no pane of the short sweep")
	}
}

// With every desk of the hawkthorne layout taken, no sitter covers another: at
// every pane of the short sweep where it lays out, no pixel any character of
// the cast draws at one desk, in any pose a sitter there takes, breathing in or
// out, is one another draws at another desk. And no sitter is pushed off its
// seat: each sprite's top-left, its breath's row above it too, lies where the
// office places it, inside the pane, not clamped to its top.
func TestNoHawkthorneSitterCoversAnother(t *testing.T) {
	w := hawkthorneWorld(t)
	room, c := w.Pack.Room(), w.Figures.Characters
	reach := map[art.Facing][]image.Point{}
	for f := range sitterPoses {
		reach[f] = sitterReach(w.Pack, c, f)
	}
	laidOut := 0
	for _, v := range layouttest.ShortPanes() {
		sc, ok := blueprint.Scene(w.Pack, "hawkthorne", v, 0, nil)
		if !ok {
			continue
		}
		laidOut++
		owner := map[image.Point]int{}
		reported := map[[2]int]bool{}
		for i, d := range sc.HomeDesks {
			seat := layout.DeskWalkAnchorFacing(w.Pack, d.At, d.Facing, sc.Inner)
			top := layout.Point{X: seat.X - room.CharacterSpriteW/2, Y: seat.Y - room.WalkingYOff}
			box := layout.Bounds{X: top.X, Y: top.Y - 1, W: room.CharacterSpriteW, H: room.CharacterSpriteH + 1}
			if box.Y < sc.Inner.Y || box.X < sc.Inner.X || box.Right() > sc.Inner.Right() || box.Bottom() > sc.Inner.Bottom() {
				t.Errorf("at %v, insets %v: desk %d's sitter, from %v, breathing in, leaves the pane's %v", v.Size, v.Insets, i, top, sc.Inner)
			}
			for _, off := range reach[d.Facing] {
				at := image.Pt(top.X+off.X, top.Y+off.Y)
				j, taken := owner[at]
				switch {
				case !taken:
					owner[at] = i
				case j != i && !reported[[2]int{j, i}]:
					reported[[2]int{j, i}] = true
					t.Errorf("at %v, insets %v: the sitters of desks %d (%v) and %d (%v) both draw %v",
						v.Size, v.Insets, j, sc.HomeDesks[j].At, i, d.At, at)
				}
			}
		}
	}
	if laidOut == 0 {
		t.Fatal("the hawkthorne layout laid out on no pane of the short sweep")
	}
}

// The door the agents come in by stands taller than they do: elevator_h is
// over character_sprite_h, and the door's art is the room's door size in each
// of its frames. At every pane of the short sweep where the layout builds, the
// door hangs inside the wall band: its top below the pane's top inset, its foot
// on the band's trim row.
func TestTheHawkthorneDoorStandsTallerThanItsAgents(t *testing.T) {
	w := hawkthorneWorld(t)
	room := w.Pack.Room()
	if room.ElevatorH <= room.CharacterSpriteH {
		t.Errorf("elevator_h %d; want it over character_sprite_h, %d", room.ElevatorH, room.CharacterSpriteH)
	}
	door := w.Pack.Named(w.Parts.Door.Elevator.Sprite)
	for i, fr := range door.Frames() {
		if fr.W() != room.ElevatorW || fr.H() != room.ElevatorH {
			t.Errorf("door frame %d is %dx%d; want elevator_w by elevator_h, %dx%d", i, fr.W(), fr.H(), room.ElevatorW, room.ElevatorH)
		}
	}
	laidOut := 0
	for _, v := range layouttest.ShortPanes() {
		sc, ok := blueprint.Scene(w.Pack, "hawkthorne", v, 0, nil)
		if !ok {
			continue
		}
		laidOut++
		d, trim := sc.DoorRect(), layout.WallTrimRow(room, sc.WallBandH())
		if d.Y < sc.Inner.Y || d.Bottom()-1 != trim {
			t.Errorf("at %v, insets %v: the door spans rows %d to %d; want it inside the band, from row %d down to its trim row %d",
				v.Size, v.Insets, d.Y, d.Bottom()-1, sc.Inner.Y, trim)
		}
	}
	if laidOut == 0 {
		t.Fatal("the hawkthorne layout laid out on no pane of the short sweep")
	}
}

// hawkthorneChainFloors is the smallest floor of each file of the hawkthorne
// layout's chain, laid out with pack, in the order the office tries them,
// failing t unless the chain is hawkthorneChain's: hawkthorne listed, its
// fallbacks loadable parts of it, not listed.
func hawkthorneChainFloors(t *testing.T, pack *art.Pack) []layout.Size {
	t.Helper()
	names := blueprint.Names()
	if !slices.Contains(names, "hawkthorne") {
		t.Errorf("Names() = %v; want it to hold hawkthorne", names)
	}
	floors := make([]layout.Size, 0, len(hawkthorneChain))
	for i, name := range hawkthorneChain {
		f, ok := blueprint.Named(pack, name)
		if !ok {
			t.Fatalf("Named(%s) is no layout of the hawkthorne pack: %v", name, blueprint.Check(pack, name))
		}
		if i > 0 && slices.Contains(names, name) {
			t.Errorf("Names() lists %s, a fallback of hawkthorne", name)
		}
		next := ""
		if i+1 < len(hawkthorneChain) {
			next = hawkthorneChain[i+1]
		}
		if f.Fallback != next {
			t.Errorf("%s falls back to %q; want %q", name, f.Fallback, next)
		}
		floors = append(floors, f.MinSize())
	}
	return floors
}

// The hawkthorne layout is listed, and its fallbacks are loadable parts of it,
// not listed. It lays out, itself or by a fallback, at every pane of the short
// sweep whose floor holds the smallest floor of a file of its chain, and reads
// too small at every other, with no panic; the theme draws a frame exactly
// where it lays out. Wherever it lays out it seats a facing pair of desks at
// least, and it lays out at the three reference panes.
func TestTheHawkthorneLayoutBuildsOrFallsBack(t *testing.T) {
	w, e := hawkthorneWorld(t), hawkthorneEngine(t)
	if err := blueprint.Check(w.Pack, "hawkthorne"); err != nil {
		t.Fatalf("the hawkthorne layout under its theme: %v", err)
	}
	floors := hawkthorneChainFloors(t, w.Pack)
	laidOut := 0
	for _, v := range layouttest.ShortPanes() {
		box, ok := layout.FloorBoxIn(w.Pack.Room(), v)
		fits := ok && slices.ContainsFunc(floors, func(least layout.Size) bool { return box.W >= least.W && box.H >= least.H })
		sc, built := blueprint.Scene(w.Pack, "hawkthorne", v, 0, nil)
		_, drawn := e.Render(hawkthorneIn(w, "hawkthorne", v, 0))
		switch {
		case fits != built:
			t.Errorf("at %v, insets %v: lays out %v, on a floor %v (fits a file of the chain: %v)", v.Size, v.Insets, built, box, fits)
		case drawn != built:
			t.Errorf("at %v, insets %v: lays out %v, draws %v", v.Size, v.Insets, built, drawn)
		case built && len(sc.HomeDesks) < 2:
			t.Errorf("at %v, insets %v: %d desks; want a facing pair at least", v.Size, v.Insets, len(sc.HomeDesks))
		case built:
			laidOut++
		}
	}
	if laidOut == 0 {
		t.Fatal("the hawkthorne layout laid out on no pane of the short sweep")
	}
	for _, p := range themePanes {
		if _, ok := blueprint.Scene(w.Pack, "hawkthorne", layout.Full(p.cols, 2*(p.rows-1)), 0, nil); !ok {
			t.Errorf("the hawkthorne layout does not lay out at the %dx%d reference pane", p.cols, p.rows)
		}
	}
}

// The hawkthorne theme on the office's layout, as --layout office chooses it,
// draws a frame at each reference pane with its agents at their desks, and
// nothing panics: the characters are drawn as they fall, at desks spaced for
// smaller figures.
func TestHawkthorneOnTheOfficeLayoutDraws(t *testing.T) {
	w, e := hawkthorneWorld(t), hawkthorneEngine(t)
	if err := blueprint.Check(w.Pack, blueprint.Office); err != nil {
		t.Fatalf("the office layout under the hawkthorne theme: %v", err)
	}
	for _, p := range themePanes {
		f, ok := e.Render(hawkthorneIn(w, blueprint.Office, layout.Full(p.cols, 2*(p.rows-1)), 12))
		switch {
		case !ok:
			t.Errorf("%dx%d: too small", p.cols, p.rows)
		case len(f.Placements) == 0:
			t.Errorf("%dx%d: no agent is drawn", p.cols, p.rows)
		}
	}
}

// Under the office theme, whose pack has none of the deep table's pieces, the
// hawkthorne layout is set aside: Check refuses it, naming a piece and the
// theme, and Named finds no such layout of the office's pack. The office theme
// still checks its own layout, and draws.
func TestTheHawkthorneLayoutIsSetAsideUnderTheOffice(t *testing.T) {
	office := officeWorld()
	err := blueprint.Check(office.Pack, "hawkthorne")
	if err == nil || !strings.Contains(err.Error(), "uses piece study_table_deep_") ||
		!strings.Contains(err.Error(), "which theme office has no entry for") {
		t.Errorf("Check(office, hawkthorne) = %v; want it refused for a deep table piece the office lacks", err)
	}
	if _, ok := blueprint.Named(office.Pack, "hawkthorne"); ok {
		t.Error("the hawkthorne layout is a layout of the office's pack")
	}
	if err := blueprint.Check(office.Pack, office.Layout); err != nil {
		t.Errorf("the office theme's own layout: %v", err)
	}
	if _, ok := testEngine(t).Render(inputAt(168, 116)); !ok {
		t.Error("the office theme does not draw at 168x116")
	}
}

// The hawkthorne theme's frame net: each of its variants drawn whole at the
// three reference panes at the office net's five moments (themeMoments), under
// its own layout, with the study room's net cast (studyRoomCast): ten agents,
// who wear the first ten of the cast, Jeff to Buddy, and the subagent of the
// first, who wears Jeff with its team's cap. One SHA-256 of the pixel buffer a
// frame, recorded in testdata/hawkthorne-frames.golden. Record it only on
// purpose:
//
//	go test ./internal/scene -run TestTheHawkthorneThemeDrawsItsFrames -update-hawkthorne-frames
//
// Set HAWKTHORNE_FRAMES_DIR to a folder to have each frame that differs from
// the golden, or that it lacks, written there as a PNG, and every frame as it
// is recorded.
var updateHawkthorneFrames = flag.Bool("update-hawkthorne-frames", false, "record testdata/hawkthorne-frames.golden")

const hawkthorneFramesGolden = "testdata/hawkthorne-frames.golden"

func TestTheHawkthorneThemeDrawsItsFrames(t *testing.T) {
	net := drawCastFrames(t, hawkthorneWorld(t), hawkthorneEngine)
	checkFrameNet(t, net, hawkthorneFramesGolden, "-update-hawkthorne-frames",
		*updateHawkthorneFrames, os.Getenv("HAWKTHORNE_FRAMES_DIR"))
}
