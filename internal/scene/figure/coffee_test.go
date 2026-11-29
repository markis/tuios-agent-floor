package figure

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/walk"
)

func coffeeID() agent.ID { return agent.FromParts("claude-code", "coffee-test") }

func stampOf(t *testing.T, c *Coffee) time.Time {
	t.Helper()
	got, ok := c.Fetched(coffeeID())
	if !ok {
		t.Fatal("no cup recorded")
	}
	return got
}

// floor/tests.rs:693 a_record_stamps_only_new_carriers.
func TestARecordStampsOnlyNewCarriers(t *testing.T) {
	c, id, t0 := NewCoffee(), coffeeID(), time.Unix(1_700_000_000, 0)
	c.Record([]agent.ID{id}, t0)
	if got := stampOf(t, c); !got.Equal(t0) {
		t.Fatalf("stamp %v, want %v", got, t0)
	}
	c.Record([]agent.ID{id}, t0.Add(60*time.Second))
	if got := stampOf(t, c); !got.Equal(t0) {
		t.Errorf("a known carrier restamped: %v", got)
	}
	c.Evict(agent.UniformScene(16))
	if _, ok := c.Fetched(id); ok {
		t.Error("an agent gone from the office keeps its cup")
	}
	c.Record([]agent.ID{id}, t0)
	c.Evict(nil)
	if _, ok := c.Fetched(id); ok {
		t.Error("Evict(nil) keeps a cup")
	}
	if _, ok := (*Coffee)(nil).Fetched(id); ok {
		t.Error("a nil store holds a cup")
	}
}

// floor/tests.rs:712 a_second_trip_after_the_steam_window_restamps.
func TestASecondTripAfterTheSteamWindowRestamps(t *testing.T) {
	c, id, t0 := NewCoffee(), coffeeID(), time.Unix(1_700_000_000, 0)
	c.Record([]agent.ID{id}, t0)
	c.Record([]agent.ID{id}, t0.Add(119*time.Second))
	if got := stampOf(t, c); !got.Equal(t0) {
		t.Errorf("at 119 s the stamp is %v", got)
	}
	c.Record([]agent.ID{id}, t0.Add(120*time.Second))
	if got := stampOf(t, c); !got.Equal(t0.Add(120 * time.Second)) {
		t.Errorf("at 120 s the stamp is %v", got)
	}
}

// floor/tests.rs:734 a_record_keeps_its_stamp_on_a_backward_clock.
func TestARecordKeepsItsStampOnABackwardClock(t *testing.T) {
	c, id, t0 := NewCoffee(), coffeeID(), time.Unix(1_700_000_000, 0)
	c.Record([]agent.ID{id}, t0)
	c.Record([]agent.ID{id}, t0.Add(-10*time.Second))
	if got := stampOf(t, c); !got.Equal(t0) {
		t.Errorf("stamp %v, want %v", got, t0)
	}
}

func TestCarriersAreWhoWalksWithCoffee(t *testing.T) {
	s := officeOf(t)
	north, east, seated := atDesk(3, 0, agent.IdleActivity()), atDesk(4, 1, agent.IdleActivity()), atDesk(5, 2, agent.IdleActivity())
	a := layout.Point{X: s.Corridor.X + 20, Y: s.Corridor.Y + 22}
	up := legFrom(a, layout.Point{X: a.X, Y: a.Y - 20})
	across := corridorLeg(s)
	in := inputOf(t, s, rigNow, clock.Full, north, east, seated).withPoses(map[agent.ID]walk.Pose{
		north.ID:  {Walking: true, Segment: up, Coffee: true},
		east.ID:   {Walking: true, Segment: across, Coffee: true},
		seated.ID: {Coffee: true},
	})
	if got := Carriers(in); !slices.Equal(got, []agent.ID{north.ID, east.ID}) {
		t.Errorf("carriers %v, want %v", got, []agent.ID{north.ID, east.ID})
	}
	if p := Place(in)[0]; p.Piece != art.WalkingBack {
		t.Errorf("northbound drawn as %v", p.Piece)
	}
	if got := Carriers(in.withPoses(nil)); got != nil {
		t.Errorf("without poses: %v", got)
	}
}

