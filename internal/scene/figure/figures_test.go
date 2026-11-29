package figure

import (
	"maps"
	"math"
	"slices"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/walk"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officeLooks is the office theme's figures, which the tests' agents wear.
func officeLooks() *world.RecolourFigures { return worldtest.Office().Figures.Recolour }

// officePiece is the piece the office theme draws p in: the one of p's name.
func officePiece(p poseName) art.Piece {
	return (&Input{Figures: &worldtest.Office().Figures}).piece(p)
}

// otherFigures is the office's figures dressed otherwise: an outfit, a hair, a
// skin and a cap ink of their own, the shirt and pants keys swapped, and a
// screen that lights a face half its hue.
func otherFigures() *world.Figures {
	r := *officeLooks()
	r.Keys.Shirt, r.Keys.Pants = r.Keys.Pants, r.Keys.Shirt
	r.Outfits = []world.Outfit{{Shirt: pix.RGB{R: 0xfe, G: 0x01, B: 0x02}, Pants: pix.RGB{R: 0x03, G: 0xfd, B: 0x04}}}
	r.Hairs = []pix.RGB{{R: 0x05, G: 0x06, B: 0xfc}}
	r.Skins = []pix.RGB{{R: 0x80, G: 0x81, B: 0x82}}
	r.CapInks = []pix.RGB{{R: 0x11, G: 0x22, B: 0x33}}
	r.ScreenShare = 0.5
	return &world.Figures{Kind: "recolour", Recolour: &r}
}

// An agent's colors are its theme's: its outfit, hair and skin from the
// figures' tables, and its team's cap from their inks.
func TestAnAgentWearsItsThemesFigures(t *testing.T) {
	other := otherFigures().Recolour
	want := Overrides{Shirt: other.Outfits[0].Shirt, Pants: other.Outfits[0].Pants, Hair: other.Hairs[0], Skin: other.Skins[0]}
	for _, id := range []agent.ID{0, 1, 7, 13, 91, 1 << 40, math.MaxUint64} {
		s := makeSlot(id, agent.IdleActivity())
		for _, cwd := range []string{"/work/app", ""} {
			s.Cwd = cwd
			if got := OverridesOf(s, other); got != want {
				t.Errorf("id %s in %q wears %+v, want %+v", id, cwd, got, want)
			}
		}
		if got := CapInk(id, other.CapInks); got != other.CapInks[0] {
			t.Errorf("a team led by %s wears %v, want %v", id, got, other.CapInks[0])
		}
	}
	if office := OverridesOf(makeSlot(1, agent.IdleActivity()), officeLooks()); office == want {
		t.Fatal("the office's colors must differ from these for this to see them")
	}
}

// A cache draws its frames in the figures it wears: each color on the key the
// figures give it, and a lit face the share of its screen's hue they say.
func TestACacheDrawsInTheFiguresItWears(t *testing.T) {
	pack := bundled(t)
	figures := otherFigures()
	r := figures.Recolour
	o := r.Outfits[0]
	// the pack draws a shirt in B and pants in P; these figures color P as the
	// shirt and B as the pants
	drawn := func(skin pix.RGB, swapped bool) *art.Frame {
		shirt, pants := o.Shirt, o.Pants
		if swapped {
			shirt, pants = pants, shirt
		}
		return pack.Piece(art.Standing).Recolored(0, map[rune]art.Pixel{
			'B': {C: shirt, Opaque: true}, 'P': {C: pants, Opaque: true},
			'H': {C: r.Hairs[0], Opaque: true}, 'S': {C: skin, Opaque: true},
		})
	}
	glow := pix.RGB{G: 0xff}
	lit := pix.Blend(r.Skins[0], glow, 0.5)
	c := NewCache(pack)
	c.Wear(figures)
	slot := makeSlot(8, agent.IdleActivity())
	if !sameFrame(c.Frame(slot, Pose{Piece: art.Standing}), drawn(r.Skins[0], true)) {
		t.Error("unlit, the figure is drawn otherwise than in its theme's colors on its theme's keys")
	}
	if !sameFrame(c.Frame(slot, Pose{Piece: art.Standing, Glow: &glow}), drawn(lit, true)) {
		t.Error("lit, the face is not its theme's share of the screen's hue")
	}
	if sameFrame(drawn(r.Skins[0], true), drawn(r.Skins[0], false)) || lit == pix.Blend(r.Skins[0], glow, officeLooks().ScreenShare) {
		t.Fatal("the swapped keys and the share must show for this to see them")
	}
}

// A cache that wears no figures recolors nothing: its frames are the pack's
// own, lit or not.
func TestACacheThatWearsNoFiguresDrawsThePacksOwnColors(t *testing.T) {
	pack := bundled(t)
	c := NewCache(pack)
	slot := makeSlot(8, agent.IdleActivity())
	for _, p := range people {
		if !sameFrame(c.Frame(slot, Pose{Piece: p, Flip: true, Glow: &pix.RGB{G: 0xff}}), pack.Piece(p).FrameAt(0).MirrorH()) {
			t.Errorf("%s is drawn otherwise than the pack's own", p.Name())
		}
	}
}

// pieceNamed is the piece of that name.
func pieceNamed(t *testing.T, name string) art.Piece {
	t.Helper()
	for p := range art.PieceCount {
		if p.Name() == name {
			return p
		}
	}
	t.Fatalf("no piece is named %q", name)
	return 0
}

// everyPose is the figures, dressed in figures, of floors that between them draw
// every pose: at desks facing each way in each state, resting at each waypoint,
// walking north and across, with a cup and without, and ambling.
func everyPose(t *testing.T, figures *world.Figures) []Placement {
	t.Helper()
	return everyPoseDressed(t, func(in *Input) { in.Figures = figures })
}

// everyPoseDressed is everyPose's figures, each floor's input dressed by dress.
func everyPoseDressed(t *testing.T, dress func(*Input)) []Placement {
	t.Helper()
	var out []Placement
	place := func(in *Input) {
		dress(in)
		out = append(out, Place(in)...)
	}
	s := officeOf(t)
	for _, state := range []agent.Activity{agent.RunningActivity(nil), agent.IdleActivity(), agent.RequiresActionActivity(nil)} {
		place(inputOf(t, s, rigNow, clock.Full, everyDesk(s, state)...))
	}
	alone := func(sc *layout.Scene, p walk.Pose) {
		slot := atDesk(3, 0, agent.IdleActivity())
		place(inputOf(t, sc, rigNow, clock.Full, slot).withPoses(map[agent.ID]walk.Pose{slot.ID: p}))
	}
	l := l192(t)
	for i := range l.Waypoints {
		alone(l, *resting(i))
	}
	a, c := layout.Point{X: s.Corridor.X + 20, Y: s.Corridor.Y + 22}, s.Corridor
	alone(s, walking(legFrom(a, layout.Point{X: a.X, Y: a.Y - 20})))
	alone(s, walking(corridorLeg(s)))
	alone(s, walk.Pose{Walking: true, Segment: corridorLeg(s), Coffee: true})
	alone(s, walk.Pose{Rest: walk.AtSpot, Spot: layout.Point{X: c.X + c.W/2, Y: c.Y + c.H/2}})
	return out
}

// Each pose is drawn in the piece its theme's figures name for it: a theme
// that draws each in the next one's piece moves every figure on by one.
func TestEveryPoseIsDrawnInThePieceItsThemeNames(t *testing.T) {
	office := &worldtest.Office().Figures
	r := *office.Recolour
	r.Poses = map[string]string{}
	for i, name := range world.PoseNames {
		r.Poses[name] = world.PoseNames[(i+1)%len(world.PoseNames)]
	}
	want, got := everyPose(t, office), everyPose(t, &world.Figures{Kind: "recolour", Recolour: &r})
	if len(got) != len(want) {
		t.Fatalf("%d figures, want %d", len(got), len(want))
	}
	drawn := map[string]bool{}
	for i := range want {
		pose := want[i].Piece.Name()
		drawn[pose] = true
		if next := pieceNamed(t, r.Poses[pose]); got[i].Piece != next {
			t.Errorf("figure %d, %s in the office, is drawn as %s, want %s", i, pose, got[i].Piece.Name(), next.Name())
		}
	}
	if poses := slices.Sorted(maps.Keys(drawn)); len(poses) != len(world.PoseNames) {
		t.Errorf("the floors draw %v, want all %d poses", poses, len(world.PoseNames))
	}
}

// The poses the figures are drawn in are the ones a theme names a piece for.
func TestThePosesAreTheOnesAThemeNames(t *testing.T) {
	all := []poseName{
		poseSeated, poseTyping, poseStanding, poseWalking, poseWalkingBack, poseSeatedSleeping, poseSeatedSleepingAlt,
		poseHoldingCoffee, poseBackCouch, poseWalkingCoffee, poseSideSeated, poseSeatedBack, poseTypingBack,
	}
	got := make([]string, len(all))
	for i, p := range all {
		got[i] = string(p)
	}
	if !slices.Equal(got, world.PoseNames[:]) {
		t.Errorf("the poses are %v, want %v", got, world.PoseNames)
	}
}
