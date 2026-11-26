package sky

import (
	"time"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/theme"
)

// testZone is the one zone the tests read: +5:45, neither UTC nor a whole hour,
// so epoch and local hours never coincide.
var testZone = time.FixedZone("test", 5*3600+45*60)

// dayZero is day 0 for every helper: a day no holiday touches.
var dayZero = time.Date(2026, 1, 2, 0, 0, 0, 0, testZone)

// onDay is local h:00, day days after day 0, counted by calendar.
func onDay(day, h int) time.Time { return dayZero.AddDate(0, 0, day).Add(time.Duration(h) * time.Hour) }

func atHourMin(h, m int) time.Time {
	return dayZero.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute)
}

func atHour(h int) time.Time { return atHourMin(h, 0) }

func atMS(ms uint64) time.Time { return time.UnixMilli(int64(ms)) }

func utc(y int, mo time.Month, d, h, mi int) time.Time {
	return time.Date(y, mo, d, h, mi, 0, 0, time.UTC)
}

// atWith is the sky at now under weather, whatever the clock picks.
func atWith(now time.Time, w Weather) Sky { return At(clock.Full.Timing(now), Forced(w)) }

// clockSky is the sky at now under the clock's weather.
func clockSky(now time.Time) Sky { return At(clock.Full.Timing(now), ByClock()) }

func normal() *theme.Theme { return theme.ByName("normal") }

func clockFull(now time.Time) clock.Timing { return clock.Full.Timing(now) }
