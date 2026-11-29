package scene

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/world"
)

// castKeys are the keys the test cast's seven characters are drawn in, one
// each, none of them the office's.
var castKeys = []rune("ⒶⒷⒸⒹⒺⒻⒼ")

// castArt is the [sprites] name of the art of the test cast's character i.
func castArt(i int) string { return fmt.Sprintf("cast_%d", i) }

// castFiles is a pack on the office's that adds the art of seven characters:
// each a small figure in a key of its own, its head marked where the office's
// figures mark theirs, and a stride, so that it walks.
func castFiles() fstest.MapFS {
	var manifest, palette strings.Builder
	fsys := fstest.MapFS{}
	palette.WriteString("[palette]\n")
	for i, k := range castKeys {
		fmt.Fprintf(&palette, "%q = \"#%02x%02x%02x\"\n", string(k), 0x30+i*0x20, 0x10*i, 0xe0-i*0x10)
		fmt.Fprintf(&manifest, "\n[sprites.%s]\nframes = [%q]\nframe_ms = 600\nstride = 24\n", castArt(i), castArt(i)+".sprite")
		var sprite strings.Builder
		sprite.WriteString("@frame 0\n@mark head.front 4 2\n")
		for y := range 12 {
			row := make([]string, 8)
			for x := range row {
				row[x] = string(k)
				if (y < 2 || y > 9) && (x < 2 || x > 5) {
					row[x] = "."
				}
			}
			sprite.WriteString(strings.Join(row, " ") + "\n")
		}
		fsys["themes/cast/sprites/"+castArt(i)+".sprite"] = &fstest.MapFile{Data: []byte(sprite.String())}
	}
	fsys["themes/cast/pack.toml"] = &fstest.MapFile{Data: []byte(palette.String() + manifest.String())}
	return fsys
}

// castFigures is the test cast: seven characters, each drawn standing in its
// own art and in every other pose through an alias of standing; two recolour
// sets over their keys; two cap inks.
func castFigures() world.Figures {
	c := &world.CharacterFigures{Aliases: map[string]string{}, RecolourKeys: castKeys}
	for _, pose := range world.PoseNames {
		if pose != "standing" {
			c.Aliases[pose] = "standing"
		}
	}
	for i := range castKeys {
		c.Characters = append(c.Characters, world.Character{Name: fmt.Sprintf("c%d", i), Poses: map[string]string{"standing": castArt(i)}})
	}
	for set := range 2 {
		colors := make([]pix.RGB, len(castKeys))
		for i := range colors {
			colors[i] = pix.RGB{R: uint8(0x11 + 0x60*set), G: uint8(0x20 + 0x18*i), B: uint8(0xf0 - 0x50*set)}
		}
		c.RecolourSets = append(c.RecolourSets, colors)
	}
	c.CapInks = []pix.RGB{{R: 0xec, G: 0xec, B: 0xec}, {R: 0x2f, G: 0x6f, B: 0xde}}
	return world.Figures{Kind: "characters", Characters: c}
}

// castWorld is the office with the test cast for its figures, drawn with the
// office's pack and the cast's art over it, its layouts parsed; loaded once.
var castWorld = sync.OnceValues(func() (*world.World, error) {
	pack, err := art.LoadPackOver(officeWorld().Pack, castFiles(), "themes/cast")
	if err != nil {
		return nil, err
	}
	if err := blueprint.Load(pack); err != nil {
		return nil, err
	}
	w := *officeWorld()
	w.Name, w.Base, w.Pack, w.Figures = "cast", "office", pack, castFigures()
	return &w, nil
})

func castOf(t *testing.T) *world.World {
	t.Helper()
	w, err := castWorld()
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// castIn is a live frame of the test cast's office of agents at now.
func castIn(t *testing.T, agents *agent.Scene, now time.Time) *Input {
	t.Helper()
	in := live(0, now, agents)
	in.World = castOf(t)
	return in
}

// arrive adds a main agent of that id to s, the next to arrive, seated at a
// free desk.
func arrive(s *agent.Scene, id agent.ID) *agent.Slot {
	sl := &agent.Slot{
		ID: id, Seq: s.NextSeq(), Source: "claude-code", Cwd: "/work/" + id.String(), CreatedAt: nightfall,
		StateStartedAt: nightfall, LastEventAt: nightfall, State: agent.IdleActivity(),
	}
	s.Agents[id] = sl
	s.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return nil })
	return sl
}

