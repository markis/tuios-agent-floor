package scene

import (
	"fmt"
	"image"
	"maps"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// A built-in layout is lived in: over half an hour of simulated time agents
// arrive, work, idle, wander, chat and leave in the open-floor office, a frame
// painted each second, and the office stays the one layout the whole way.

const (
	liveMinutes = 30
	liveAgents  = 12
)

// liveChat is one bubble seen: who spoke, where.
type liveChat struct {
	at    time.Duration
	venue string
}

// liveRun is what one pane's half hour showed.
type liveRun struct {
	seated map[agent.ID]bool // drew the agent at its desk's seat
	rested map[string]bool   // stops somebody was drawn resting at
	chats  []liveChat
}

// seatPlace is where the frame of the sitter at desk d of s starts, as figure's
// atHome puts it, before the breath lifts it a row.
func seatPlace(s *layout.Scene, d int) layout.Point {
	desk := s.HomeDesks[d]
	return fitted(s, layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk.At, desk.Facing, s.Inner))
}

// standSlack is how many pixels from a stop's point a standing figure still
// counts as resting at it.
const standSlack = 5

// stopDistance is the squared distance from the stop of s nearest the feet of
// the figure whose frame starts at p.
func stopDistance(s *layout.Scene, p layout.Point) int {
	best := 1 << 30
	for i := range s.Waypoints {
		w := s.Waypoints[i].Pos
		dx, dy := w.X-(p.X+officeRoom().CharacterSpriteW/2), w.Y-(p.Y+officeRoom().WalkingYOff)
		best = min(best, dx*dx+dy*dy)
	}
	return best
}

// nearestStop names the waypoint of s that p (a figure's top-left) stands nearest.
func nearestStop(s *layout.Scene, p layout.Point) string {
	best, bestD := -1, 1<<30
	for i := range s.Waypoints {
		w := s.Waypoints[i].Pos
		dx, dy := w.X-(p.X+officeRoom().CharacterSpriteW/2), w.Y-(p.Y+officeRoom().WalkingYOff)
		if d := dx*dx + dy*dy; d < bestD {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return "none"
	}
	return fmt.Sprintf("%s#%d@%d,%d", s.Waypoints[best].Piece.Name, best, s.Waypoints[best].Pos.X, s.Waypoints[best].Pos.Y)
}

func TestAnOpenFloorOfficeIsLivedIn(t *testing.T) {
	panes := []layout.Viewport{
		layout.Full(100, 78), layout.Full(168, 116), layout.Full(226, 148), layout.Full(132, 96), layout.Full(300, 200),
	}
	totalChats := 0
	for _, v := range panes {
		run := liveLayout(t, "open-floor", 0, v, liveMinutes)
		t.Logf("%v: %d seated, %d stops rested at, %d bubbles", v, len(run.seated), len(run.rested), len(run.chats))
		venues := map[string]int{}
		for _, c := range run.chats {
			venues[c.venue]++
		}
		t.Logf("  rested at %v; bubbles by venue %v", slices.Sorted(maps.Keys(run.rested)), venues)
		totalChats += len(run.chats)
		lounge := 0
		for _, c := range run.chats {
			if strings.HasPrefix(c.venue, "couch_seat#") {
				lounge++
			}
		}
		if lounge == 0 {
			t.Errorf("%v: nobody chatted at the lounge's couch seats; bubbles by venue %v", v, venues)
		}
	}
	if totalChats == 0 {
		t.Error("nobody chatted in any pane")
	}
}

// liveLayout lives minutes of simulated time in floor of the layout called name on pane v.
func liveLayout(t *testing.T, name string, floor int, v layout.Viewport, minutes int) liveRun {
	t.Helper()
	run := liveRun{seated: map[agent.ID]bool{}, rested: map[string]bool{}}
	var at time.Duration
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%v at %v: the engine panicked: %v\n%s", v, at, r, debug.Stack())
		}
	}()
	e := testEngine(t)
	s, ok := e.layoutFor(name, v, floor)
	if !ok {
		t.Fatalf("%v: %s does not fit floor %d", v, name, floor)
	}
	n := min(liveAgents, len(s.HomeDesks))
	if n < 4 {
		t.Fatalf("%v: the floor seats %d", v, len(s.HomeDesks))
	}
	canvas := image.Rect(0, 0, s.BufW, s.BufH)
	slots := make([]*agent.Slot, n)
	for i := range slots {
		slots[i] = &agent.Slot{
			ID: agent.FromParts("claude-code", fmt.Sprintf("/lived/%d.jsonl", i)), Source: "claude-code", Cwd: "/lived",
			Desk: &agent.FloorDesk{Floor: floor, Index: i}, State: agent.IdleActivity(),
		}
	}
	office := agent.UniformScene(16)
	leaves := map[int]time.Duration{n - 1: 20 * time.Minute, n - 2: 24 * time.Minute}
	for at = 0; at < time.Duration(minutes)*time.Minute; at += time.Second {
		now := nightfall.Add(at)
		for i, sl := range slots {
			liveStep(office, sl, i, at, leaves[i])
		}
		in := live(floor, now, office)
		in.Viewport, in.Layout = v, name
		f, ok := e.Render(in)
		if !ok {
			t.Fatalf("%v at %v: no office", v, at)
		}
		if f.Layout != s {
			t.Fatalf("%v at %v: the scene is not %s's one", v, at, name)
		}
		liveCheckFrame(t, &run, e, &f, v, at, canvas)
	}
	for _, sl := range slots {
		if !run.seated[sl.ID] {
			t.Errorf("%v: agent %v (desk %d) was never drawn at its seat", v, sl.ID, sl.Desk.Index)
		}
	}
	if len(run.rested) == 0 {
		t.Errorf("%v: nobody rested at a stop in %d minutes", v, minutes)
	}
	return run
}

