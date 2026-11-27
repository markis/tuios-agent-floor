package main

import (
	"context"
	"io"
	"testing"
	"time"

	"tuios-office/internal/busy"
	"tuios-office/internal/tuios"
)

func TestTheSamplerRunsWithTheOfficeAndEndsWithIt(t *testing.T) {
	h := newHouse(t)
	ownLogs(t)
	term := &mockTerminal{cols: 140, rows: 43, notes: &notes{}, opened: make(chan *mockScreen, 1)}
	sampled := make(chan context.Context, 1)
	over := make(chan struct{})
	of := &office{
		term: term, pack: bundled, now: noonish(),
		start: func(ctx context.Context, cfg *tuios.Config) live { return startFake(ctx, cfg) },
		sample: func(ctx context.Context) (func() []busy.Slice, <-chan struct{}) {
			sampled <- ctx
			go func() { <-ctx.Done(); close(over) }()
			return func() []busy.Slice { return nil }, over
		},
	}
	getenv := h.getenv()
	o := options0(t, getenv, "--motion", "still")
	ended := make(chan error, 1)
	go func() { ended <- run(o, getenv, io.Discard, of) }()
	var scr *mockScreen
	select {
	case scr = <-term.opened:
	case <-time.After(patience):
		t.Fatal("it does not open")
	}
	var ctx context.Context
	select {
	case ctx = <-sampled:
	case <-time.After(patience):
		t.Fatal("no sampler is started")
	}
	if ctx.Err() != nil {
		t.Fatal("the sampler is over while the office runs")
	}
	scr.mt.SendRaw([]byte("q"))
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(patience):
		t.Fatal("it does not end")
	}
	if ctx.Err() == nil {
		t.Error("the sampler's context outlives the office")
	}
	select {
	case <-over:
	default:
		t.Error("the sampler is not over")
	}
}
