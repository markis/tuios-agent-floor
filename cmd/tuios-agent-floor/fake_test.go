package main

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/panics"
	"tuios-agent-floor/internal/tuios"
)

// fakeLive stands in for a tuios.Source: a test says who is in the office and what is wrong, and
// the scene it gives is of those, seated floor by floor on the desks it was last told of. Nothing
// of it reaches a socket.
type fakeLive struct {
	mu      sync.Mutex
	names   []string
	tokens  map[string]uint64
	caps    [agent.MaxFloors]int
	scene   *agent.Scene
	warning string
	told    [][agent.MaxFloors]int
	went    []agent.ID

	failed chan error
	done   chan struct{}
}

// startFake is a fakeLive of cfg's desks that is done once ctx ends, as a source is.
func startFake(ctx context.Context, cfg *tuios.Config) *fakeLive {
	f := &fakeLive{caps: cfg.Caps, tokens: map[string]uint64{}, failed: make(chan error, 1), done: make(chan struct{})}
	f.scene = f.build()
	go func() {
		<-ctx.Done()
		close(f.done)
	}()
	return f
}

// quietly is a start that has nobody in the office and nothing to say.
func quietly(ctx context.Context, cfg *tuios.Config) live { return startFake(ctx, cfg) }

// build is the scene of the agents there are, seated as the desks are. The caller holds mu.
func (f *fakeLive) build() *agent.Scene {
	s := agent.NewScene(&f.caps)
	floor, index := 0, 0
	for _, name := range f.names {
		for floor < agent.MaxFloors && index >= f.caps[floor] {
			floor, index = floor+1, 0
		}
		id := agent.FromParts("claude-code", name)
		slot := &agent.Slot{
			ID: id, Source: "claude-code", Cwd: "/repo/app", Label: agent.Label{Text: "cc·app", Provenance: agent.ProvCwdDerived},
			State: agent.IdleActivity(), TokensUsed: f.tokens[name],
		}
		if floor < agent.MaxFloors {
			slot.Desk = &agent.FloorDesk{Floor: floor, Index: index}
			index++
		}
		s.Agents[id] = slot
	}
	return s
}

// arrive has n agents in the office, named by their number: those it had are replaced.
func (f *fakeLive) arrive(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.names = f.names[:0]
	for i := range n {
		f.names = append(f.names, fmt.Sprintf("00000000-0000-0000-0000-%012d", i))
	}
	f.scene = f.build()
}

// spend has the agent called name, who is there, have used tokens.
func (f *fakeLive) spend(name string, tokens uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tokens[name] = tokens
	f.scene = f.build()
}

// warn sets the warning, "" for none.
func (f *fakeLive) warn(text string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.warning = text
}

// crash ends with a panic in a goroutine of its own, as a source's guard tells of one.
func (f *fakeLive) crash() {
	panics.Run(func() error { throwText(marker); return nil }, func(err error) { f.failed <- err })
}

// unreadable is a source whose scene the office panics on as it paints a frame: it is read
// through scene, which is nil.
type unreadable struct {
	*fakeLive

	scene **agent.Scene
}

func (u unreadable) Scene() *agent.Scene { return *u.scene }

func (f *fakeLive) Scene() *agent.Scene {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.scene
}

func (f *fakeLive) Warning() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.warning
}

func (f *fakeLive) SetCapacities(caps *[agent.MaxFloors]int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.told = append(f.told, *caps)
	f.caps = *caps
	f.scene = f.build()
}

// desks is the desks it was last told of, or started with.
func (f *fakeLive) desks() [agent.MaxFloors]int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.caps
}

// timesTold is how often it was told of the desks.
func (f *fakeLive) timesTold() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.told)
}

// Go notes the agent it is asked to go to.
func (f *fakeLive) Go(id agent.ID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.went = append(f.went, id)
}

func (f *fakeLive) Failed() <-chan error { return f.failed }

func (f *fakeLive) Done() <-chan struct{} { return f.done }

// goneTo is the agents it was asked to go to, in order.
func (f *fakeLive) goneTo() []agent.ID {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.went)
}
