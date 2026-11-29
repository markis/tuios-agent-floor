package outside

import (
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// testZone is the one zone the tests read: +5:45, neither UTC nor a whole hour
// (sky/helpers_test.go).
var testZone = time.FixedZone("test", 5*3600+45*60)

// dayZero is day 0 for every helper: a day no holiday touches.
var dayZero = time.Date(2026, 1, 2, 0, 0, 0, 0, testZone)

func atHour(h int) time.Time { return dayZero.Add(time.Duration(h) * time.Hour) }

// onDay is local h:00, day days after day 0, counted by calendar.
func onDay(day, h int) time.Time { return dayZero.AddDate(0, 0, day).Add(time.Duration(h) * time.Hour) }

func normal() *theme.Theme { return worldtest.Variant("normal") }

// momentAt is the clear sky at now under th, seen from the ground.
func momentAt(th *theme.Theme, now time.Time) sky.Moment {
	return momentIn(th, clock.Full.Timing(now), sky.Clear)
}

// momentIn is the sky under w at timing, seen from the ground.
func momentIn(th *theme.Theme, timing clock.Timing, w sky.Weather) sky.Moment {
	parts := &worldtest.Office().Parts
	return sky.Resolve(sky.At(timing, w), th, &parts.View, &parts.Light, 0, timing)
}

func sceneOf(tb testing.TB, w, h int) *layout.Scene {
	tb.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(w, h), nil, layout.FloorSeed(0))
	if !ok {
		tb.Fatalf("%dx%d must lay out", w, h)
	}
	return s
}

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }
