package tuios_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"tuios-agent-floor/internal/tuios"
	"tuios-agent-floor/internal/tuios/tuiostest"
)

func TestSetCellSendsThePluginCellVerb(t *testing.T) {
	d := tuiostest.Start(t)
	d.Handle("plugin-cell", func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	if err := tuios.SetCell(context.Background(), d.Path(), "office", "office ●1 ◐0", "open"); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range d.Requests() {
		if r.Verb == "plugin-cell" {
			got = append(got, string(r.Params))
		}
	}
	want := `{"action":"open","id":"office","text":"office ●1 ◐0"}`
	if len(got) != 1 || got[0] != want {
		t.Errorf("plugin-cell requests = %q, want [%s]", got, want)
	}

	d.Handle("plugin-cell", func(json.RawMessage) (any, *tuios.Error) {
		return nil, &tuios.Error{Code: "forbidden", Message: "not a plugin"}
	})
	err := tuios.SetCell(context.Background(), d.Path(), "office", "x", "open")
	if reply, ok := errors.AsType[*tuios.Error](err); !ok || reply.Code != "forbidden" {
		t.Errorf("a refusal came back as %v, want the *Error forbidden", err)
	}
}

func TestClearCellSendsTheClear(t *testing.T) {
	d := tuiostest.Start(t)
	d.Handle("plugin-cell", func(json.RawMessage) (any, *tuios.Error) { return map[string]any{}, nil })
	if err := tuios.ClearCell(context.Background(), d.Path(), "office"); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range d.Requests() {
		if r.Verb == "plugin-cell" {
			got = append(got, string(r.Params))
		}
	}
	if want := `{"clear":true,"id":"office"}`; len(got) != 1 || got[0] != want {
		t.Errorf("plugin-cell requests = %q, want [%s]", got, want)
	}
}
