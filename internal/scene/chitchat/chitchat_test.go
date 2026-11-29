package chitchat

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

var base = time.Unix(1_700_000_000, 0)

func aid(s string) agent.ID { return agent.FromParts("claude-code", s) }

func vis(wp int, path string, room int) Visitor {
	return Visitor{Waypoint: wp, ID: aid(path), Group: max(room, 0), HasGroup: room >= 0}
}

func at(ms int64) time.Time { return base.Add(time.Duration(ms) * time.Millisecond) }

func speaker(t *testing.T, c *Chat, now time.Time) agent.ID {
	t.Helper()
	b, ok := c.Bubble(now)
	if !ok {
		t.Fatalf("no bubble at %v", now.Sub(c.StartedAt))
	}
	return b.Speaker
}

// chitchat.rs:318 bubbles_are_emitted_in_a_deterministic_venue_order.
func TestBubblesComeInADeterministicVenueOrder(t *testing.T) {
	visitors := []Visitor{vis(9, "/i", -1), vis(9, "/j", -1), vis(1, "/a", -1), vis(1, "/b", -1), vis(5, "/e", -1), vis(5, "/f", -1)}
	for round := range 32 {
		var wps []int
		for _, b := range Update(map[Venue]*Chat{}, 0, visitors, base) {
			for _, v := range visitors {
				if v.ID == b.Speaker {
					wps = append(wps, v.Waypoint)
					break
				}
			}
		}
		if !slices.Equal(wps, []int{1, 5, 9}) {
			t.Fatalf("round %d: venues %v, want [1 5 9]", round, wps)
		}
	}
}

// chitchat.rs:345 test_expires_after_total_ms.
func TestAChatExpiresAfterItsTotal(t *testing.T) {
	if !NewChat([]agent.ID{aid("/a"), aid("/b")}, base).Expired(at(7000)) {
		t.Error("not expired at 7000 ms")
	}
}

// chitchat.rs:352 test_not_expired_before_total_ms.
func TestAChatIsNotExpiredBeforeItsTotal(t *testing.T) {
	if NewChat([]agent.ID{aid("/a"), aid("/b")}, base).Expired(at(3000)) {
		t.Error("expired at 3000 ms")
	}
}

// chitchat.rs:359 round_robin_two_participants_alternates.
func TestTwoParticipantsAlternate(t *testing.T) {
	c := NewChat([]agent.ID{aid("/a"), aid("/b")}, base)
	p := c.Participants
	for i, want := range []agent.ID{p[0], p[1], p[0]} {
		if got := speaker(t, c, at(int64(i)*1500)); got != want {
			t.Errorf("turn %d: speaker %v, want %v", i, got, want)
		}
	}
}

// chitchat.rs:381 round_robin_three_participants_wraps.
func TestThreeParticipantsWrap(t *testing.T) {
	c := NewChat([]agent.ID{aid("/x"), aid("/y"), aid("/z")}, base)
	p := c.Participants
	for turn, want := range []agent.ID{p[0], p[1], p[2], p[0]} {
		if got := speaker(t, c, at(int64(turn)*1500)); got != want {
			t.Errorf("turn %d: speaker %v, want %v", turn, got, want)
		}
	}
}

// chitchat.rs:397 empty_participants_yields_no_bubble.
func TestNobodyPresentSaysNothing(t *testing.T) {
	if _, ok := NewChat(nil, base).Bubble(base); ok {
		t.Error("an empty chat speaks")
	}
}

// chitchat.rs:404 no_bubble_after_four_turns.
func TestNoBubbleAfterFourTurns(t *testing.T) {
	if _, ok := NewChat([]agent.ID{aid("/a"), aid("/b")}, base).Bubble(at(6000)); ok {
		t.Error("a chat speaks at its total")
	}
}

// chitchat.rs:414 current_bubble_line_advances_across_turns_not_frozen.
func TestTheLineAdvancesAcrossTurns(t *testing.T) {
	c := NewChat([]agent.ID{aid("/a"), aid("/b")}, base)
	seen := map[string]bool{}
	for turn := range int64(Turns) {
		b, ok := c.Bubble(at(turn * TurnMS))
		if !ok || !slices.Contains(Lines[:], b.Text) {
			t.Fatalf("turn %d: %q, %v", turn, b.Text, ok)
		}
		seen[b.Text] = true
	}
	if len(seen) < 2 {
		t.Errorf("the line is frozen: %v", seen)
	}
}

// computed from chitchat.rs:109-166, no reference test value (notes section 10).
func TestTheLinesArePinned(t *testing.T) {
	c := NewChat([]agent.ID{1, 2}, time.UnixMilli(0))
	for turn, want := range []string{"bisect bad", "hotfix!", "revert?", "memory leak"} {
		if b, _ := c.Bubble(time.UnixMilli(int64(turn) * TurnMS)); b.Text != want {
			t.Errorf("turn %d says %q, want %q", turn, b.Text, want)
		}
	}
	if len(Lines) != 49 {
		t.Errorf("%d lines", len(Lines))
	}
}

// chitchat.rs:436 meeting_slots_in_same_room_form_one_conversation.
func TestMeetingSlotsInOneRoomFormOneConversation(t *testing.T) {
	chats := map[Venue]*Chat{}
	b := Update(chats, 0, []Visitor{vis(4, "/a", 0), vis(5, "/b", 0)}, base)
	if _, ok := chats[Venue{Floor: 0, Room: true, ID: 0}]; !ok || len(chats) != 1 || len(b) != 1 {
		t.Errorf("%d chats, %d bubbles", len(chats), len(b))
	}
}

