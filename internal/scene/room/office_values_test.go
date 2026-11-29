package room_test

import (
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/room"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's parts hold the floor's light's own values: the neon's fade
// and stutter, and how a vacant floor dims.
func TestTheOfficeThemeHoldsTodaysValues(t *testing.T) {
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	n, l := w.Parts.Sign.Neon, w.Parts.Light.Falloff
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"sign fade_ms", n.FadeMS, room.FadeMS},
		{"sign stutter_ms", n.StutterMS, room.StutterMS},
		{"light vacancy_min_level", l.VacancyMinLevel, room.MinLevel},
		{"light vacancy_debounce_ms", time.Duration(l.VacancyDebounceMS) * time.Millisecond, room.Debounce},
		{"light vacancy_ease_tau_ms", l.VacancyEaseTauMS, room.EaseTauMS},
	} {
		if c.got != c.want {
			t.Errorf("%s is %v, want %v", c.name, c.got, c.want)
		}
	}
	if len(n.StutterFlashesMS) != len(room.StutterFlashesMS) {
		t.Fatalf("the sign stutters in %d flashes, the room in %d", len(n.StutterFlashesMS), len(room.StutterFlashesMS))
	}
	for i, want := range room.StutterFlashesMS {
		if got := n.StutterFlashesMS[i]; uint64(got[0]) != want[0] || uint64(got[1]) != want[1] {
			t.Errorf("the sign's flash %d is %v, want %v", i, got, want)
		}
	}
}
