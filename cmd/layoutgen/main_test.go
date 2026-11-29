package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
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
	f, err := blueprint.Parse("floor-0-168x59", src, worldtest.Office().Pack)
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
	today, _ := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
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

func TestLayoutgenWritesAPaneInPixels(t *testing.T) {
	// --px writes today's office at a pane in pixels, an odd height among
	// them, which --cols and --rows can't name.
	out := filepath.Join(t.TempDir(), "floor-0-137x121px.layout")
	printed, err := generate(t, out, "--floor", "0", "--px", "137x121")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	f, err := blueprint.Parse("floor-0-137x121px", src, worldtest.Office().Pack)
	if err != nil {
		t.Fatalf("the file, named by default, doesn't parse: %v", err)
	}
	v := layout.Full(137, 121)
	fl, err := f.Resolve(v, nil)
	if err != nil {
		t.Fatal(err)
	}
	built, err := layout.Build(fl)
	if err != nil {
		t.Fatal(err)
	}
	today, _ := layout.Compute(worldtest.Office().Pack, v, nil, layout.FloorSeed(0))
	if d := layout.Differences(today, built); len(d) > 0 {
		t.Errorf("the file's office differs from today's: %s: want %s, got %s", d[0].Part, d[0].Want, d[0].Got)
	}
	if !strings.Contains(printed, "pane 137x121,") || !strings.Contains(string(src), "137 by 121 pixels") {
		t.Errorf("printed %q; the file should name its pane in pixels", printed)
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
	if _, err := blueprint.Parse("small", src, worldtest.Office().Pack); err != nil {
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
		{"--px and --cols", []string{"--px", "137x121", "--cols", "137"}, out, "--px or --cols and --rows"},
		{"--px and --rows", []string{"--px", "137x121", "--rows", "61"}, out, "--px or --cols and --rows"},
		{"--px of one number", []string{"--px", "137"}, out, "--px is <w>x<h>"},
		{"--px of no number", []string{"--px", "x"}, out, "--px is <w>x<h>"},
		{"--px of 0 wide", []string{"--px", "0x121"}, out, "--px is <w>x<h>"},
		{"--px a pane today's office doesn't lay out on", []string{"--px", "30x24"}, out, "30x24"},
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

// The line layoutgen heads its file with is held to the cap and read back with
// the rest. On floor 2 at 304 by 118 cells, Write's own text is under 256 KiB
// by less than that line, which takes the file over: layoutgen refuses it and
// writes nothing, where it once wrote a file Parse refuses.
func TestLayoutgenRefusesAFileItsHeadingTakesOverTheCap(t *testing.T) {
	const name, capBytes = "floor-2-304x118", 256 << 10
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(304, 234), nil, layout.FloorSeed(2))
	if !ok {
		t.Fatal("premise: floor 2 lays out at 304x234")
	}
	text, err := blueprint.Write(name, layout.Lift(s))
	if err != nil || len(text) > capBytes || capBytes-len(text) >= 80 {
		t.Fatalf("premise: Write's own text is under the cap by less than the heading's 80-odd bytes: %d bytes, %v", len(text), err)
	}
	out := filepath.Join(t.TempDir(), name+".layout")
	if _, err := generate(t, out, "--floor", "2", "--cols", "304", "--rows", "118"); err == nil || !strings.Contains(err.Error(), "256 KiB") {
		t.Errorf("error %v, want one saying the file is over 256 KiB", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("a refused run left a file: %v", err)
	}
}
