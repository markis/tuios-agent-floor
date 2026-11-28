package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tuios-office/internal/scene/blueprint"
	"tuios-office/internal/scene/layout"
)

// generate runs layoutgen with args and the output path out, and gives what it
// printed.
func generate(t *testing.T, out string, args ...string) (string, error) {
	t.Helper()
	var stdout strings.Builder
	err := run(append(args, out), &stdout)
	return stdout.String(), err
}

func TestLayoutgenWritesTodaysOffice(t *testing.T) {
	out := filepath.Join(t.TempDir(), "floor-0-168x59.layout")
	printed, err := generate(t, out, "--floor", "0", "--cols", "168", "--rows", "59")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	f, err := blueprint.Parse("floor-0-168x59", string(src))
	if err != nil {
		t.Fatalf("the file doesn't parse: %v", err)
	}
	v := layout.Full(168, 116)
	fl, err := f.Resolve(v, nil)
	if err != nil {
		t.Fatal(err)
	}
	built, err := layout.Build(fl)
	if err != nil {
		t.Fatal(err)
	}
	today, _ := layout.Compute(v, nil, layout.FloorSeed(0))
	if d := layout.Differences(today, built); len(d) > 0 {
		t.Errorf("the file's office differs from today's: %s: want %s, got %s", d[0].Part, d[0].Want, d[0].Got)
	}
	lines := strings.Count(string(src), "\n")
	want := fmt.Sprintf("pane 168x116, %d desks, %d lines", len(today.HomeDesks), lines)
	if !strings.Contains(printed, want) || strings.Count(printed, "\n") != 1 {
		t.Errorf("printed %q, want one line holding %q", printed, want)
	}
	if !strings.Contains(string(src), "floor 0") {
		t.Error("the file doesn't name its floor")
	}
}

func TestLayoutgenTakesAName(t *testing.T) {
	out := filepath.Join(t.TempDir(), "small.layout")
	if _, err := generate(t, out, "--floor", "3", "--cols", "100", "--rows", "40", "--name", "small"); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := blueprint.Parse("small", string(src)); err != nil {
		t.Errorf("the file isn't called small: %v", err)
	}
}

func TestLayoutgenRefusesWhatItCannotWrite(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out.layout")
	for _, c := range []struct {
		name string
		args []string
		out  string
		want string
	}{
		{"a floor past 9", []string{"--floor", "10"}, out, "floor"},
		{"a floor below 0", []string{"--floor", "-1"}, out, "floor"},
		{"a pane today's office doesn't lay out on", []string{"--cols", "30", "--rows", "12"}, out, "30x12"},
		{"a name no layout has", []string{"--name", "Floor Zero"}, out, "Floor Zero"},
		{"a path it can't write", nil, filepath.Join(dir, "missing", "out.layout"), "missing"},
		{"no path", nil, "", "usage"},
		{"an unknown flag", []string{"--floors", "2"}, out, "usage"},
	} {
		args := c.args
		if c.out != "" {
			args = append(args, c.out)
		}
		var stdout strings.Builder
		err := run(args, &stdout)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one naming %q", c.name, err, c.want)
		}
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("a refused run left a file: %v", err)
	}
}