// dispatch adds a subagent of parent to s, of that id.
func dispatch(s *agent.Scene, id, parent agent.ID) *agent.Slot {
	sl := arrive(s, id)
	sl.ParentID = &parent
	return sl
}

// worn is the art and the colors s is drawn in by e, standing.
func worn(e *Engine, s *agent.Slot) *art.Frame {
	return e.looks.Frame(s, figure.Pose{Piece: art.Standing})
}

// character is character i of the test cast standing, in recolour set (-1 for
// its own colors).
func character(t *testing.T, i, set int) *art.Frame {
	t.Helper()
	a := castOf(t).Pack.Sprite(castArt(i))
	if set < 0 {
		return a.FrameAt(0)
	}
	c := castOf(t).Figures.Characters
	over := map[rune]art.Pixel{}
	for k, key := range c.RecolourKeys {
		over[key] = art.Pixel{C: c.RecolourSets[set][k], Opaque: true}
	}
	return a.Recolored(0, over)
}

func sameArt(a, b *art.Frame) bool {
	return a.W() == b.W() && a.H() == b.H() && slices.Equal(a.Cells(), b.Cells())
}

// drawnAs fails t unless e draws s as character i of the test cast in set.
func drawnAs(t *testing.T, e *Engine, s *agent.Slot, i, set int) {
	t.Helper()
	if !sameArt(worn(e, s), character(t, i, set)) {
		t.Errorf("agent %d (arrived %d, given %d) is not drawn as character %d in set %d", s.ID, s.Seq, e.cast[s.ID], i, set)
	}
}

// castRender has e draw in's frame, failing t where there is none.
func castRender(t *testing.T, e *Engine, in *Input) Frame {
	t.Helper()
	f, ok := e.Render(in)
	if !ok {
		t.Fatal("too small")
	}
	return f
}

func castEngine(t *testing.T) *Engine {
	t.Helper()
	return NewEngine(castOf(t).Pack)
}

// Agents take the characters in the order the office first saw them, not by
// id: several arriving in one read each take the next, in the order they were
// listed, and those after them the ones after.
func TestCharactersGoInArrivalOrder(t *testing.T) {
	e := castEngine(t)
	office := agent.UniformScene(16)
	ids := []agent.ID{50, 10, 40, 20, 30}
	slots := make([]*agent.Slot, len(ids))
	for i, id := range ids {
		slots[i] = arrive(office, id)
	}
	f := castRender(t, e, castIn(t, office, nightfall))
	for i, s := range slots {
		if e.cast[s.ID] != i {
			t.Errorf("agent %d, the %d of its read, is given %d", s.ID, i, e.cast[s.ID])
		}
		drawnAs(t, e, s, i, -1)
	}
	later := arrive(office, 5)
	castRender(t, e, castIn(t, office, nightfall.Add(time.Second)))
	drawnAs(t, e, later, len(ids), -1)
	// what a figure covers is its character's art: the cast's are taller than
	// the office's seated figure
	if len(f.Placements) == 0 {
		t.Fatal("no one is drawn")
	}
	for _, p := range f.Placements {
		if b := e.FigureBounds(p); b.Dy() != 12 {
			t.Errorf("agent %d, drawn as %s, covers %v, want its character's 12 rows", p.ID, p.Piece.Name(), b)
		}
	}
}

