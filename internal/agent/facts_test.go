package agent

import (
	"testing"
	"time"
)

func TestSubagentsCompareTimesAsInstants(t *testing.T) {
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	zone := time.FixedZone("x", 3600)
	a := Subagent{ID: "a", StartedAt: at}
	b := Subagent{ID: "a", StartedAt: at.In(zone)}
	if !a.Equal(&b) {
		t.Error("one instant in two zones must be Equal")
	}
	end := at.Add(time.Minute)
	c := Subagent{ID: "a", StartedAt: at, EndedAt: &end}
	if a.Equal(&c) || c.Equal(&a) {
		t.Error("a nil EndedAt against a set one must differ")
	}
	endZone := end.In(zone)
	d := Subagent{ID: "a", StartedAt: at, EndedAt: &endZone}
	if !c.Equal(&d) {
		t.Error("EndedAt compares as an instant")
	}
	cl := c.Clone()
	if cl.EndedAt == c.EndedAt || !cl.Equal(&c) {
		t.Error("Clone's EndedAt must be another pointer with the same instant")
	}
}

func TestAContextUseFollowsItsPercent(t *testing.T) {
	zero, a, b := 0, 61, 61
	if (ContextUse{}).Equal(ContextUse{Percent: &zero}) {
		t.Error("an unstated percent differs from a stated 0")
	}
	if !(ContextUse{Percent: &a}).Equal(ContextUse{Percent: &b}) {
		t.Error("two 61s at different addresses are Equal")
	}
	c := ContextUse{Tokens: 1, Percent: &a}
	if cl := c.Clone(); cl.Percent == c.Percent || !cl.Equal(c) {
		t.Error("Clone's Percent must be another pointer")
	}
}
