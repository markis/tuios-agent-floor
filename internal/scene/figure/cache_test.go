package figure

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// people are the pieces a person is drawn in.
var people = []art.Piece{
	art.Seated, art.Typing, art.Standing, art.Walking, art.WalkingBack, art.SeatedSleeping, art.SeatedSleepingAlt,
	art.HoldingCoffee, art.BackCouch, art.WalkingCoffee, art.SideSeated, art.SeatedBack, art.TypingBack,
}

func bundled(t *testing.T) *art.Pack {
	t.Helper()
	pack, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	return pack
}

// officeCache is a cache of pack's frames in the office theme's figures, as the
// engine dresses its own.
func officeCache(pack *art.Pack) *Cache {
	c := NewCache(pack)
	c.Wear(&worldtest.Office().Figures)
	return c
}

// size is how many frames c holds.
func (c *Cache) size() int {
	n := 0
	for _, w := range c.agents {
		n += len(w.frames)
	}
	return n
}

func sameFrame(a, b *art.Frame) bool {
	return a.W() == b.W() && a.H() == b.H() && slices.Equal(a.Cells(), b.Cells())
}

// paletteOf is o by the keys a character is drawn in, written out: what a frame
// is checked against never comes from the code that makes it.
func paletteOf(o Overrides) map[rune]art.Pixel {
	return map[rune]art.Pixel{
		'B': {C: o.Shirt, Opaque: true},
		'P': {C: o.Pants, Opaque: true},
		'H': {C: o.Hair, Opaque: true},
		'S': {C: o.Skin, Opaque: true},
	}
}

// Ports of S/frame_cache.rs. A frame that is made anew is another frame.

func TestNewCacheIsEmptyThenPopulatedAfterGetOrMake(t *testing.T) {
	c := officeCache(bundled(t))
	if c.size() != 0 {
		t.Errorf("a new cache holds %d", c.size())
	}
	slot := makeSlot(idOf("/fc/a.jsonl"), agent.IdleActivity())
	first := c.Frame(slot, Pose{Piece: art.Standing})
	if c.size() != 1 {
		t.Errorf("it holds %d", c.size())
	}
	if c.Frame(slot, Pose{Piece: art.Standing}) != first {
		t.Error("a cached pose must not recolor")
	}
	if c.size() != 1 {
		t.Errorf("it holds %d", c.size())
	}
}

func TestOutfitSeedChangeDropsOnlyThatAgentsEntries(t *testing.T) {
	a := makeSlotCwd("/fc/a.jsonl", "/work/one", false)
	b := makeSlotCwd("/fc/b.jsonl", "/work/seven", false)
	c := officeCache(bundled(t))
	standing, sitting := Pose{Piece: art.Standing}, Pose{Piece: art.Seated}
	ofA, ofB := c.Frame(a, standing), c.Frame(b, standing)
	c.Frame(a, sitting)
	if c.size() != 3 {
		t.Errorf("it holds %d", c.size())
	}

	// another directory of that name
	a.Cwd = "/elsewhere/ONE"
	if c.Frame(a, standing) != ofA {
		t.Error("an unchanged outfit seed must not evict")
	}

	a.Cwd = "/work/two"
	if c.Frame(a, standing) == ofA {
		t.Error("a changed outfit seed must drop the agent's stale-outfit frames")
	}
	if c.size() != 2 {
		t.Errorf("it holds %d: the stale sitting frame must go too", c.size())
	}
	if c.Frame(b, standing) != ofB {
		t.Error("another agent's frames must be untouched")
	}
}

// Ports of S/pixel_painter/tests.rs, of the base art.

// recolors reports whether recoloring key changes some pixel of frame i of s.
func recolors(s *art.Sprite, i int, key rune) bool {
	sentinel := art.Pixel{C: pix.RGB{R: 1, G: 2, B: 3}, Opaque: true}
	return !sameFrame(s.FrameAt(i), s.Recolored(i, map[rune]art.Pixel{key: sentinel}))
}

// A key no character frame draws recolors nothing, so every agent would wear the
// pack's own color there: standing shows all four.
func TestTheBundledPackDrawsEveryKeyAnAgentRecolors(t *testing.T) {
	pack := bundled(t)
	o := OverridesOf(makeSlot(1, agent.IdleActivity()), officeLooks())
	if want := paletteOf(o); !maps.Equal(o.palette(officeLooks().Keys), want) {
		t.Errorf("recolors %v, want %v", o.palette(officeLooks().Keys), want)
	}
	for key := range paletteOf(o) {
		if !recolors(pack.Piece(art.Standing), 0, key) {
			t.Errorf("no standing pixel is drawn in %q", key)
		}
	}
}

