// Package figure holds what an agent looks like and where it is drawn: its colors,
// the sprite it is drawn in and the frames of it in its own colors; its place at
// its desk, what rides on it there, and what the desk shows of it. A look is a
// function of the theme's figures and the agent's id and working directory
// alone, a place of the Input alone, and no slot is ever changed.
package figure

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/rng"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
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

// CapInk is the ink, one of r's, of the cap a subagent of parent wears: one for
// its whole team.
func CapInk(parent agent.ID, r *world.RecolourFigures) pix.RGB {
	return r.CapInks[rng.Spread(uint64(parent), len(r.CapInks))]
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
