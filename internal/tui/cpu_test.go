package tui

import (
	"testing"
	"time"

	"tuios-office/internal/busy"
)

func TestPaintAsksForTheCPUOnceAFrame(t *testing.T) {
	calls := 0
	o := liveOffice(t, Live{CPU: func() []busy.Slice { calls++; return nil }})
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	for range 3 {
		o.Paint(140, 43, now)
	}
	if calls != 3 {
		t.Errorf("the CPU was asked for %d times in three frames", calls)
	}
	if f := liveOffice(t, Live{}).Paint(140, 43, now); !f.OK {
		t.Error("an office with no CPU does not paint")
	}
}