// liveStep moves slot i of the office to at: it arrives at 10 s apiece, then
// by turns works a minute and idles four (phased by i), and, where it has a
// leave time, starts its exit then and is gone once the exit grace is over.
func liveStep(office *agent.Scene, sl *agent.Slot, i int, at, leave time.Duration) {
	now := nightfall.Add(at)
	switch {
	case at < time.Duration(i)*10*time.Second:
	case at == time.Duration(i)*10*time.Second:
		sl.CreatedAt, sl.LastEventAt, sl.StateStartedAt, sl.ArrivedAt = now, now, now, &now
		sl.State = editing()
		office.Agents[sl.ID] = sl
	case leave != 0 && at == leave:
		sl.ExitingAt = &now
	case leave != 0 && at == leave+agent.ExitGrace+time.Second:
		delete(office.Agents, sl.ID)
	case sl.ExitingAt == nil:
		phase := (at + time.Duration(i)*17*time.Second) % (5 * time.Minute)
		want, since := editing(), at-phase
		if phase >= time.Minute {
			want, since = agent.IdleActivity(), at-phase+time.Minute
		}
		if want.Kind != sl.State.Kind {
			sl.State, sl.StateStartedAt, sl.LastEventAt = want, nightfall.Add(since), now
		}
	}
}

// liveCheckFrame reads f: whose seat is drawn, which stop is rested at, who
// spoke, and that no figure leaves the canvas.
func liveCheckFrame(t *testing.T, run *liveRun, e *Engine, f *Frame, v layout.Viewport, at time.Duration, canvas image.Rectangle) {
	t.Helper()
	s := f.Layout
	for i := range f.Placements {
		p := &f.Placements[i]
		if box := e.FigureBounds(*p); !box.In(canvas) {
			t.Errorf("%v at %v: figure %v drawn at %v, outside the canvas %v", v, at, p.ID, box, canvas)
		}
		if walks(p) {
			continue
		}
		seat := seatPlace(s, p.Desk)
		if p.TopLeft.X == seat.X && p.TopLeft.Y >= seat.Y-2 && p.TopLeft.Y <= seat.Y {
			run.seated[p.ID] = true
		} else if p.Piece != art.Standing || stopDistance(s, p.TopLeft) <= standSlack*standSlack {
			// resting on a seat, or standing at a stop (and not ambling by one)
			run.rested[nearestStop(s, p.TopLeft)] = true
		}
	}
	for _, b := range f.Text.Bubbles {
		for j := range f.Text.Badges {
			badge := &f.Text.Badges[j]
			if badge.At.X != b.At.X || badge.At.Y < b.At.Y {
				continue
			}
			if p, ok := placementOf(f, badge.Agent); ok {
				run.chats = append(run.chats, liveChat{at, nearestStop(s, p.TopLeft)})
			}
			break
		}
	}
}