// sim/mod.rs:1077-1084 an exit walk carries the cup the store holds.
func TestALeaverCarriesItsCupOut(t *testing.T) {
	s := officeOf(t)
	leaver := atDesk(5, 2, agent.IdleActivity())
	leaver.ExitingAt = new(rigNow)
	poses := map[agent.ID]walk.Pose{leaver.ID: walking(corridorLeg(s))}
	in := inputOf(t, s, rigNow, clock.Full, leaver).withPoses(poses)
	in.Coffee = NewCoffee()
	if p := onlyOne(t, in); p.Piece != art.Walking || len(Carriers(in)) != 0 {
		t.Errorf("without a cup: %v, carriers %v", p.Piece, Carriers(in))
	}
	in.Coffee.Record([]agent.ID{leaver.ID}, rigNow)
	if p := onlyOne(t, in); p.Piece != art.WalkingCoffee {
		t.Errorf("with a cup: %v", p.Piece)
	}
	if got := Carriers(in); !slices.Equal(got, []agent.ID{leaver.ID}) {
		t.Errorf("carriers %v", got)
	}
}

// sim/mod.rs:787-818 desk_props.
func TestADeskShowsItsOccupantsCup(t *testing.T) {
	at := layout.Point{X: 40, Y: 30}
	for _, facing := range []art.Facing{art.South, art.North} {
		sc := oneDesk(at, facing, bareOffice)
		slot := atDesk(3, 0, agent.IdleActivity())
		in := inputOf(t, sc, rigNow, clock.Full, slot)
		in.Coffee = NewCoffee()
		in.Coffee.Record([]agent.ID{slot.ID}, rigNow.Add(-10*time.Second))
		d := Desks(in)[0]
		mark := in.Pack.DeskMark(facing, "cup")
		f := in.Pack.Piece(art.DeskCup).FrameAt(0)
		if d.Cup == nil || !d.Steaming {
			t.Fatalf("%v: cup %v steaming %v", facing, d.Cup, d.Steaming)
		}
		want := layout.Point{X: at.X + mark.X, Y: in.Pack.DeskArtTop(facing, at.Y) + mark.Y + 1 - f.H()}
		if facing == art.North {
			want.X += 1 - f.W()
		}
		if d.Cup.Piece != art.DeskCup || d.Cup.At != want || d.Cup.Mirrored != (facing == art.North) {
			t.Errorf("%v: cup %+v, want at %v", facing, *d.Cup, want)
		}
		for name, fetched := range map[string]time.Duration{"120 s ago": -120 * time.Second, "5 s ahead": 5 * time.Second} {
			cold := NewCoffee()
			cold.Record([]agent.ID{slot.ID}, rigNow.Add(fetched))
			in.Coffee = cold
			if got := Desks(in)[0]; got.Cup == nil || got.Steaming {
				t.Errorf("%v, fetched %s: cup %v steaming %v", facing, name, got.Cup, got.Steaming)
			}
		}
		in.Coffee = nil
		if got := Desks(in)[0]; got.Cup != nil || got.Steaming {
			t.Errorf("%v: a cup with no store", facing)
		}
		leaver := atDesk(3, 0, agent.IdleActivity())
		leaver.ExitingAt = new(rigNow)
		gone := inputOf(t, sc, rigNow, clock.Full, leaver)
		gone.Coffee = NewCoffee()
		gone.Coffee.Record([]agent.ID{leaver.ID}, rigNow)
		if got := Desks(gone)[0]; got.Cup != nil {
			t.Errorf("%v: a leaver's desk shows a cup", facing)
		}
	}
}
