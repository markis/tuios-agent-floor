package tuios_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"tuios-agent-floor/internal/tuios"
	"tuios-agent-floor/internal/tuios/tuiostest"
)

func ctxT(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func dialT(t *testing.T, d *tuiostest.Daemon) *tuios.Client {
	t.Helper()
	c, err := tuios.Dial(ctxT(t), d.Path())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestCallReturnsTheResult(t *testing.T) {
	d := tuiostest.Start(t)
	d.Handle("list-agents", func(json.RawMessage) (any, *tuios.Error) {
		return json.RawMessage(`{"agents":[{"session":"s","window_id":"w","state":"working"}]}`), nil
	})
	c := dialT(t, d)

	var out struct{ Agents []tuios.AgentRow }
	if err := c.Call(ctxT(t), "list-agents", map[string]any{"all_sessions": true}, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Agents) != 1 || out.Agents[0].Session != "s" || out.Agents[0].WindowID != "w" || out.Agents[0].State != "working" {
		t.Fatalf("agents = %+v", out.Agents)
	}
	reqs := d.Requests()
	if len(reqs) != 1 || reqs[0].Verb != "list-agents" || string(reqs[0].Params) != `{"all_sessions":true}` {
		t.Fatalf("requests = %+v", reqs)
	}
}

func TestCallOmitsNilParams(t *testing.T) {
	d := tuiostest.Start(t)
	d.Handle("ping", func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	c := dialT(t, d)
	if err := c.Call(ctxT(t), "ping", nil, nil); err != nil {
		t.Fatal(err)
	}
	if p := d.Requests()[0].Params; len(p) != 0 {
		t.Fatalf("params = %s, want none", p)
	}
}

func TestCallReturnsTheDaemonsError(t *testing.T) {
	d := tuiostest.Start(t)
	d.Handle("kill", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "permission_denied", Message: "no"}
	})
	c := dialT(t, d)
	err := c.Call(ctxT(t), "kill", nil, nil)
	var te *tuios.Error
	if !errors.As(err, &te) || te.Code != "permission_denied" || te.Message != "no" {
		t.Fatalf("err = %v", err)
	}
	if te.Error() != "permission_denied: no" {
		t.Fatalf("Error() = %q", te.Error())
	}
}

func TestCallsAreAnsweredInOrder(t *testing.T) {
	d := tuiostest.Start(t)
	d.Handle("echo", func(p json.RawMessage) (any, *tuios.Error) {
		var in struct {
			N int `json:"n"`
		}
		_ = json.Unmarshal(p, &in)
		return map[string]int{"n": in.N}, nil
	})
	c := dialT(t, d)

	var wg sync.WaitGroup
	errs := make(chan string, 20)
	for g := range 4 {
		wg.Go(func() {
			for i := range 5 {
				n := g*100 + i
				var out struct {
					N int `json:"n"`
				}
				if err := c.Call(ctxT(t), "echo", map[string]int{"n": n}, &out); err != nil {
					errs <- err.Error()
				} else if out.N != n {
					errs <- "wrong answer"
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
	if got := len(d.Requests()); got != 20 {
		t.Fatalf("requests = %d, want 20", got)
	}
}

func TestALineOverTheCapIsAnError(t *testing.T) {
	d := tuiostest.Start(t)
	big := strings.Repeat("a", 13<<20)
	d.Handle("big", func(json.RawMessage) (any, *tuios.Error) { return map[string]string{"s": big}, nil })
	c := dialT(t, d)
	var out map[string]string
	if err := c.Call(ctxT(t), "big", nil, &out); err == nil {
		t.Fatal("want an error for a line over the cap")
	}
}

func TestCallHonoursItsContext(t *testing.T) {
	d := tuiostest.Start(t)
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	d.Handle("slow", func(json.RawMessage) (any, *tuios.Error) { <-block; return nil, nil })
	c := dialT(t, d)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := c.Call(ctx, "slow", nil, nil); err == nil {
		t.Fatal("want a timeout")
	}
}

func TestCallAfterATimeoutFailsFastAndNeverGetsTheLateReply(t *testing.T) {
	d := tuiostest.Start(t)
	release := make(chan struct{})
	d.Handle("slow", func(json.RawMessage) (any, *tuios.Error) {
		<-release
		return map[string]string{"who": "late"}, nil
	})
	d.Handle("fast", func(json.RawMessage) (any, *tuios.Error) { return map[string]string{"who": "fast"}, nil })
	c := dialT(t, d)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := c.Call(ctx, "slow", nil, nil); err == nil {
		t.Fatal("want a timeout")
	}
	close(release) // the late reply is now on its way
	time.Sleep(50 * time.Millisecond)

	var out map[string]string
	start := time.Now()
	if err := c.Call(ctxT(t), "fast", nil, &out); err == nil {
		t.Fatalf("want an error, got result %v", out)
	}
	if time.Since(start) > time.Second {
		t.Fatal("the call did not fail fast")
	}
	if out != nil {
		t.Fatalf("result = %v, want none", out)
	}
}

func TestAResponseWithAnotherIDIsAnErrorAndBreaksTheClient(t *testing.T) {
	d := tuiostest.Start(t)
	d.SetResponseID(99)
	d.Handle("a", func(json.RawMessage) (any, *tuios.Error) { return map[string]string{}, nil })
	c := dialT(t, d)
	if err := c.Call(ctxT(t), "a", nil, nil); err == nil {
		t.Fatal("want an id mismatch error")
	}
	n := len(d.Requests())
	if err := c.Call(ctxT(t), "a", nil, nil); err == nil {
		t.Fatal("want the broken client to fail")
	}
	if got := len(d.Requests()); got != n {
		t.Fatalf("the broken client sent another request (%d -> %d)", n, got)
	}
}

func TestCallAfterAnOversizeLineFailsFast(t *testing.T) {
	d := tuiostest.Start(t)
	big := strings.Repeat("a", 13<<20)
	d.Handle("big", func(json.RawMessage) (any, *tuios.Error) { return map[string]string{"s": big}, nil })
	d.Handle("small", func(json.RawMessage) (any, *tuios.Error) { return map[string]string{}, nil })
	c := dialT(t, d)
	if err := c.Call(ctxT(t), "big", nil, nil); err == nil {
		t.Fatal("want an error for a line over the cap")
	}
	n := len(d.Requests())
	if err := c.Call(ctxT(t), "small", nil, nil); err == nil {
		t.Fatal("want the broken client to fail")
	}
	if got := len(d.Requests()); got != n {
		t.Fatalf("the broken client sent another request (%d -> %d)", n, got)
	}
}

func TestDialHostSpeaksToTheOtherMachine(t *testing.T) {
	d := tuiostest.Start(t)
	d.HandleOn("buildbox", "session-info", func(json.RawMessage) (any, *tuios.Error) {
		return map[string]any{"name": "api"}, nil
	})
	c, err := tuios.DialHost(ctxT(t), d.Path(), "buildbox")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	var out struct{ Name string }
	if err := c.Call(ctxT(t), "session-info", nil, &out); err != nil {
		t.Fatal(err)
	}
	if out.Name != "api" {
		t.Errorf("name = %q, want api", out.Name)
	}
	reqs := d.Requests()
	if len(reqs) != 2 {
		t.Fatalf("%d requests, want 2: %v", len(reqs), reqs)
	}
	if r := reqs[0]; r.Verb != "open-host-connection" || string(r.Params) != `{"host":"buildbox"}` || r.Host != "" {
		t.Errorf("request 0 = %+v", r)
	}
	if r := reqs[1]; r.Verb != "session-info" || r.Host != "buildbox" {
		t.Errorf("request 1 = %+v", r)
	}
}

func TestDialHostToAMachineThatIsDownFails(t *testing.T) {
	d := tuiostest.Start(t)
	c, err := tuios.DialHost(ctxT(t), d.Path(), "buildbox")
	if err == nil {
		_ = c.Close()
		t.Fatal("DialHost to a machine that is down succeeded")
	}
	reply, ok := errors.AsType[*tuios.Error](err)
	if !ok || reply.Code != "host_unreachable" {
		t.Errorf("err = %v, want *Error host_unreachable", err)
	}
}
