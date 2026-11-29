package figure

import (
	"image"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
)

// castFigures is a cast of two drawn in the office's pieces: ada in each
// pose's own, and bo in seated_sleeping_alt's art, whose head is elsewhere
// (seen from above, at 5,3), but for her walks, in walking_back's. A
// recolour set over the office's shirt, pants and hair; one cap ink.
func castFigures() *world.Figures {
	ada, bo := map[string]string{}, map[string]string{}
	for _, pose := range world.PoseNames {
		ada[pose], bo[pose] = pose, "seated_sleeping_alt"
	}
	for _, walk := range []string{"walking", "walking_back", "walking_coffee"} {
		bo[walk] = "walking_back"
	}
	return &world.Figures{Kind: "characters", Characters: &world.CharacterFigures{
		Characters:   []world.Character{{Name: "ada", Poses: ada}, {Name: "bo", Poses: bo}},
		Aliases:      map[string]string{},
		RecolourKeys: []rune{'B', 'P', 'H'},
		RecolourSets: [][]pix.RGB{{{R: 0xf0, G: 0x01, B: 0x02}, {R: 0x03, G: 0xf1, B: 0x04}, {R: 0x05, G: 0x06, B: 0xf2}}},
		CapInks:      []pix.RGB{{R: 0x12, G: 0x34, B: 0x56}},
	}}
}

// setOver is the first recolour set of castFigures on its keys.
func setOver() map[rune]art.Pixel {
	c := castFigures().Characters
	over := map[rune]art.Pixel{}
	for i, k := range c.RecolourKeys {
		over[k] = art.Pixel{C: c.RecolourSets[0][i], Opaque: true}
	}
	return over
}

// An index past the cast wears the character it comes round to, recoloured
// by the sets in turn; past the last set the rounds take the sets again from
// the first. A cast with no sets wears its own colors in every round.
func TestAnIndexPastTheCastTakesTheRecolourSetsInTurn(t *testing.T) {
	seven := &world.CharacterFigures{Characters: make([]world.Character, 7), RecolourSets: make([][]pix.RGB, 2)}
	for _, c := range []struct{ index, character, set int }{
		{0, 0, -1}, {6, 6, -1}, // the first round, in their own colors
		{7, 0, 0}, {13, 6, 0}, // the eighth agent: the first character in the first set
		{14, 0, 1}, {20, 6, 1}, // the fifteenth: the first in the second
		{21, 0, 0}, {22, 1, 0}, {35, 0, 0}, {42, 0, 1}, // the twenty-second: the first set again
	} {
		if ch, set := CharacterOf(c.index, seven); ch != c.character || set != c.set {
			t.Errorf("index %d wears character %d in set %d, want %d in %d", c.index, ch, set, c.character, c.set)
		}
	}
	bare := &world.CharacterFigures{Characters: make([]world.Character, 7)}
	for _, index := range []int{0, 7, 14, 21} {
		if ch, set := CharacterOf(index, bare); ch != index%7 || set != -1 {
			t.Errorf("with no sets, index %d wears character %d in set %d, want %d in its own colors", index, ch, set, index%7)
		}
	}
}

// A cache dressed in a cast draws each agent in the art of the character its
// index gives it, in that character's own colors the first time round and in
// a recolour set after: never in the pose's own piece, never by where it works,
// and never lit, as a cast names no skin to light.
func TestACacheDrawsACastAgentInItsCharactersArtAndSet(t *testing.T) {
	pack := bundled(t)
	c := NewCache(pack)
	c.Wear(castFigures())
	c.Cast(map[agent.ID]int{1: 0, 2: 1, 3: 2, 4: 3})
	glow := pix.RGB{G: 0xff}
	for _, w := range []struct {
		id   agent.ID
		art  art.Piece
		over map[rune]art.Pixel
	}{
		{1, art.Standing, nil},                // ada
		{2, art.SeatedSleepingAlt, nil},       // bo
		{3, art.Standing, setOver()},          // ada, the second time round
		{4, art.SeatedSleepingAlt, setOver()}, // bo, the second time round
		{5, art.Standing, nil},                // none given: the first
	} {
		s := makeSlot(w.id, agent.IdleActivity())
		want := pack.Piece(w.art).Recolored(0, w.over)
		if got := c.Frame(s, Pose{Piece: art.Standing}); !sameFrame(got, want) {
			t.Errorf("agent %d standing is not %s's art in its colors", w.id, w.art.Name())
		}
		if got := c.Frame(s, Pose{Piece: art.Standing, Glow: &glow}); !sameFrame(got, want) {
			t.Errorf("agent %d lit is not as it is unlit", w.id)
		}
		if got := c.Art(w.id, art.Standing); got != pack.Piece(w.art) {
			t.Errorf("agent %d stands in other art than %s", w.id, w.art.Name())
		}
		moved := s.Clone()
		moved.Cwd = "/somewhere/else"
		c.Retain(map[agent.ID]*agent.Slot{w.id: moved})
		if got := c.Frame(moved, Pose{Piece: art.Standing}); !sameFrame(got, want) {
			t.Errorf("agent %d, working elsewhere, is drawn otherwise", w.id)
		}
	}
	if sameFrame(pack.Piece(art.Standing).Recolored(0, setOver()), pack.Piece(art.Standing).FrameAt(0)) {
		t.Fatal("the set must show for this to see it")
	}
}

