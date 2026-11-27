// Package chitchat decides who talks to whom, and what they say: agents at one
// spot trade quips in turn, a few seconds at a time, and a frame shows the speaker's
// line as a bubble over its badge. It is a port of pixtuoid's chitchat.rs.
package chitchat

import (
	"math/bits"
	"slices"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/rng"
)

// The exchange's timing (chitchat.rs:15-19).
const (
	// TurnMS is how long one speaker holds the bubble.
	TurnMS = 1500
	// Turns is how many turns an exchange runs.
	Turns = 4
	// TotalMS is how long an exchange lasts.
	TotalMS = Turns * TurnMS
)

// Lines are the quips (chitchat.rs:24-74), in the reference's order.
var Lines = [...]string{
	"git push -f", "// TODO", "LGTM!", "works on my", "ship it!",
	"npm install", "sudo !!", "404", "seg fault", "it compiled!",
	"rebase time", "merge pls", "async await", "rm -rf node_",
	"NaN === NaN", "overflow", "undefined?", "coffee++", "looks good",
	"trust me", "no tests?", "WONTFIX", "type: any", "blame git",
	"it's DNS", "flaky test", "force push", "cherry-pick", "off by one",
	"heisenbug", "rubber duck", "stash pop", "bisect bad", "hotfix!",
	"revert?", "memory leak", "cache miss", "deadlock", "panic!()",
	"unwrap()", "borrow chk", "CI is red", "rollback!", "vibe coding",
	"needs rebase", "more coffee?", "standup?", "lunch?", "ship friday",
}

// Venue is where a conversation is held (chitchat.rs:80-95): a meeting room as a
// whole (ID its room id), else one waypoint (ID its index), on a floor.
type Venue struct {
	Floor int
	Room  bool
	ID    int
}

// Visitor is an agent at a venue this frame (chitchat.rs:226-235).
type Visitor struct {
	// Waypoint is the visitor's waypoint index.
	Waypoint int
	ID       agent.ID
	// Room is the meeting room of a meeting slot, where HasRoom.
	Room    int
	HasRoom bool
}

// Bubble is a quip and who says it (chitchat.rs:206-213); a painter hangs it over
// the speaker's badge.
type Bubble struct {
	Text    string
	Speaker agent.ID
}

// Chat is a live conversation among the agents at a venue (chitchat.rs:98-168).
type Chat struct {
	// Participants are the attendees, ascending by id.
	Participants []agent.ID
	// StartedAt is the turn and expiry clock's zero.
	StartedAt time.Time
	seed      uint64
}

// NewChat starts a conversation among ids at now (chitchat.rs:109-125). Its seed
// folds the sorted, deduplicated ids from now's epoch milliseconds, so the lines
// do not depend on the order ids came in.
func NewChat(ids []agent.ID, now time.Time) *Chat {
	c := &Chat{StartedAt: now}
	c.SetParticipants(ids)
	acc := uint64(max(now.UnixMilli(), 0)) * rng.GoldenGamma
	for _, id := range c.Participants {
		acc = bits.RotateLeft64(acc, 7) ^ uint64(id)
	}
	c.seed = acc
	return c
}

// SetParticipants replaces the attendees with ids, sorted and deduplicated
// (chitchat.rs:128-135). ids is not changed.
func (c *Chat) SetParticipants(ids []agent.ID) {
	p := slices.Clone(ids)
	slices.Sort(p)
	c.Participants = slices.Compact(p)
}

// elapsedMS is the whole milliseconds since the chat began; a backward clock
// reads as the total, an expired chat (chitchat.rs:142-146).
func (c *Chat) elapsedMS(now time.Time) int64 {
	d := now.Sub(c.StartedAt)
	if d < 0 {
		return TotalMS
	}
	return d.Milliseconds()
}

// Expired reports whether the exchange has run its total (chitchat.rs:138-140).
func (c *Chat) Expired(now time.Time) bool { return c.elapsedMS(now) >= TotalMS }