// An agent keeps its character while it walks out; when its slot is gone its
// character is free, and the next to arrive takes the lowest one free. A slot
// made anew under the id of one gone is a new arrival.
func TestALeavingAgentFreesTheLowestCharacter(t *testing.T) {
	e := castEngine(t)
	office := agent.UniformScene(16)
	slots := make([]*agent.Slot, 0, 5)
	for id := range agent.ID(5) {
		slots = append(slots, arrive(office, 100+id))
	}
	now := nightfall
	step := func() {
		now = now.Add(time.Second)
		castRender(t, e, castIn(t, office, now))
	}
	step()
	slots[2].ExitingAt, slots[1].ExitingAt = new(now), new(now)
	step()
	for i, s := range slots {
		if e.cast[s.ID] != i {
			t.Errorf("agent %d, walking out or not, is given %d, want %d", s.ID, e.cast[s.ID], i)
		}
	}
	delete(office.Agents, slots[2].ID)
	delete(office.Agents, slots[1].ID)
	step()
	a, b, c := arrive(office, 200), arrive(office, 201), arrive(office, 202)
	step()
	for _, w := range []struct {
		s    *agent.Slot
		want int
	}{{a, 1}, {b, 2}, {c, 5}, {slots[0], 0}, {slots[3], 3}, {slots[4], 4}} {
		if e.cast[w.s.ID] != w.want {
			t.Errorf("agent %d is given %d, want %d", w.s.ID, e.cast[w.s.ID], w.want)
		}
		drawnAs(t, e, w.s, w.want, -1)
	}
	// slots[3]'s slot is deleted and made anew in one read, as a pane back after
	// its grace is, while 1 is free: it is a new arrival, and takes 1
	delete(office.Agents, a.ID)
	again := arrive(office, slots[3].ID)
	step()
	if e.cast[again.ID] != 1 {
		t.Errorf("a slot made anew under an id is given %d, want the lowest free, 1", e.cast[again.ID])
	}
}

// Past the last character the cast is handed out again, recoloured: the
// eighth agent is the first character in the first recolour set, the
// fifteenth the first in the second, and the twenty-second the first in the
// first set again. None is a blank figure.
func TestTheEighthAgentIsTheFirstCharacterRecoloured(t *testing.T) {
	e := castEngine(t)
	office := agent.UniformScene(16)
	slots := make([]*agent.Slot, 0, 23)
	for id := range agent.ID(23) {
		slots = append(slots, arrive(office, 1000-id))
	}
	castRender(t, e, castIn(t, office, nightfall))
	for i, s := range slots {
		set := -1
		if i >= 7 {
			set = (i/7 - 1) % 2
		}
		drawnAs(t, e, s, i%7, set)
	}
	for _, c := range []struct{ nth, set int }{{8, 0}, {15, 1}, {22, 0}} {
		s := slots[c.nth-1]
		if sameArt(worn(e, s), character(t, 0, -1)) {
			t.Errorf("the %dth agent wears the first character in its own colors", c.nth)
		}
		drawnAs(t, e, s, 0, c.set)
	}
	if sameArt(character(t, 0, 0), character(t, 0, 1)) || sameArt(character(t, 0, 0), character(t, 0, -1)) {
		t.Fatal("the sets must show for this to see them")
	}
}

// A subagent takes no character of its own: it wears its parent's, with its
// team's cap, and the next agent to arrive takes the next character. One whose
// parent is gone wears the first character until it leaves; one whose parent
// leaves keeps the character it wore.
func TestASubagentWearsItsParentsCharacter(t *testing.T) {
	e := castEngine(t)
	office := agent.UniformScene(16)
	p0, p1 := arrive(office, 1), arrive(office, 2)
	sub := dispatch(office, 3, p1.ID)
	p2 := arrive(office, 4)
	orphan := dispatch(office, 5, 999)
	now := nightfall
	f := castRender(t, e, castIn(t, office, now))
	drawnAs(t, e, p0, 0, -1)
	drawnAs(t, e, p1, 1, -1)
	drawnAs(t, e, sub, 1, -1)
	drawnAs(t, e, p2, 2, -1)
	drawnAs(t, e, orphan, 0, -1)
	inks := castOf(t).Figures.Characters.CapInks
	capped := map[agent.ID]pix.RGB{}
	for _, p := range f.Placements {
		for _, fx := range p.Effects {
			if fx.Kind == figure.SubagentCap {
				capped[p.ID] = fx.Ink
			}
		}
	}
	if len(capped) != 2 || capped[sub.ID] != figure.CapInk(p1.ID, inks) || capped[orphan.ID] != figure.CapInk(999, inks) {
		t.Errorf("caps %v, want the subagent's in its team's ink, the orphan's in its", capped)
	}
	// the parent leaves while its subagent runs on: the subagent keeps its
	// character, and the next to arrive takes the parent's
	delete(office.Agents, p1.ID)
	p3 := arrive(office, 6)
	for range 3 {
		now = now.Add(time.Second)
		castRender(t, e, castIn(t, office, now))
	}
	drawnAs(t, e, sub, 1, -1)
	drawnAs(t, e, orphan, 0, -1)
	drawnAs(t, e, p3, 1, -1)
}

