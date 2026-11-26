package clock

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestLocalHourIsTheTimesOwnLocalHour(t *testing.T) {
	utc := time.Date(2026, 1, 2, 12, 30, 0, 0, time.UTC)
	if got := LocalHour(utc); got != 12.5 {
		t.Errorf("UTC: %v", got)
	}
	kathmandu := time.FixedZone("", 5*3600+45*60)
	if got, want := LocalHour(utc.In(kathmandu)), float32(18)+float32(15)/60; got != want {
		t.Errorf("+5:45: %v, want %v", got, want)
	}
	// The same instant, read in two zones, has two hours.
	if LocalHour(utc) == LocalHour(utc.In(kathmandu)) {
		t.Error("the zone changed nothing")
	}
}

// Each row is an instant in UTC and the hour it is in Chicago, on both sides of
// both jumps of 2026.
func TestDaylightSaving(t *testing.T) {
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	hm := func(h, m int) float32 { return float32(h) + float32(m)/60 }
	for _, tc := range []struct {
		utc, local string // local is the wall clock's reading, zone included
		want       float32
	}{
		// 02:00 CST on March 8 is 03:00 CDT: the hour from 2 to 3 never happens.
		{"2026-03-08T06:00:00Z", "00:00 CST", 0},
		{"2026-03-08T07:59:00Z", "01:59 CST", hm(1, 59)}, // 1.983...
		{"2026-03-08T08:00:00Z", "03:00 CDT", 3},
		{"2026-03-09T04:59:00Z", "23:59 CDT", hm(23, 59)},
		// 02:00 CDT on November 1 is 01:00 CST: the hour from 1 to 2 comes twice.
		{"2026-11-01T05:00:00Z", "00:00 CDT", 0},
		{"2026-11-01T06:30:00Z", "01:30 CDT", 1.5},
		{"2026-11-01T06:59:00Z", "01:59 CDT", hm(1, 59)},
		{"2026-11-01T07:00:00Z", "01:00 CST", 1},
		{"2026-11-01T07:30:00Z", "01:30 CST", 1.5},
		{"2026-11-01T08:00:00Z", "02:00 CST", 2},
		{"2026-11-02T05:59:00Z", "23:59 CST", hm(23, 59)},
	} {
		at, err := time.Parse(time.RFC3339, tc.utc)
		if err != nil {
			t.Fatal(err)
		}
		local := at.In(chicago)
		if got := local.Format("15:04 MST"); got != tc.local {
			t.Fatalf("%s is %s in Chicago, not %s", tc.utc, got, tc.local)
		}
		if got := LocalHour(local); got != tc.want {
			t.Errorf("%s (%s): hour %v, want %v", tc.utc, tc.local, got, tc.want)
		}
	}
}
