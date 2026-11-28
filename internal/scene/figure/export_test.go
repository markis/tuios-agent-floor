package figure

import "tuios-office/internal/scene/pix"

// What the external tests ask of the looks' own values: the office theme's
// figures must hold each of them.
const (
	ShirtKey    = shirtKey
	PantsKey    = pantsKey
	HairKey     = hairKey
	SkinKey     = skinKey
	ScreenShare = screenShare
)

// The looks' tables: each outfit as its shirt and pants, the hairs, the skins
// and the cap inks.
var (
	Outfits = func() [][2]pix.RGB {
		out := make([][2]pix.RGB, len(outfits))
		for i, o := range outfits {
			out[i] = [2]pix.RGB{o.shirt, o.pants}
		}
		return out
	}()
	Hairs   = hairs[:]
	Skins   = skins[:]
	CapInks = capInks[:]
)
