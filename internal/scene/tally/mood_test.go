package tally

import "testing"

func TestMoodIsAlertOverRunningOverCalmOverEmpty(t *testing.T) {
	for _, tc := range []struct {
		counts Counts
		want   Mood
	}{
		{counts(3, 2, 5), Mood{MoodAlert, 2}},
		{counts(3, 0, 5), Mood{MoodRunning, 3}},
		{counts(0, 0, 5), Mood{MoodCalm, 0}},
		{counts(0, 0, 0), Mood{MoodEmpty, 0}},
		{counts(0, 1, 0), Mood{MoodAlert, 1}},
		{counts(1, 0, 0), Mood{MoodRunning, 1}},
		// A walkout isn't the mood.
		{Counts{Exiting: 2, Total: 2}, Mood{MoodEmpty, 0}},
		{Counts{Idle: 1, Exiting: 2, Total: 3}, Mood{MoodCalm, 0}},
		{Counts{Running: 4, Exiting: 2, Total: 6}, Mood{MoodRunning, 4}},
	} {
		if got := MoodOf(tc.counts); got != tc.want {
			t.Errorf("%+v: %+v, want %+v", tc.counts, got, tc.want)
		}
	}
	if (Mood{}).Kind != MoodEmpty {
		t.Error("the zero Mood is not an empty office's")
	}
}
