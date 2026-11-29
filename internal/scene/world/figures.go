package world

import (
	"fmt"
	"slices"

	"tuios-agent-floor/internal/scene/pix"
)

// Figures is what the agents look like: a Kind and one pointer per kind, as
// a part is ([figures] in theme.toml).
type Figures struct {
	Kind       string
	Recolour   *RecolourFigures  `kind:"recolour"`
	Characters *CharacterFigures `kind:"characters"`
}

// CapInks is the inks of the figures' team caps, whatever their kind: a
// subagent's cap is one of them, its whole team's (figure.CapInk).
func (f *Figures) CapInks() []pix.RGB {
	if f.Characters != nil {
		return f.Characters.CapInks
	}
	return f.Recolour.CapInks
}

// CharacterFigures is a cast: characters each drawn in every pose by art of
// its own, handed out to the agents in the order the office first sees them
// (scene.Engine). An agent is given an index, which it keeps while it runs: it
// wears the character at index modulo len(Characters), in its own colors in
// the first round through the cast and recoloured by a set of RecolourSets in
// each round after (figure.CharacterOf). A subagent wears its parent's.
type CharacterFigures struct {
	// Characters are in the order the agents take them, the first agent the
	// first.
	Characters []Character `len:"1,64"`
	// Aliases draw a pose a character has no art for as another pose, by pose:
	// typing_back = "typing" draws its back at work as it types facing us. A
	// character's own art for a pose wins over an alias of it.
	Aliases map[string]string `len:"0,13"`
	// RecolourKeys are the pack's keys a recolour changes, one list for every
	// character, and each of RecolourSets is a color for each of them, in
	// their order. A ramp of a key changes with it.
	RecolourKeys []rune      `len:"0,256"`
	RecolourSets [][]pix.RGB `len:"0,256"`
	// CapInks are the inks of the team caps; a subagent wears one of them, by
	// its parent (figure.CapInk).
	CapInks []pix.RGB `len:"1,256"`
}

// Character is one of a cast: its name, and the [sprites] art or the piece of
// the pack that draws each pose it has art for, by pose.
type Character struct {
	Name  string
	Poses map[string]string `len:"1,64"`
}

// Draws is the art that draws pose for the character at that index of c's:
// its own for the pose, else its own for the pose an alias names; false for
// neither, which a loaded theme never lacks (check).
func (c *CharacterFigures) Draws(character int, pose string) (string, bool) {
	poses := c.Characters[character].Poses
	if name, ok := poses[pose]; ok {
		return name, true
	}
	if alias, ok := c.Aliases[pose]; ok {
		name, ok := poses[alias]
		return name, ok
	}
	return "", false
}

// check refuses a character with no plain name or one named twice, a pose no
// agent is drawn in, art that is no name, an alias of no pose or of itself, a
// key a recolour changes twice, a set that colors other than each of the keys,
// and a character that draws a pose with neither art of its own for it nor
// for the pose an alias names.
func (c *CharacterFigures) check() *invalid {
	for _, alias := range sortedKeys(c.Aliases) {
		to := c.Aliases[alias]
		switch {
		case !slices.Contains(PoseNames[:], alias):
			return invalidf("aliases", "has %q, which is no pose", alias)
		case !slices.Contains(PoseNames[:], to):
			return invalidf("aliases", "draws %s as %q, which is no pose", alias, to)
		case to == alias:
			return invalidf("aliases", "draws %s as itself", alias)
		}
	}
	for i, ch := range c.Characters {
		if bad := c.checkCharacter(i, &ch); bad != nil {
			return bad
		}
	}
	for i, k := range c.RecolourKeys {
		if slices.Contains(c.RecolourKeys[:i], k) {
			return invalidf("recolour_keys", "names %q twice", k)
		}
	}
	for i, set := range c.RecolourSets {
		if len(set) != len(c.RecolourKeys) {
			return invalidf("recolour_sets", "[%d] has %d colors for %d recolour_keys", i, len(set), len(c.RecolourKeys))
		}
	}
	return nil
}

// invalidCharacter is the character at index i failing the check.
func invalidCharacter(i int, format string, args ...any) *invalid {
	return &invalid{key: "characters", msg: fmt.Sprintf(format, args...), item: i + 1}
}

// checkCharacter checks the character ch, at index i of c's.
func (c *CharacterFigures) checkCharacter(i int, ch *Character) *invalid {
	if !plainName(ch.Name) {
		return invalidCharacter(i, "%q is no plain name", ch.Name)
	}
	if slices.ContainsFunc(c.Characters[:i], func(o Character) bool { return o.Name == ch.Name }) {
		return invalidCharacter(i, "name %q twice", ch.Name)
	}
	for _, pose := range sortedKeys(ch.Poses) {
		if !slices.Contains(PoseNames[:], pose) {
			return invalidCharacter(i, "%q has %q, which is no pose", ch.Name, pose)
		}
		if !plainName(ch.Poses[pose]) {
			return invalidCharacter(i, "%q draws %s with %q, which is no name", ch.Name, pose, ch.Poses[pose])
		}
	}
	for _, pose := range PoseNames {
		if _, ok := c.Draws(i, pose); !ok {
			return invalidCharacter(i, "%q draws no %s, with art of its own or through aliases", ch.Name, pose)
		}
	}
	return nil
}

// PoseNames is every pose an agent is drawn in, the keys of a figures kind's
// poses.
var PoseNames = [...]string{
	"seated", "typing", "standing", "walking", "walking_back", "seated_sleeping", "seated_sleeping_alt",
	"holding_coffee", "back_couch", "walking_coffee", "side_seated", "seated_back", "typing_back",
}

// RecolourFigures is today's agents: one figure in every pose, its shirt,
// pants, hair and skin keys recolored by a stable hash of the agent's id and
// working directory (figure/look.go).
type RecolourFigures struct {
	Keys        FigureKeys
	Outfits     []Outfit  `len:"1,256"` // one by where an agent works (figure.OutfitSeed)
	Hairs       []pix.RGB `len:"1,256"` // one by an agent's id
	Skins       []pix.RGB `len:"1,256"` // one by an agent's id
	CapInks     []pix.RGB `len:"1,256"` // one by a subagent's lead (figure.CapInk)
	ScreenShare float32   // how far a screen at work tints its user's skin (figure.WorkTint)
	// Poses is the pack's piece that draws each pose, by pose: every one of
	// PoseNames.
	Poses map[string]string `len:"1,64"`
}

// FigureKeys is the palette keys a figure draws its shirt, pants, hair and
// skin in, which the figures recolor.
type FigureKeys struct {
	Shirt, Pants, Hair, Skin rune
}

// Outfit is a shirt and the pants that go with it.
type Outfit struct {
	Shirt, Pants pix.RGB
}

// check refuses a pose no agent is drawn in, and a pose left out.
func (r *RecolourFigures) check() *invalid {
	for _, pose := range sortedKeys(r.Poses) {
		if !slices.Contains(PoseNames[:], pose) {
			return invalidf("poses", "has %q, which is no pose", pose)
		}
		if !plainName(r.Poses[pose]) {
			return invalidf("poses", "draws %s with %q, which is no name", pose, r.Poses[pose])
		}
	}
	for _, pose := range PoseNames {
		if _, ok := r.Poses[pose]; !ok {
			return invalidf("poses", "is missing %s", pose)
		}
	}
	return nil
}
