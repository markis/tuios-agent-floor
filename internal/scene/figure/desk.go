package figure

import (
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/walk"
)

const (
	// firstTierTokens is what a session spends to the paper tower's first tier, and
	// tierFactor each tier's multiple of the one below: so wide that reaching one is
	// an event. One past maxTier would climb over the monitor.
	firstTierTokens = 250_000
	tierFactor      = 8
	maxTier         = 3

	// sheetMinTokens is the least one reading drops a sheet for, so that how often
	// one falls reads as how fast tokens go.
	sheetMinTokens = 25_000
	// sheetFallMS is how long a sheet is in the air, and sheetFallRows how far over
	// the tower it starts.
	sheetFallMS   = 550
	sheetFallRows = 6

	// scanlineMS is how long a scanline holds each column of the glass: one Full
	// beat, so that it skips none.
	scanlineMS = clock.FullTickMS
)

// DeskProps is what a desk shows of who sits at it: the first in id order who
// has it and stays.
type DeskProps struct {
	// Tier is how high a paper tower the occupant's tokens make, 0 for none.
	Tier int
	// Sheet is how many rows the sheet dropped by the last of those tokens has
	// fallen; nil while none is in the air.
	Sheet *int
	// Cup is the occupant's coffee on the desk; nil for none, and past the canvas's
	// west or north edge.
	Cup *Prop
	// Steaming is whether the cup is fresh enough to steam.
	Steaming bool
	// Papers are the tower and the sheet over it as they stand on the desk, in paint
	// order; none in a theme without the token tower (Signals.TokenTower), where
	// Tier and Sheet are told and not shown.
	Papers []Prop
	// Scanline is the column of the glass, from its west edge, that a lit screen's
	// scanline is on.
	Scanline int
	// Screen is the hue of the work on its screen; nil for a dark one, for one
	// that shows us the monitor's back, where a glow would be light leaking out of
	// its case, and in a theme without the monitor glow (Signals.MonitorGlow).
	Screen *pix.RGB
}

// Prop is a frame of a piece that stands on a desk.
type Prop struct {
	Piece art.Piece
	Frame int
	// At is its top-left.
	At layout.Point
	// Mirrored is whether its art is turned east for west, as on a back-turned desk.
	Mirrored bool
}

// Desks is what each desk of in's layout shows, by its index.
func Desks(in *Input) []DeskProps {
	desks := in.Scene.HomeDesks
	occupants := make([]*agent.Slot, len(desks))
	for _, s := range in.Agents.Sorted() {
		if i, ok := deskOf(in.Scene, s); ok && occupants[i] == nil {
			occupants[i] = s
		}
	}
	out := make([]DeskProps, len(desks))
	for i, d := range desks {
		out[i].Scanline = scanlineColumn(in.Scene.Room(), d.At.X, in.Beat)
		s := occupants[i]
		if s == nil {
			continue
		}
		p := &out[i]
		p.Tier = tokenTier(s.TokensUsed)
		p.Sheet = sheetFall(s, in.Motion, in.Now)
		p.Cup, p.Steaming = cup(in, d, s)
		if in.Signals.TokenTower {
			p.Papers = papers(in.Pack, d, p.Tier, p.Sheet)
		}
		if in.Signals.MonitorGlow && d.Facing == art.North && lit(in, s) {
			p.Screen = WorkGlow(s, &in.Theme.ToolGlow)
		}
	}
	return out
}

// lit is whether the screen of s's desk glows: s is seated at it, or nothing says
// otherwise (sim/mod.rs:379-391).
func lit(in *Input, s *agent.Slot) bool {
	if in.Poses == nil {
		return true
	}
	pose, ok := in.Poses[s.ID]
	return ok && !pose.Walking && pose.Rest == walk.AtDesk
}

