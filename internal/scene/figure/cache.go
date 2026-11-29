package figure

import (
	"maps"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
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

// wardrobe is the frames made of one agent, and the look they wear: the seed of
// its outfit, or in a cast the index it was given (Cache.lookOf).
type wardrobe struct {
	look   uint64
	frames map[poseKey]*art.Frame
}

// Cache holds one pack's frames in the colors of the agents drawn, made as they
// are asked for, in the theme's figures it wears. It is for one goroutine.
type Cache struct {
	pack *art.Pack
	// figures are the theme's figures the frames are made in (Wear); nil until
	// it is dressed, when it recolors nothing.
	figures *world.Figures
	// cast is the index each agent was given, by id, in figures that are a cast
	// (Cast); an agent it lacks wears the first character.
	cast   map[agent.ID]int
	agents map[agent.ID]*wardrobe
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

// Cast gives the cache the index each agent was given in a cast, by id (the
// engine's, which it reads and never changes): from now on it draws each in
// the character its index gives it, where it wears a cast. An agent whose
// index has changed is made anew.
func (c *Cache) Cast(cast map[agent.ID]int) { c.cast = cast }

// Art is the art that draws p, a Placement's piece, for the agent id in the
// figures the cache wears: in a cast, its character's art for the pose p
// names; else p's own.
func (c *Cache) Art(id agent.ID, p art.Piece) *art.Sprite {
	return artOf(c.pack, c.figures, c.cast[id], p)
}

// lookOf is the look s wears in the cache's figures: in a cast, the index it was
// given, which lasts while it runs; else the seed of its outfit, which may
// change while it lives (OutfitSeed).
func (c *Cache) lookOf(s *agent.Slot) uint64 {
	if c.figures != nil && c.figures.Characters != nil {
		return uint64(max(c.cast[s.ID], 0))
	}
	return OutfitSeed(s)
}

// Frame is the frame of s in the pose p, for reading only. An agent whose outfit
// has changed is made anew: hair and skin last as long as its id, but where it
// works may be learned late. In a cast, where it works is nothing to its look.
func (c *Cache) Frame(s *agent.Slot, p Pose) *art.Frame {
	look := c.lookOf(s)
	w := c.agents[s.ID]
	if w == nil || w.look != look {
		w = &wardrobe{look: look, frames: map[poseKey]*art.Frame{}}
		c.agents[s.ID] = w
	}
	key := c.key(s.ID, p)
	f := w.frames[key]
	if f == nil {
		f = c.recolor(s, key)
		w.frames[key] = f
	}
	return f
}

// key is p's for the agent id, its frame one the art has, so that a count that
// only rises holds no more frames than there are.
func (c *Cache) key(id agent.ID, p Pose) poseKey {
	k := poseKey{piece: p.Piece, frame: c.Art(id, p.Piece).Wrap(p.Frame), flip: p.Flip}
	if p.Glow != nil {
		k.lit, k.glow = true, *p.Glow
	}
	return k
}

// recolor is the frame of s that k keys, in the figures the cache wears; in the
// pack's own colors, lit or not, while it wears none. A cast draws s in its
// character's art and set, unlit: it names no skin for a screen to light.
func (c *Cache) recolor(s *agent.Slot, k poseKey) *art.Frame {
	var over map[rune]art.Pixel
	switch {
	case c.figures == nil:
	case c.figures.Characters != nil:
		_, set := CharacterOf(c.cast[s.ID], c.figures.Characters)
		over = castPalette(set, c.figures.Characters)
	default:
		r := c.figures.Recolour
		o := OverridesOf(s, r)
		if k.lit {
			o.Skin = WorkTint(o.Skin, k.glow, r.ScreenShare)
		}
		over = o.palette(r.Keys)
	}
	f := c.Art(s.ID, k.piece).Recolored(k.frame, over)
	if k.flip {
		return f.MirrorH()
	}
	return f
}

// Retain drops the frames of every agent that is not among living, and of every
// one whose look has changed. living is the whole office's agents: one floor's
// alone would have the others recolored each time a floor is switched to.
func (c *Cache) Retain(living map[agent.ID]*agent.Slot) {
	maps.DeleteFunc(c.agents, func(id agent.ID, w *wardrobe) bool {
		s := living[id]
		return s == nil || c.lookOf(s) != w.look
	})
}
