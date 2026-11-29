package tuios_test

import (
	"encoding/json"
	"testing"
	"time"

	"tuios-agent-floor/internal/tuios"
	"tuios-agent-floor/internal/tuios/tuiostest"
)

func TestSubscribeDeliversEventsInOrder(t *testing.T) {
	d := tuiostest.Start(t)
	s, live, err := tuios.Subscribe(ctxT(t), d.Path(), []string{"agent-state", "agent-activity"}, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if live != (tuios.Live{Seq: 7, BootID: "b1"}) {
		t.Fatalf("live = %+v", live)
	}

	d.Emit(map[string]any{"seq": 8, "type": "agent-state", "session": "work", "window": "w1", "state": "working", "boot_id": "b1"})
	d.Emit(map[string]any{
		"seq": 9, "type": "agent-activity", "session": "work", "window": "w1", "boot_id": "b1",
		"entry": map[string]any{"seq": 3, "at": 100, "kind": "tool", "tool": "Bash", "target": "go test"},
	})
	d.Emit(map[string]any{"type": "gap", "dropped": 12, "reason": "overflow", "boot_id": "b1"})

	first, err := s.Next()
	if err != nil {
		t.Fatal(err)
	}
	wantFirst := tuios.Event{Seq: 8, Type: "agent-state", Session: "work", Window: "w1", State: "working", BootID: "b1"}
	if first != wantFirst {
		t.Fatalf("first = %+v", first)
	}
	second, err := s.Next()
	if err != nil {
		t.Fatal(err)
	}
	wantEntry := tuios.Entry{Seq: 3, At: 100, Kind: "tool", Tool: "Bash", Target: "go test"}
	if second.Seq != 9 || second.Entry == nil || *second.Entry != wantEntry {
		t.Fatalf("second = %+v", second)
	}
	third, err := s.Next()
	if err != nil {
		t.Fatal(err)
	}
	if third.Type != "gap" || third.Seq != 0 || third.Reason != "overflow" {
		t.Fatalf("third = %+v", third)
	}
}

func TestSubscribeSendsTheTypesAndNoSession(t *testing.T) {
	d := tuiostest.Start(t)
	s, _, err := tuios.Subscribe(ctxT(t), d.Path(), []string{"agent-state", "agent-activity"}, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	var p struct {
		Types   []string `json:"types"`
		Session *string  `json:"session"`
	}
	if err := json.Unmarshal(d.Requests()[0].Params, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Types) != 2 || p.Session != nil {
		t.Fatalf("params = %s", d.Requests()[0].Params)
	}
}

func TestSubscribeSendsTheSession(t *testing.T) {
	d := tuiostest.Start(t)
	s, _, err := tuios.Subscribe(ctxT(t), d.Path(), []string{"agent-state"}, "work")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	reqs := d.Requests()
	if len(reqs) != 1 || reqs[0].Verb != "subscribe" {
		t.Fatalf("requests = %+v", reqs)
	}
	var p struct {
		Session string `json:"session"`
	}
	_ = json.Unmarshal(reqs[0].Params, &p)
	if p.Session != "work" {
		t.Fatalf("params = %s", reqs[0].Params)
	}
}

func TestSubscribeReturnsTheDaemonsError(t *testing.T) {
	d := tuiostest.Start(t)
	d.Handle("subscribe", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "invalid_params", Message: "bad"}
	})
	if _, _, err := tuios.Subscribe(ctxT(t), d.Path(), nil, ""); err == nil {
		t.Fatal("want an error")
	}
}

func TestStreamEndsWhenTheDaemonGoes(t *testing.T) {
	d := tuiostest.Start(t)
	s, _, err := tuios.Subscribe(ctxT(t), d.Path(), []string{"agent-state"}, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	d.Drop()
	done := make(chan error, 1)
	go func() { _, err := s.Next(); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Next returned no error")
		}
	case <-time.After(time.Second):
		t.Fatal("Next did not return within 1s")
	}
}