// chitchat.rs:450 two_meeting_rooms_host_separate_conversations.
func TestTwoMeetingRoomsHostSeparateConversations(t *testing.T) {
	chats := map[Venue]*Chat{}
	b := Update(chats, 0, []Visitor{vis(4, "/a", 0), vis(5, "/b", 0), vis(8, "/c", 1), vis(9, "/d", 1)}, base)
	_, r0 := chats[Venue{0, true, 0}]
	_, r1 := chats[Venue{0, true, 1}]
	if len(chats) != 2 || !r0 || !r1 || len(b) != 2 {
		t.Errorf("%d chats, %d bubbles", len(chats), len(b))
	}
}

// chitchat.rs:473 distinct_waypoints_do_not_merge.
func TestDistinctWaypointsDoNotMerge(t *testing.T) {
	chats := map[Venue]*Chat{}
	b := Update(chats, 0, []Visitor{vis(0, "/a", -1), vis(0, "/b", -1), vis(1, "/c", -1)}, base)
	if _, ok := chats[Venue{0, false, 0}]; !ok || len(chats) != 1 || len(b) != 1 {
		t.Errorf("%d chats, %d bubbles", len(chats), len(b))
	}
}

// chitchat.rs:488 single_visitor_starts_no_conversation.
func TestASingleVisitorStartsNoConversation(t *testing.T) {
	chats := map[Venue]*Chat{}
	if b := Update(chats, 0, []Visitor{vis(0, "/a", -1)}, base); len(chats) != 0 || len(b) != 0 {
		t.Errorf("%d chats, %d bubbles", len(chats), len(b))
	}
}

// chitchat.rs:498 participant_join_extends_rotation.
func TestAJoiningParticipantExtendsTheRotation(t *testing.T) {
	chats := map[Venue]*Chat{}
	key := Venue{0, true, 0}
	Update(chats, 0, []Visitor{vis(4, "/a", 0), vis(5, "/b", 0)}, base)
	if n := len(chats[key].Participants); n != 2 {
		t.Fatalf("%d participants", n)
	}
	Update(chats, 0, []Visitor{vis(4, "/a", 0), vis(5, "/b", 0), vis(6, "/c", 0)}, at(500))
	if n := len(chats[key].Participants); n != 3 {
		t.Errorf("%d participants after a join", n)
	}
}

// chitchat.rs:519 update_and_collect_expires_old.
func TestUpdateExpiresOldChats(t *testing.T) {
	chats := map[Venue]*Chat{}
	visitors := []Visitor{vis(0, "/a", -1), vis(0, "/b", -1)}
	Update(chats, 0, visitors, base)
	b := Update(chats, 0, visitors, at(7000))
	if len(chats) != 1 || len(b) != 1 {
		t.Errorf("%d chats, %d bubbles; want a fresh one that speaks at once", len(chats), len(b))
	}
}

// chitchat.rs:538 multi_slot_venues_collapse_to_first_of_their_own_kind.
func TestGroupVenuesCollapseToTheFirstOfTheirOwnKind(t *testing.T) {
	catalog := worldtest.Office().Pack.Catalog()
	wp := func(piece string, x int) layout.Waypoint {
		return layout.Waypoint{Pos: layout.Point{X: x, Y: 10}, Piece: catalog[piece]}
	}
	wps := []layout.Waypoint{
		wp("pantry_counter", 0), wp("couch_seat", 10), wp("couch_seat", 16), wp("couch_seat", 22),
		wp("island_stand", 40), wp("island_stand", 50), wp("snack_shelf", 60), wp("meeting_sofa_seat", 70),
	}
	for _, tc := range []struct{ wp, want int }{
		{1, 1}, {3, 1}, {5, 4}, {4, 4}, {0, 0}, {6, 6}, {7, 7},
	} {
		if got := VenueWaypoint(tc.wp, wps); got != tc.want {
			t.Errorf("VenueWaypoint(%d) = %d, want %d", tc.wp, got, tc.want)
		}
	}
	if got := VenueWaypoint(5, nil); got != 5 {
		t.Errorf("with no waypoints: %d, want 5", got)
	}
}

// waypointPieces are the catalog entries an agent rests at, one for each kind
// of waypoint today's office places.
var waypointPieces = []string{
	"couch_seat", "pantry_counter", "phone_booth", "standing_desk", "vending_machine",
	"printer", "meeting_sofa_seat", "meeting_chair", "island_stand", "snack_shelf",
}

// chitchat.rs:568 supports_chitchat_kinds.
func TestSupportsChitchatKinds(t *testing.T) {
	catalog := worldtest.Office().Pack.Catalog()
	for _, name := range waypointPieces {
		w := layout.Waypoint{Piece: catalog[name]}
		want := name != "phone_booth" && name != "standing_desk"
		if Supports(&w) != want {
			t.Errorf("Supports(%s) = %v", name, !want)
		}
	}
}

// chitchat.rs:582 exactly_two_waypoint_kinds_are_group_venues.
func TestExactlyTwoKindsAreGroupVenues(t *testing.T) {
	catalog := worldtest.Office().Pack.Catalog()
	n := 0
	for _, name := range waypointPieces {
		if catalog[name].Chat == art.ChatGroup {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d group kinds, want 2", n)
	}
}

// computed from chitchat.rs:142-146 (a backward clock reads as expired), no reference test.
func TestABackwardClockEndsAChat(t *testing.T) {
	c := NewChat([]agent.ID{aid("/a"), aid("/b")}, base)
	back := base.Add(-time.Second)
	if !c.Expired(back) {
		t.Error("a backward clock is not expired")
	}
	if _, ok := c.Bubble(back); ok {
		t.Error("a backward clock speaks")
	}
}
