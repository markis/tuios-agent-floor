// Package figure holds what an agent looks like and where it is drawn: its colors,
// the sprite it is drawn in and the frames of it in its own colors; its place at
// its desk, what rides on it there, and what the desk shows of it. A look is a
// function of the theme's figures and the agent's id and working directory
// alone, or in a cast of the index it was given (CharacterOf), a place of the
// Input alone, and no slot is ever changed.
package figure

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// Overrides are an agent's own colors, which its sprites take in place of the
// pack's.
type Overrides struct{ Shirt, Pants, Hair, Skin pix.RGB }

// OverridesOf is s's colors, unlit, from the tables of r, its theme's figures:
// its outfit by where it works, its hair and skin by who it is.
func OverridesOf(s *agent.Slot, r *world.RecolourFigures) Overrides {
	id := uint64(s.ID)
	o := r.Outfits[rng.Spread(OutfitSeed(s), len(r.Outfits))]
	return Overrides{
		Shirt: o.Shirt,
		Pants: o.Pants,
		Hair:  r.Hairs[rng.Spread(id/7, len(r.Hairs))],
		Skin:  r.Skins[rng.Spread(id/13, len(r.Skins))],
	}
}

// palette is o on the keys its figures recolor.
func (o Overrides) palette(k world.FigureKeys) map[rune]art.Pixel {
	return map[rune]art.Pixel{
		k.Shirt: {C: o.Shirt, Opaque: true},
		k.Pants: {C: o.Pants, Opaque: true},
		k.Hair:  {C: o.Hair, Opaque: true},
		k.Skin:  {C: o.Skin, Opaque: true},
	}
}

// OutfitSeed picks s's outfit: the name of its working directory, whatever its
// case and wherever it is checked out, so that those at work on one thing dress
// alike. With no such name it is the agent's id. It may change while the agent
// lives, when its working directory is learned late.
func OutfitSeed(s *agent.Slot) uint64 {
	if s.UnknownCwd {
		return uint64(s.ID)
	}
	name, ok := agent.CwdBasename(s.Cwd)
	if ok {
		// what is safe to show of a name can be none
		name, ok = agent.CwdBasename(agent.DisplaySafe(name))
	}
	if !ok {
		return uint64(s.ID)
	}
	name = lower(name)
	var h uint64
	for i := range len(name) {
		h = h*131 + uint64(name[i])
	}
	return rng.SplitMix64(h)
}

// lower is s in lowercase by Unicode's full mapping, as Rust has it and
// strings.ToLower does not: İ keeps its dot, and a sigma that ends a word is ς.
func lower(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i, r := range s {
		switch {
		case r == 'İ':
			b.WriteString("i\u0307")
		case r == 'Σ' && endsWord(s[:i], s[i+len("Σ"):]):
			b.WriteRune('ς')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// endsWord is Unicode's Final_Sigma: a letter that has case comes before, and
// none after, past what case ignores.
func endsWord(before, after string) bool {
	last, _ := utf8.DecodeLastRuneInString(strings.TrimRightFunc(before, caseIgnorable))
	first, _ := utf8.DecodeRuneInString(strings.TrimLeftFunc(after, caseIgnorable))
	return cased(last) && !cased(first)
}

// cased is Unicode's Cased.
func cased(r rune) bool {
	return unicode.In(r, unicode.Lu, unicode.Ll, unicode.Lt, unicode.Other_Uppercase, unicode.Other_Lowercase)
}

// caseIgnorable is Unicode's Case_Ignorable: marks, modifiers and formats, and
// the punctuation that stands within a word.
func caseIgnorable(r rune) bool {
	return unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk) ||
		strings.ContainsRune("'.:\u00b7\u0387\u055f\u05f4\u2018\u2019\u2024\u2027\ufe13\ufe52\ufe55\uff07\uff0e\uff1a", r)
}

// WorkTint is skin lit by a screen that shows work of the hue tool, share of
// the way to it (RecolourFigures.ScreenShare).
func WorkTint(skin, tool pix.RGB, share float32) pix.RGB { return pix.Blend(skin, tool, share) }

// WorkGlow is the hue of the work s's screen shows; nil unless it is running.
func WorkGlow(s *agent.Slot, glow *theme.ToolGlowColors) *pix.RGB {
	if s.State.Kind != agent.ActivityRunning {
		return nil
	}
	kind := agent.ToolOther
	if s.State.Item != nil {
		kind = s.State.Item.Kind
	}
	return new(glow.ForKind(kind))
}

// CapInk is the ink, one of inks (its theme's figures', world.Figures.CapInks),
// of the cap a subagent of parent wears: one for its whole team.
func CapInk(parent agent.ID, inks []pix.RGB) pix.RGB {
	return inks[rng.Spread(uint64(parent), len(inks))]
}

// deskView is what shows of base, a pose seen from the front, at a desk whose
// seat faces f. From behind, a pose with no back view of its own shows the still
// one rather than a face at the window.
func deskView(base poseName, f art.Facing) poseName {
	switch {
	case f != art.North:
		return base
	case base == poseTyping:
		return poseTypingBack
	}
	return poseSeatedBack
}

// CharacterOf is the character, of c's, that an agent given the cast index
// wears (scene.Engine hands them out), and which of c's recolour sets it wears
// it in: -1 for its own colors. The first round through the cast wears each
// character in its own colors, and each round after in the next set. Past the
// last set the rounds take the sets again from the first, rather than the
// characters' own colors, which the first round wears: with seven characters
// and two sets, the eighth agent (index 7) wears the first character in the
// first set, the fifteenth in the second, and the twenty-second in the first
// again. With no sets every round wears its own colors.
func CharacterOf(index int, c *world.CharacterFigures) (int, int) { //nolint:gocritic // (character, set): nonamedreturns forbids names
	index = max(index, 0)
	n := len(c.Characters)
	round := index / n
	if round == 0 || len(c.RecolourSets) == 0 {
		return index % n, -1
	}
	return index % n, (round - 1) % len(c.RecolourSets)
}

// castPalette is the recolour set of c's at that index on c's recolour keys;
// nil for -1, a character's own colors.
func castPalette(set int, c *world.CharacterFigures) map[rune]art.Pixel {
	if set < 0 {
		return nil
	}
	over := make(map[rune]art.Pixel, len(c.RecolourKeys))
	for i, k := range c.RecolourKeys {
		over[k] = art.Pixel{C: c.RecolourSets[set][i], Opaque: true}
	}
	return over
}

// artOf is the art that draws p, a Placement's piece, for one given the cast
// index in figures f, of pack: in a cast, the art its character draws the
// pose p names in (Placement.Piece); else p's own, with figures that recolor
// or with none.
func artOf(pack *art.Pack, f *world.Figures, index int, p art.Piece) *art.Sprite {
	if f != nil && f.Characters != nil {
		ch, _ := CharacterOf(index, f.Characters)
		if name, ok := f.Characters.Draws(ch, p.Name()); ok {
			if s := pack.Named(name); s != nil {
				return s
			}
		}
	}
	return pack.Piece(p)
}
