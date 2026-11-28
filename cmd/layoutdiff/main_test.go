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
	for _, want := range []string{"office-standard", "office-dense", "floors 0", "How it was measured", "short form"} {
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
	if err != nil || !strings.Contains(string(text), "office-standard") {
		t.Errorf("the file holds %q, err %v", text, err)
	}
	if strings.Contains(out.String(), "office-standard") {
		t.Errorf("the report was printed as well as written:\n%s", out.String())
	}
}

func TestItRefusesAStrayArgument(t *testing.T) {
	if err := run([]string{"stray"}, &bytes.Buffer{}); err == nil {
		t.Error("a stray argument was accepted")
	}
}

func TestItLeavesOpenFloorOutOfTheDocument(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "open-floor") {
		t.Errorf("the report measures open-floor, a different office by design:\n%s", out.String())
	}
}

// What a person wrote under the marker survives the numbers being written again.
func TestItKeepsWhatIsWrittenUnderTheMarker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "differences.md")
	if err := os.WriteFile(path, []byte("old numbers\n"+handWritten+"\n\nMy prose.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--out", path}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(text)
	if strings.Contains(got, "old numbers") || !strings.Contains(got, "office-standard") {
		t.Errorf("the numbers were not written again:\n%s", got)
	}
	if !strings.HasSuffix(got, handWritten+"\n\nMy prose.\n") || strings.Count(got, handWritten) != 1 {
		t.Errorf("the prose under the marker was not kept once, as it was:\n%s", got[max(0, len(got)-200):])
	}
}