// Hair and shirt show in every pose, even face-down asleep, and they are how a
// viewer tells two agents apart: every frame draws them in a key the agent's
// recolor reaches (the key itself or one of its ramps), or it shows every agent
// in the pack's own colors. Skin and pants may be out of sight.
func TestEveryCharacterFrameAtEveryDensityRecolorsHairAndShirt(t *testing.T) {
	pack := bundled(t)
	for _, p := range people {
		s := pack.Piece(p)
		for i := range s.Frames() {
			for _, key := range []rune{officeLooks().Keys.Hair, officeLooks().Keys.Shirt} {
				if !recolors(s, i, key) {
					t.Errorf("%s frame %d draws nothing the %q recolor reaches", p.Name(), i, key)
				}
			}
		}
	}
}

func TestCwdBackfillInvalidatesCachedOutfitFrames(t *testing.T) {
	pack := bundled(t)
	unknown := makeSlotCwd("/p/heal.jsonl", "", true)
	// A directory whose outfit differs from the fallback by id, or the assertion
	// has no teeth.
	var healed *agent.Slot
	for i := range 64 {
		h := makeSlotCwd("/p/heal.jsonl", fmt.Sprintf("/repo/team%d", i), false)
		if OverridesOf(h, officeLooks()).Shirt != OverridesOf(unknown, officeLooks()).Shirt {
			healed = h
			break
		}
	}
	if healed == nil {
		t.Fatal("no directory lands on a different outfit than the fallback")
	}
	paint := func(c *Cache, s *agent.Slot) []pix.RGB {
		buf := pix.NewBuffer(24, 24, pix.RGB{})
		art.Blit(c.Frame(s, Pose{Piece: art.Seated}), 2, 2, buf)
		return buf.Pix()
	}
	c := officeCache(pack)
	before, after := paint(c, unknown), paint(c, healed)
	fresh := paint(officeCache(pack), healed)
	if slices.Equal(before, after) {
		t.Error("the healed cwd must change the painted outfit")
	}
	if !slices.Equal(after, fresh) {
		t.Error("the healed repaint must match a fresh one, not the stale cached outfit")
	}
}

// The half of it that is the frame's own: a pose is drawn in its frame, its
// facing and the glow of its agent's work, and unlit where it has none.
func TestAPoseIsItsPlacementsFrameFacingAndGlow(t *testing.T) {
	pack := bundled(t)
	glow := &worldtest.Variants()[0].ToolGlow
	typing := makeSlot(idOf("/pose.jsonl"), agent.RunningActivity(&agent.ToolUse{
		Detail: new("Edit src/main.rs"), Kind: agent.ToolEdit,
	}))
	turn := makeSlot(typing.ID, agent.RunningActivity(nil))
	c := officeCache(pack)
	drawnIn := func(piece art.Piece, skin pix.RGB, frame int, flip bool) *art.Frame {
		o := OverridesOf(typing, officeLooks())
		o.Skin = skin
		f := pack.Piece(piece).Recolored(frame, paletteOf(o))
		if flip {
			return f.MirrorH()
		}
		return f
	}
	drawn := func(skin pix.RGB, frame int, flip bool) *art.Frame { return drawnIn(art.Typing, skin, frame, flip) }
	skin, share := OverridesOf(typing, officeLooks()).Skin, officeLooks().ScreenShare
	edit := WorkTint(skin, glow.Edit, share)
	for _, p := range []struct {
		name string
		slot *agent.Slot
		pose Pose
		want *art.Frame
	}{
		{"an edit", typing, Pose{art.Typing, 3, true, WorkGlow(typing, glow)}, drawn(edit, 0, true)},
		{"its second frame", typing, Pose{art.Typing, 1, false, WorkGlow(typing, glow)}, drawn(edit, 1, false)},
		{"a turn between items", turn, Pose{art.Typing, 1, true, WorkGlow(turn, glow)}, drawn(WorkTint(skin, glow.Default, share), 1, true)},
		{"unlit", typing, Pose{Piece: art.Typing, Frame: 1, Flip: true}, drawn(skin, 1, true)},
		{"lit black", typing, Pose{art.Typing, 1, true, &pix.RGB{}}, drawn(WorkTint(skin, pix.RGB{}, share), 1, true)},
		// typing art shows no pants; standing art shows all four colors
		{"a stander", typing, Pose{Piece: art.Standing}, drawnIn(art.Standing, skin, 0, false)},
		{"a lit stander", typing, Pose{art.Standing, 0, false, &glow.Edit}, drawnIn(art.Standing, edit, 0, false)},
	} {
		if got := c.Frame(p.slot, p.pose); !sameFrame(got, p.want) {
			t.Errorf("%s is drawn otherwise", p.name)
		}
	}
	if c.size() != 7 {
		t.Errorf("it holds %d frames, want one for each look", c.size())
	}
	colors := map[pix.RGB]bool{edit: true}
	for _, px := range paletteOf(OverridesOf(typing, officeLooks())) {
		colors[px.C] = true
	}
	if len(colors) != 5 {
		t.Errorf("%d colors: the four and the lit skin must differ for this to see one in another's place", len(colors))
	}
	if sameFrame(drawn(skin, 1, true), drawn(edit, 1, true)) ||
		sameFrame(drawn(skin, 1, true), drawn(skin, 1, false)) || sameFrame(drawn(skin, 1, true), drawn(skin, 0, true)) {
		t.Error("the looks must differ for this to see one")
	}
}

