package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestItPrintsTheReportWithoutOut(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"open-floor", "floors 0", "How it was measured", "short form"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestItWritesTheReportToOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "differences.md")
	var out bytes.Buffer
	if err := run([]string{"--out", path}, &out); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(text), "open-floor") {
		t.Errorf("the file holds %q, err %v", text, err)
	}
	if strings.Contains(out.String(), "open-floor") {
		t.Errorf("the report was printed as well as written:\n%s", out.String())
	}
}

func TestItRefusesAStrayArgument(t *testing.T) {
	if err := run([]string{"stray"}, &bytes.Buffer{}); err == nil {
		t.Error("a stray argument was accepted")
	}
}