// scanlineColumn is the column of room's screen glass that the scanline of a
// desk at column x is on: it sweeps east and wraps, each desk's one on from its
// west neighbor's.
func scanlineColumn(room *art.Room, x int, beat clock.Beat) int {
	glass := room.ScreenGlassColEnd - room.ScreenGlassColStart + 1
	return (int(beat.MS()/scanlineMS%uint64(glass)) + x) % glass //nolint:gosec // the pack holds the glass at 1 column or more
}

// tokenTier is the tier that many tokens reach.
func tokenTier(used uint64) int {
	tier := 0
	for at := uint64(firstTierTokens); tier < maxTier && used >= at; at *= tierFactor {
		tier++
	}
	return tier
}

// sheetFall is how many rows the sheet of s's last reading has fallen, ever
// faster; nil for a reading too small or too old or yet to come, as when a clock
// was set back, and under a motion whose sheets land as they drop.
func sheetFall(s *agent.Slot, m clock.Motion, now time.Time) *int {
	if _, moves := m.Pace(); !moves || s.LastUsage == nil || s.LastUsage.Delta < sheetMinTokens {
		return nil
	}
	elapsed := now.Sub(s.LastUsage.SeenAt)
	if elapsed < 0 || elapsed >= sheetFallMS*time.Millisecond {
		return nil
	}
	ms := int(elapsed.Milliseconds())
	return new(sheetFallRows * ms * ms / (sheetFallMS * sheetFallMS))
}

// papers is how a tower of that tier stands on desk, its foot on the art's mark
// for it, and over it the sheet that has fallen that far. A tower past the
// canvas's west or north edge is not drawn, nor a sheet with no tower, above the
// canvas, or landed.
func papers(pack *art.Pack, desk layout.HomeDesk, tier int, sheet *int) []Prop {
	if tier <= 0 {
		return nil
	}
	mark := pack.DeskMark(desk.Facing, "tower")
	stand := deskMark{pack: pack, x: desk.At.X + mark.X, mirrored: desk.Facing == art.North}
	tower, ok := stand.prop(art.TokenTower, tier-1, pack.DeskArtTop(desk.Facing, desk.At.Y)+mark.Y+1)
	if !ok {
		return nil
	}
	out := []Prop{tower}
	if sheet == nil || *sheet >= sheetFallRows {
		return out
	}
	if falling, ok := stand.prop(art.TokenSheet, 0, tower.At.Y-(sheetFallRows-*sheet-1)); ok {
		out = append(out, falling)
	}
	return out
}

// deskMark is the column a desk's art marks for a prop, where the prop starts, or
// on a desk that mirrors its props, ends.
type deskMark struct {
	pack     *art.Pack
	x        int
	mirrored bool
}

// prop is that frame of p stood on the mark, its last row the one over foot; false
// where it would stick out of the canvas's west or north edge.
func (m deskMark) prop(p art.Piece, frame, foot int) (Prop, bool) {
	f := m.pack.Piece(p).FrameAt(frame)
	at := layout.Point{X: m.x, Y: foot - f.H()}
	if m.mirrored {
		at.X += 1 - f.W()
	}
	return Prop{Piece: p, Frame: frame, At: at, Mirrored: m.mirrored}, at.X >= 0 && at.Y >= 0
}

// cup is the cup the coffee of s puts on desk, steaming while it is under a
// steamWindow old; none for one with no cup. A clock set back reads cold
// (sim/mod.rs:787-818).
func cup(in *Input, desk layout.HomeDesk, s *agent.Slot) (*Prop, bool) {
	fetched, ok := in.Coffee.Fetched(s.ID)
	if !ok {
		return nil, false
	}
	mark := in.Pack.DeskMark(desk.Facing, "cup")
	stand := deskMark{pack: in.Pack, x: desk.At.X + mark.X, mirrored: desk.Facing == art.North}
	prop, ok := stand.prop(art.DeskCup, 0, in.Pack.DeskArtTop(desk.Facing, desk.At.Y)+mark.Y+1)
	if !ok {
		return nil, false
	}
	age := in.Now.Sub(fetched)
	return &prop, age >= 0 && age < steamWindow
}