// Unflipped, a character is drawn as its art faces; a flip alone mirrors it.
func TestAnUnflippedCharacterFacesTheWayItsArtDoes(t *testing.T) {
	pack := bundled(t)
	opaque := func(f *art.Frame) []bool {
		out := make([]bool, 0, len(f.Cells()))
		for _, p := range f.Cells() {
			out = append(out, p.Opaque)
		}
		return out
	}
	side := pack.Piece(art.SideSeated).FrameAt(0)
	slot := makeSlot(idOf("/face.jsonl"), agent.IdleActivity())
	c := officeCache(pack)
	if !slices.Equal(opaque(c.Frame(slot, Pose{Piece: art.SideSeated})), opaque(side)) {
		t.Error("unflipped, it faces another way than its art")
	}
	if !slices.Equal(opaque(c.Frame(slot, Pose{Piece: art.SideSeated, Flip: true})), opaque(side.MirrorH())) {
		t.Error("flipped, it is not its art mirrored")
	}
	if slices.Equal(opaque(side), opaque(side.MirrorH())) {
		t.Fatal("the side view must be asymmetric for this to see a flip")
	}
}

func TestEveryInputOfALookIsPartOfItsKey(t *testing.T) {
	c := officeCache(bundled(t))
	slot, twin := makeSlot(8, agent.IdleActivity()), makeSlot(9, agent.IdleActivity())
	red, blue := pix.RGB{R: 255}, pix.RGB{B: 255}
	poses := []Pose{
		{Piece: art.Typing},
		{Piece: art.TypingBack},
		{Piece: art.Typing, Frame: 1},
		{Piece: art.Typing, Flip: true},
		{Piece: art.Typing, Glow: &red},
		{Piece: art.Typing, Glow: &blue},
		{Piece: art.Typing, Glow: &pix.RGB{}},
	}
	seen := map[*art.Frame]bool{}
	for _, s := range []*agent.Slot{slot, twin} {
		for _, p := range poses {
			seen[c.Frame(s, p)] = true
		}
	}
	if want := 2 * len(poses); len(seen) != want || c.size() != want {
		t.Errorf("%d frames, %d held, want %d", len(seen), c.size(), want)
	}
	// a glow is its color, not where that is kept
	again := red
	if !seen[c.Frame(slot, Pose{Piece: art.Typing, Glow: &again})] || c.size() != 2*len(poses) {
		t.Error("one glow from elsewhere is another frame")
	}
	red = blue
	if f := c.Frame(slot, Pose{Piece: art.Typing, Glow: &again}); sameFrame(f, c.Frame(slot, Pose{Piece: art.Typing, Glow: &red})) {
		t.Error("a glow that changed where it is kept changed a held frame")
	}
}

// An index that only counts up shows the frames there are, and holds no more.
func TestAFrameIndexPastTheLastHoldsNothingNew(t *testing.T) {
	pack := bundled(t)
	slot := makeSlot(8, agent.IdleActivity())
	over := paletteOf(OverridesOf(slot, officeLooks()))
	for _, p := range people {
		c := officeCache(pack)
		frames := len(pack.Piece(p).Frames())
		first := c.Frame(slot, Pose{Piece: p})
		for i := range 1000 {
			f := c.Frame(slot, Pose{Piece: p, Frame: i})
			if i < frames && !sameFrame(f, pack.Piece(p).Recolored(i, over)) {
				t.Errorf("%s: index %d is not its frame", p.Name(), i)
			}
			if i >= frames && f != first {
				t.Fatalf("%s: index %d is not the first frame", p.Name(), i)
			}
		}
		if c.Frame(slot, Pose{Piece: p, Frame: -1}) != first {
			t.Errorf("%s: an index below 0 is not the first frame", p.Name())
		}
		if c.size() != frames {
			t.Errorf("%s: it holds %d, want %d", p.Name(), c.size(), frames)
		}
	}
}

