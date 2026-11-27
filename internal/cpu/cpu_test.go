package cpu

import (
	"testing"

	pscpu "github.com/shirou/gopsutil/v4/cpu"
)

func TestBusyIsTheShareNeitherIdleNorIowait(t *testing.T) {
	prev := pscpu.TimesStat{User: 10, System: 5, Idle: 80, Iowait: 5}
	cur := pscpu.TimesStat{User: 40, System: 15, Idle: 120, Iowait: 15, Irq: 5, Softirq: 3, Steal: 2}
	if got, ok := Busy(prev, cur); !ok || got != 0.5 {
		t.Errorf("Busy = %v, %v; want 0.5, true", got, ok)
	}
}

func TestGuestTimeIsCountedOnce(t *testing.T) {
	prev := pscpu.TimesStat{Idle: 100}
	cur := pscpu.TimesStat{User: 50, Guest: 50, Idle: 150}
	if got, ok := Busy(prev, cur); !ok || got != 0.5 {
		t.Errorf("Busy = %v, %v; want 0.5, true", got, ok)
	}
}

func TestNoTimeIsNoShare(t *testing.T) {
	row := pscpu.TimesStat{User: 10, Idle: 100}
	if _, ok := Busy(row, row); ok {
		t.Error("the same row twice has a share")
	}
	if _, ok := Busy(row, pscpu.TimesStat{User: 5, Idle: 100}); ok {
		t.Error("a total that fell has a share")
	}
}

func TestAShareIsHeldToOne(t *testing.T) {
	prev := pscpu.TimesStat{User: 10, Idle: 100}
	cur := pscpu.TimesStat{User: 20, Idle: 99}
	if got, ok := Busy(prev, cur); !ok || got != 1 {
		t.Errorf("Busy = %v, %v; want 1, true", got, ok)
	}
}