// A new engine starts with no one cast, as the office does after a restart:
// those in the office take the characters again, in the order they arrived.
func TestANewEngineHandsTheCharactersOutAgain(t *testing.T) {
	office := agent.UniformScene(16)
	slots := make([]*agent.Slot, 0, 6)
	for id := range agent.ID(6) {
		slots = append(slots, arrive(office, 60-id))
	}
	e := castEngine(t)
	castRender(t, e, castIn(t, office, nightfall))
	delete(office.Agents, slots[0].ID)
	delete(office.Agents, slots[2].ID)
	castRender(t, e, castIn(t, office, nightfall.Add(time.Second)))
	if e.cast[slots[1].ID] != 1 || e.cast[slots[5].ID] != 5 {
		t.Fatalf("the cast before a restart: %v", e.cast)
	}
	restarted := castEngine(t)
	castRender(t, restarted, castIn(t, office, nightfall.Add(2*time.Second)))
	for i, s := range []*agent.Slot{slots[1], slots[3], slots[4], slots[5]} {
		if restarted.cast[s.ID] != i {
			t.Errorf("after a restart, agent %d is given %d, want %d", s.ID, restarted.cast[s.ID], i)
		}
	}
}

// A frame with no agent list tells the cast nothing: the agents running before
// it keep their characters after it, gaps and all, whether it is live or a
// still. An office everyone has left, an empty list, frees every character.
func TestCharactersSurviveAFrameWithNoAgentList(t *testing.T) {
	e := castEngine(t)
	office := agent.UniformScene(16)
	slots := make([]*agent.Slot, 0, 23)
	for id := range agent.ID(23) {
		slots = append(slots, arrive(office, 1000-id))
	}
	now := nightfall
	step := func(agents *agent.Scene, settled bool) {
		now = now.Add(time.Second)
		in := castIn(t, agents, now)
		in.Settled = settled
		castRender(t, e, in)
	}
	step(office, false)
	delete(office.Agents, slots[3].ID)
	step(office, false)
	running := slices.Delete(slices.Clone(slots), 3, 4)
	given := maps.Clone(e.cast)
	for _, settled := range []bool{false, true} {
		step(nil, settled)
		step(office, false)
		changed := 0
		for _, s := range running {
			if e.cast[s.ID] != given[s.ID] {
				changed++
			}
			i := given[s.ID]
			set := -1
			if i >= 7 {
				set = (i/7 - 1) % 2
			}
			drawnAs(t, e, s, i%7, set)
		}
		if changed > 0 {
			t.Errorf("after a frame with no agent list (settled %v), %d of %d running agents changed character", settled, changed, len(running))
		}
	}
	step(agent.UniformScene(16), false)
	if len(e.cast) != 0 || len(e.castSeq) != 0 {
		t.Errorf("an office everyone has left still casts %v", e.cast)
	}
}

// look is what one agent was first drawn as: the index it was given and its
// art standing.
type look struct {
	index int
	art   *art.Frame
}

// run is one agent's life: its id and the slot's place in the arrival order.
type run struct {
	id  agent.ID
	seq uint64
}

// churn is an office that reads change as tuios's do, at random, and what
// they changed.
type churn struct {
	office *agent.Scene
	draw   *rng.Stream
	next   agent.ID
	// arrivals counts the agents that arrived, subs the subagents among them;
	// departures those that set out to leave, returns those back within their
	// grace, and moves the changes of where an agent works.
	arrivals, subs, departures, returns, moves int
}

func (c *churn) roll(n int) int { return rng.Spread(c.draw.Draw(), n) }

