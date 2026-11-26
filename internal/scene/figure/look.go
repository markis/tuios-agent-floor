// Package figure holds what an agent looks like and where it is drawn: its colors,
// the sprite it is drawn in and the frames of it in its own colors; its place at
// its desk, what rides on it there, and what the desk shows of it. A look is a
// function of the agent's id and working directory alone, a place of the Input
// alone, and no slot is ever changed.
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
)

// The palette keys a character sprite draws its shirt, hair, skin and pants in.
const (
	shirtKey = 'B'
	hairKey  = 'H'
	skinKey  = 'S'
	pantsKey = 'P'
)

// screenShare is how far a screen at work tints its user's skin.
const screenShare = 0.18

// outfit is a shirt and the pants that go with it: whole combinations, so that
// no pairing clashes.
type outfit struct{ shirt, pants pix.RGB }

var outfits = [...]outfit{
	// warm
	{pix.RGB{R: 0xee, G: 0xe1, B: 0xc6}, pix.RGB{R: 0x4a, G: 0x2b, B: 0x3d}}, // cream and plum
	{pix.RGB{R: 0xc9, G: 0x7b, B: 0x5e}, pix.RGB{R: 0x6b, G: 0x57, B: 0x3d}}, // terracotta and sand
	{pix.RGB{R: 0xc9, G: 0xa2, B: 0x4b}, pix.RGB{R: 0x4a, G: 0x52, B: 0x34}}, // mustard and olive
	{pix.RGB{R: 0x8a, G: 0x2c, B: 0x36}, pix.RGB{R: 0x5a, G: 0x4e, B: 0x42}}, // burgundy and stone
	{pix.RGB{R: 0xd7, G: 0x7a, B: 0x61}, pix.RGB{R: 0x27, G: 0x33, B: 0x4a}}, // coral and navy
	{pix.RGB{R: 0xb8, G: 0x99, B: 0x68}, pix.RGB{R: 0x3d, G: 0x2a, B: 0x1f}}, // camel and chocolate
	{pix.RGB{R: 0xa5, G: 0x4f, B: 0x2c}, pix.RGB{R: 0xcd, G: 0xc0, B: 0xa3}}, // rust and cream
	{pix.RGB{R: 0xe0, G: 0x90, B: 0x7c}, pix.RGB{R: 0x3a, G: 0x32, B: 0x2e}}, // salmon and charcoal
	// cool
	{pix.RGB{R: 0xa4, G: 0xb5, B: 0x95}, pix.RGB{R: 0x33, G: 0x36, B: 0x3d}}, // sage and charcoal
	{pix.RGB{R: 0x9b, G: 0xb5, B: 0xc8}, pix.RGB{R: 0x3c, G: 0x44, B: 0x52}}, // pale blue and slate
	{pix.RGB{R: 0xa2, G: 0x90, B: 0xb0}, pix.RGB{R: 0x3c, G: 0x2a, B: 0x1e}}, // lavender and espresso
	{pix.RGB{R: 0x3f, G: 0x61, B: 0x4c}, pix.RGB{R: 0x7a, G: 0x67, B: 0x48}}, // forest green and khaki
	{pix.RGB{R: 0x3e, G: 0x7a, B: 0x85}, pix.RGB{R: 0xc7, G: 0xb6, B: 0x96}}, // teal and cream
	{pix.RGB{R: 0x3f, G: 0x4a, B: 0x75}, pix.RGB{R: 0x8a, G: 0x84, B: 0x7a}}, // indigo and gray
	{pix.RGB{R: 0x6b, G: 0x84, B: 0xa0}, pix.RGB{R: 0x2a, G: 0x33, B: 0x4a}}, // dusty blue and navy
	{pix.RGB{R: 0x47, G: 0x69, B: 0x5a}, pix.RGB{R: 0xb8, G: 0xae, B: 0x95}}, // pine and bone
}

var hairs = [...]pix.RGB{
	{R: 0x14, G: 0x0a, B: 0x06}, // black
	{R: 0x2a, G: 0x1a, B: 0x0e}, // near black
	{R: 0x52, G: 0x32, B: 0x10}, // dark brown
	{R: 0x8a, G: 0x5a, B: 0x36}, // light brown
	{R: 0xc7, G: 0xa3, B: 0x4a}, // blond
	{R: 0xd8, G: 0x68, B: 0x32}, // ginger
	{R: 0x7a, G: 0x32, B: 0x10}, // auburn
	{R: 0xa8, G: 0xa8, B: 0xb0}, // silver
}

var skins = [...]pix.RGB{
	{R: 0xf4, G: 0xc7, B: 0x9a}, // light peach
	{R: 0xe0, G: 0xa8, B: 0x70}, // medium
	{R: 0xb8, G: 0x80, B: 0x50}, // tan
	{R: 0x8a, G: 0x5a, B: 0x36}, // deep brown
	{R: 0xc8, G: 0x9a, B: 0x64}, // warm tan
}

// capInks stand off every one of hairs, which a cap sits on, rather than fill the
// hue wheel: an orange or a red would vanish into ginger or auburn.
var capInks = [...]pix.RGB{
	{R: 0xec, G: 0xec, B: 0xec}, // off-white
	{R: 0x2f, G: 0x6f, B: 0xde}, // blue
	{R: 0x58, G: 0xd0, B: 0x68}, // green
	{R: 0xf5, G: 0xe0, B: 0x4a}, // yellow
	{R: 0xe0, G: 0x60, B: 0xc8}, // magenta
}

// Overrides are an agent's own colors, which its sprites take in place of the
// pack's.
type Overrides struct{ Shirt, Pants, Hair, Skin pix.RGB }

// OverridesOf is s's colors, unlit: its outfit by where it works, its hair and
// skin by who it is.
func OverridesOf(s *agent.Slot) Overrides {
	id := uint64(s.ID)
	o := outfits[rng.Spread(OutfitSeed(s), len(outfits))]
	return Overrides{
		Shirt: o.shirt,
		Pants: o.pants,
		Hair:  hairs[rng.Spread(id/7, len(hairs))],
		Skin:  skins[rng.Spread(id/13, len(skins))],
	}
}

// palette is o by the keys of the pack.
func (o Overrides) palette() map[rune]art.Pixel {
	return map[rune]art.Pixel{
		shirtKey: {C: o.Shirt, Opaque: true},
		pantsKey: {C: o.Pants, Opaque: true},
		hairKey:  {C: o.Hair, Opaque: true},
		skinKey:  {C: o.Skin, Opaque: true},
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

// WorkTint is skin lit by a screen that shows work of the hue tool.
func WorkTint(skin, tool pix.RGB) pix.RGB { return pix.Blend(skin, tool, screenShare) }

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

// CapInk is the ink of the cap a subagent of parent wears: one for its whole
// team.
func CapInk(parent agent.ID) pix.RGB {
	return capInks[rng.Spread(uint64(parent), len(capInks))]
}

// SpriteFor is what shows of base, a pose seen from the front, at a desk whose
// seat faces f. From behind, a pose with no back view of its own shows the still
// one rather than a face at the window.
func SpriteFor(base art.Piece, f art.Facing) art.Piece {
	switch {
	case f != art.North:
		return base
	case base == art.Typing:
		return art.TypingBack
	}
	return art.SeatedBack
}