// Bubble is the line spoken now and by whom: the speakers go round the
// participants a turn each. There is none once expired or with nobody present
// (chitchat.rs:154-166).
func (c *Chat) Bubble(now time.Time) (Bubble, bool) {
	elapsed := c.elapsedMS(now)
	if elapsed >= TotalMS || len(c.Participants) == 0 {
		return Bubble{}, false
	}
	turn := elapsed / TurnMS // below Turns here
	return Bubble{
		Text:    Lines[rng.Spread(c.seed+uint64(turn), len(Lines))], //nolint:gosec // turn is 0 to Turns-1
		Speaker: c.Participants[int(turn)%len(c.Participants)],
	}, true
}

// venueClass is how a waypoint kind takes part in chitchat (chitchat.rs:187-223).
type venueClass uint8

const (
	// notSocial is no spot for a chat: the phone booth and standing desk.
	notSocial venueClass = iota
	// solo keys a chat to the visitor's own waypoint.
	solo
	// group makes every slot of the kind one venue, keyed to the first of its kind.
	group
)

func classOf(kind layout.WaypointKind) venueClass {
	switch kind {
	case layout.CouchWaypoint, layout.IslandWaypoint:
		return group
	case layout.PantryWaypoint, layout.VendingMachineWaypoint, layout.PrinterWaypoint,
		layout.MeetingSofaWaypoint, layout.MeetingChairWaypoint, layout.SnackShelfWaypoint:
		return solo
	case layout.PhoneBoothWaypoint, layout.StandingDeskWaypoint:
	}
	return notSocial
}

// Supports reports whether agents at a waypoint of kind can chat.
func Supports(kind layout.WaypointKind) bool { return classOf(kind) != notSocial }

// VenueWaypoint is the waypoint index a visitor at wp, of kind, is grouped under:
// the first waypoint of its kind for a group venue, else wp itself. It finds the
// anchor in waypoints, so one kind's visitors never join another's chat
// (chitchat.rs:187-223).
func VenueWaypoint(kind layout.WaypointKind, wp int, waypoints []layout.Waypoint) int {
	if classOf(kind) == group {
		if i := slices.IndexFunc(waypoints, func(w layout.Waypoint) bool { return w.Kind == kind }); i >= 0 {
			return i
		}
	}
	return wp
}

// Update drops the expired chats, starts or refreshes one per venue with two or
// more visitors, and returns this frame's bubbles, in venue order: by floor, rooms
// before waypoints, then id (chitchat.rs:248-292).
func Update(chats map[Venue]*Chat, floor int, visitors []Visitor, now time.Time) []Bubble {
	for v, c := range chats {
		if c.Expired(now) {
			delete(chats, v)
		}
	}
	at := make(map[Venue][]agent.ID)
	for _, v := range visitors {
		venue := Venue{Floor: floor, ID: v.Waypoint}
		if v.HasRoom {
			venue = Venue{Floor: floor, Room: true, ID: v.Room}
		}
		at[venue] = append(at[venue], v.ID)
	}
	venues := make([]Venue, 0, len(at))
	for v := range at {
		venues = append(venues, v)
	}
	slices.SortFunc(venues, func(a, b Venue) int {
		if a.Floor != b.Floor {
			return a.Floor - b.Floor
		}
		if a.Room != b.Room {
			if a.Room {
				return -1
			}
			return 1
		}
		return a.ID - b.ID
	})
	var bubbles []Bubble
	for _, venue := range venues {
		ids := at[venue]
		if len(ids) < 2 {
			continue
		}
		chat := chats[venue]
		if chat == nil {
			chat = NewChat(ids, now)
			chats[venue] = chat
		}
		chat.SetParticipants(ids)
		if b, ok := chat.Bubble(now); ok {
			bubbles = append(bubbles, b)
		}
	}
	return bubbles
}