func TestRetainDropsTheGoneAndTheChanged(t *testing.T) {
	c := officeCache(bundled(t))
	stays, goes, moves := makeSlotCwd("/1", "/w/one", false), makeSlotCwd("/2", "/w/two", false), makeSlotCwd("/3", "/w/three", false)
	p := Pose{Piece: art.Seated}
	kept := c.Frame(stays, p)
	c.Frame(goes, p)
	c.Frame(moves, p)
	moved := moves.Clone()
	moved.Cwd = "/w/another"
	newcomer := makeSlot(99, agent.IdleActivity())
	c.Retain(map[agent.ID]*agent.Slot{stays.ID: stays, moves.ID: moved, newcomer.ID: newcomer, goes.ID: nil})
	if c.size() != 1 || len(c.agents) != 1 {
		t.Errorf("%d frames of %d agents, want the one who stayed", c.size(), len(c.agents))
	}
	if c.Frame(stays, p) != kept {
		t.Error("who stayed is recolored")
	}
	c.Retain(nil)
	if c.size() != 0 || len(c.agents) != 0 {
		t.Errorf("%d frames of %d agents in an empty office", c.size(), len(c.agents))
	}
}

func TestTenThousandAgentsLeaveACacheNoLargerThanTheLivingOnes(t *testing.T) {
	const atOnce = 16
	glow := worldtest.Variants()[0].ToolGlow.Edit
	poses := []Pose{{Piece: art.Seated}, {Piece: art.Typing, Glow: &glow}}
	c := officeCache(bundled(t))
	living := map[agent.ID]*agent.Slot{}
	slotOf := func(n int) *agent.Slot { return makeSlot(idOf(fmt.Sprintf("/%d.jsonl", n)), agent.IdleActivity()) }
	for n := range 10_000 {
		s := slotOf(n)
		living[s.ID] = s
		delete(living, slotOf(n-atOnce).ID)
		for _, p := range poses {
			c.Frame(s, p)
		}
		c.Retain(living)
		if c.size() > len(living)*len(poses) || len(c.agents) > len(living) || len(living) > atOnce {
			t.Fatalf("agent %d: %d frames of %d agents, %d living", n, c.size(), len(c.agents), len(living))
		}
	}
	if c.size() != atOnce*len(poses) {
		t.Errorf("it holds %d, want the living ones' %d", c.size(), atOnce*len(poses))
	}
}

func TestAFrameLeavesItsSlotAndItsArtAsTheyWere(t *testing.T) {
	pack, untouched := bundled(t), bundled(t)
	c := officeCache(pack)
	slot := makeSlotCwd("/a.jsonl", "/work/App", false)
	before := slot.Clone()
	for _, p := range people {
		c.Frame(slot, Pose{Piece: p, Glow: &pix.RGB{G: 255}, Flip: true})
		if !sameFrame(pack.Piece(p).FrameAt(0), untouched.Piece(p).FrameAt(0)) {
			t.Errorf("%s changed", p.Name())
		}
	}
	c.Retain(map[agent.ID]*agent.Slot{slot.ID: slot})
	if !slot.Equal(before) {
		t.Errorf("%+v, was %+v", slot, before)
	}
}

// A cache dressed in other figures drops what it made in the ones before, and
// one dressed again in the same keeps it.
func TestACacheDressedInOtherFiguresMakesItsFramesAnew(t *testing.T) {
	var figures [2]*world.Figures
	for i := range figures {
		w, err := world.Load("office")
		if err != nil {
			t.Fatal(err)
		}
		figures[i] = &w.Figures
	}
	c := NewCache(bundled(t))
	slot := makeSlot(idOf("/fc/a.jsonl"), agent.IdleActivity())
	p := Pose{Piece: art.Standing}
	c.Wear(figures[0])
	made := c.Frame(slot, p)
	c.Wear(figures[0])
	if c.Frame(slot, p) != made {
		t.Error("dressed again in the same figures, the cache made its frame anew")
	}
	c.Wear(figures[1])
	if c.size() != 0 {
		t.Errorf("dressed in other figures, the cache holds %d frames made in the ones before", c.size())
	}
	if c.Frame(slot, p) == made {
		t.Error("dressed in other figures, the cache gives the frame it made in the ones before")
	}
}
