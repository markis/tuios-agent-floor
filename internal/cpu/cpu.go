// Package cpu reads the machine's CPU through gopsutil and samples it into a busy.Recorder.
// gopsutil's cpu package reads /proc/stat as it is initialized: link this package only where the
// CPU is to be sampled.
package cpu

import (
	"context"
	"fmt"

	pscpu "github.com/shirou/gopsutil/v4/cpu"
)

// Reader reads the CPU's counters: one row for the whole machine.
type Reader func(ctx context.Context) ([]pscpu.TimesStat, error)

// Times is the Reader of the machine's CPU.
func Times(ctx context.Context) ([]pscpu.TimesStat, error) {
	rows, err := pscpu.TimesWithContext(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("reading the CPU times: %w", err)
	}
	return rows, nil
}

// Busy is the share of the CPU that was in use between two reads, 0..1; false where no time went
// by. The total is every counter but Guest and GuestNice, which Linux counts in User and Nice
// already; the busy time is the total less Idle and Iowait.
//
//nolint:gocritic // two rows by value is the signature the callers and tests are written to
func Busy(prev, cur pscpu.TimesStat) (float32, bool) {
	total := sum(&cur) - sum(&prev)
	if total <= 0 {
		return 0, false
	}
	busy := total - (cur.Idle - prev.Idle) - (cur.Iowait - prev.Iowait)
	return float32(min(max(busy/total, 0), 1)), true
}

// sum is every counter of t that is its own: all but Guest and GuestNice.
func sum(t *pscpu.TimesStat) float64 {
	return t.User + t.System + t.Nice + t.Iowait + t.Irq + t.Softirq + t.Steal + t.Idle
}