// read changes the office as one read at now: some arrive, several at once
// and subagents among them; some set out to leave, their subagents with them,
// some come back within their grace, and those past it are gone; some learn
// or change where they work. Then everyone staying is seated.
func (c *churn) read(now time.Time) {
	living := c.office.Sorted()
	for range c.roll(4) * c.roll(2) {
		c.arrive(living)
	}
	for _, s := range living {
		c.change(s, living, now)
		if c.roll(5) == 0 {
			s.Cwd, s.UnknownCwd = fmt.Sprintf("/elsewhere/%d", c.roll(9)), c.roll(3) == 0
			c.moves++
		}
	}
	c.office.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return nil })
}

// arrive brings in one more agent, now and then a subagent of one of the main
// agents of living who stay; none past fourteen in the office.
func (c *churn) arrive(living []*agent.Slot) {
	if len(c.office.Agents) >= 14 {
		return
	}
	var mains []*agent.Slot
	for _, s := range living {
		if s.ParentID == nil && s.ExitingAt == nil {
			mains = append(mains, s)
		}
	}
	if len(mains) > 0 && c.roll(4) == 0 {
		dispatch(c.office, c.next, mains[c.roll(len(mains))].ID)
		c.subs++
	} else {
		arrive(c.office, c.next)
	}
	c.next++
	c.arrivals++
}

// change has s, of living, leave or come back: gone once its grace is over,
// back within it now and then, or setting out to leave, with its subagents.
func (c *churn) change(s *agent.Slot, living []*agent.Slot, now time.Time) {
	switch {
	case s.ExitingAt != nil && now.Sub(*s.ExitingAt) >= 3*time.Second:
		delete(c.office.Agents, s.ID)
	case s.ExitingAt != nil && c.roll(6) == 0:
		s.ExitingAt = nil
		c.returns++
	case s.ExitingAt == nil && c.roll(12) == 0:
		s.ExitingAt = new(now)
		c.departures++
		for _, sub := range living {
			if sub.ParentID != nil && *sub.ParentID == s.ID && sub.ExitingAt == nil {
				sub.ExitingAt = new(now)
			}
		}
	}
}

// checkCast fails t unless every agent in office is given a character by e
// after read, no two main agents the same, and each drawn as it was first,
// which first holds; and counts those given an index past the cast.
func checkCast(t *testing.T, e *Engine, office *agent.Scene, read int, first map[run]look) int {
	t.Helper()
	past := 0
	held := map[int]agent.ID{}
	for _, s := range office.Sorted() {
		index, ok := e.cast[s.ID]
		if !ok {
			t.Fatalf("read %d: agent %d is given no character", read, s.ID)
		}
		if other, taken := held[index]; taken && s.ParentID == nil {
			t.Errorf("read %d: agents %d and %d are both given %d", read, other, s.ID, index)
		}
		if s.ParentID == nil {
			held[index] = s.ID
		}
		if index >= 7 {
			past++
		}
		r, got := run{s.ID, s.Seq}, look{index, worn(e, s)}
		if was, seen := first[r]; !seen {
			first[r] = got
		} else if was.index != got.index || !sameArt(was.art, got.art) {
			t.Fatalf("read %d: agent %d, given %d, is now given %d, or drawn otherwise", read, s.ID, was.index, got.index)
		}
	}
	return past
}

// Over 200 reads in which agents arrive, several at once and subagents among
// them, walk out, come back within their grace or are gone, and learn or
// change where they work, every agent is drawn as the character it was first
// drawn as for as long as it runs.
func TestACharacterNeverChangesWhileItsAgentRuns(t *testing.T) {
	e := castEngine(t)
	c := &churn{office: agent.UniformScene(16), draw: rng.NewStream(7), next: 1}
	first := map[run]look{}
	now, past := nightfall, 0
	for read := range 200 {
		now = now.Add(time.Second)
		c.read(now)
		castRender(t, e, castIn(t, c.office, now))
		past += checkCast(t, e, c.office, read, first)
	}
	t.Logf("%d arrivals (%d subagents), %d departures, %d returns, %d moves, %d agents seen past the cast",
		c.arrivals, c.subs, c.departures, c.returns, c.moves, past)
	if c.arrivals < 40 || c.subs < 5 || c.departures < 20 || c.returns < 3 || c.moves < 50 || past == 0 {
		t.Error("the reads reach too little of what changes an office")
	}
}
