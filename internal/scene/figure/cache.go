package figure

import (
	"maps"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/world"
)

// Pose is which image of an agent to draw.
type Pose struct {
	Piece art.Piece
	// Frame is the frame of the piece; one it lacks shows its first.
	Frame int
	// Flip mirrors the art: the agent faces the other way.
	Flip bool
	// Glow is the hue of the work that lights the agent's face; nil for none.
	Glow *pix.RGB
}

// poseKey is a Pose as what a cache compares: the glow by its color.
type poseKey struct {
	piece art.Piece
	frame int
	flip  bool
	lit   bool
	glow  pix.RGB
}

// wardrobe is the frames made of one agent, and the seed of the outfit they wear.
type wardrobe struct {
	outfit uint64
	frames map[poseKey]*art.Frame
}

// Cache holds one pack's frames in the colors of the agents drawn, made as they
// are asked for, in the theme's figures it wears. It is for one goroutine.
type Cache struct {
	pack *art.Pack
	// figures are the theme's figures the frames are made in (Wear); nil until
	// it is dressed, when it recolors nothing.
	figures *world.Figures
	agents  map[agent.ID]*wardrobe
}

// NewCache is a cache of pack's frames, empty.
func NewCache(pack *art.Pack) *Cache {
	return &Cache{pack: pack, agents: map[agent.ID]*wardrobe{}}
}

// Wear has the cache make its frames in figures, the frame's theme's, from now
// on: the frames it made in others are dropped, and those it made in figures
// kept.
func (c *Cache) Wear(figures *world.Figures) {
	if figures != c.figures {
		clear(c.agents)
		c.figures = figures
	}
}

// Frame is the frame of s in the pose p, for reading only. An agent whose outfit
// has changed is made anew: hair and skin last as long as its id, but where it
// works may be learned late.
func (c *Cache) Frame(s *agent.Slot, p Pose) *art.Frame {
	seed := OutfitSeed(s)
	w := c.agents[s.ID]
	if w == nil || w.outfit != seed {
		w = &wardrobe{outfit: seed, frames: map[poseKey]*art.Frame{}}
		c.agents[s.ID] = w
	}
	key := c.key(p)
	f := w.frames[key]
	if f == nil {
		f = c.recolor(s, key)
		w.frames[key] = f
	}
	return f
}

// key is p's, its frame one the piece has, so that a count that only rises holds
// no more frames than there are.
func (c *Cache) key(p Pose) poseKey {
	k := poseKey{piece: p.Piece, frame: c.pack.Piece(p.Piece).Wrap(p.Frame), flip: p.Flip}
	if p.Glow != nil {
		k.lit, k.glow = true, *p.Glow
	}
	return k
}

// recolor is the frame of s that k keys, in the figures the cache wears; in the
// pack's own colors, lit or not, while it wears none.
func (c *Cache) recolor(s *agent.Slot, k poseKey) *art.Frame {
	var over map[rune]art.Pixel
	if c.figures != nil {
		r := c.figures.Recolour
		o := OverridesOf(s, r)
		if k.lit {
			o.Skin = WorkTint(o.Skin, k.glow, r.ScreenShare)
		}
		over = o.palette(r.Keys)
	}
	f := c.pack.Piece(k.piece).Recolored(k.frame, over)
	if k.flip {
		return f.MirrorH()
	}
	return f
}

// Retain drops the frames of every agent that is not among living, and of every
// one whose outfit has changed. living is the whole office's agents: one floor's
// alone would have the others recolored each time a floor is switched to.
func (c *Cache) Retain(living map[agent.ID]*agent.Slot) {
	maps.DeleteFunc(c.agents, func(id agent.ID, w *wardrobe) bool {
		s := living[id]
		return s == nil || OutfitSeed(s) != w.outfit
	})
}