// A cast agent is drawn wherever it is in its character's art for its pose:
// its placement names the pose, and the cap a subagent wears sits on the head
// its character's art marks, in its cast's ink.
func TestACastAgentIsPlacedInItsCharactersArt(t *testing.T) {
	cast := castFigures()
	pack := bundled(t)
	poses := map[string]bool{}
	for _, sub := range []bool{false, true} {
		placed := everyPoseDressed(t, func(in *Input) {
			in.Figures, in.Cast = cast, map[agent.ID]int{}
			for _, s := range in.Agents.Agents {
				in.Cast[s.ID] = 1 // bo
				if sub {
					s.ParentID = new(agent.ID(77))
				}
			}
		})
		for i := range placed {
			p := &placed[i]
			poses[p.Piece.Name()] = true
			name, ok := cast.Characters.Draws(1, p.Piece.Name())
			if !ok {
				t.Errorf("figure %d is placed as %s, which is no pose", i, p.Piece.Name())
				continue
			}
			c, capped := capOf(p)
			switch {
			case capped != sub:
				t.Errorf("figure %d (%s), a subagent %t, wears a cap %t", i, p.Piece.Name(), sub, capped)
			case capped:
				checkCapOn(t, p, &c, pack.Named(name), cast.Characters.CapInks[0])
			}
		}
	}
	if len(poses) != len(world.PoseNames) {
		t.Errorf("the floors place %d poses, want all %d", len(poses), len(world.PoseNames))
	}
}

// capOf is the cap p wears; false for none.
func capOf(p *Placement) (Effect, bool) {
	for _, e := range p.Effects {
		if e.Kind == SubagentCap {
			return e, true
		}
	}
	return Effect{}, false
}

// checkCapOn fails t unless c, the cap p wears, sits on the head a marks in p's
// frame, mirrored with it, in ink.
func checkCapOn(t *testing.T, p *Placement, c *Effect, a *art.Sprite, ink pix.RGB) {
	t.Helper()
	head, view, _ := a.Head(p.Frame)
	brow := head.X
	if p.Flip {
		brow = a.FrameAt(p.Frame).W() - 1 - head.X
	}
	want := image.Pt(p.TopLeft.X+brow, p.TopLeft.Y+head.Y)
	if c.View != view || image.Pt(c.At.X, c.At.Y) != want || c.Ink != ink {
		t.Errorf("%s wears its cap %s at %v in %v, want %s at %v in %v", p.Piece.Name(), c.View, c.At, c.Ink, view, want, ink)
	}
}

// A cast names no skin, so the screen's work lights no face in it, whatever
// the theme's signals say.
func TestACastLightsNoFace(t *testing.T) {
	s := officeOf(t)
	slot := atDesk(1, 0, agent.RunningActivity(&agent.ToolUse{Kind: agent.ToolEdit}))
	in := inputOf(t, s, rigNow, clock.Full, slot)
	if p := Place(in); len(p) != 1 || p[0].Glow == nil {
		t.Fatal("in the office, a typist's face is lit")
	}
	in.Figures = castFigures()
	if p := Place(in); len(p) != 1 || p[0].Glow != nil {
		t.Errorf("in a cast, a typist's face is lit: %v", p)
	}
}
