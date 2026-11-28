package world

import (
	"slices"

	"tuios-office/internal/scene/pix"
)

// Figures is what the agents look like: a Kind and one pointer per kind, as
// a part is ([figures] in theme.toml).
type Figures struct {
	Kind     string
	Recolour *RecolourFigures `kind:"recolour"`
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
