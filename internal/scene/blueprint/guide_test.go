package blueprint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// repoRoot is the directory at or above the working one that holds go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			t.Fatal("no go.mod above the working directory")
		}
		dir = up
	}
}

// guideFiles is each fenced block of the guide whose first non-blank line starts with
// "@layout ": a complete file. A block that is a cut-down picture has no such line.
func guideFiles(text string) []string {
	var files []string
	lines := strings.Split(text, "\n")
	start := -1
	for i, l := range lines {
		switch {
		case !strings.HasPrefix(l, "```"):
		case start < 0:
			start = i + 1
		default:
			block := lines[start:i]
			start = -1
			first := slices.IndexFunc(block, func(b string) bool { return strings.TrimSpace(b) != "" })
			if first >= 0 && strings.HasPrefix(block[first], "@layout ") {
				files = append(files, strings.Join(block, "\n")+"\n")
			}
		}
	}
	return files
}

// theGuidesFiles is every complete file the guide holds (guideFiles).
func theGuidesFiles(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "LAYOUTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	return guideFiles(string(b))
}

// layoutNameOf is the name src's @layout line gives, "" where it has none.
func layoutNameOf(src string) string {
	for l := range strings.SplitSeq(src, "\n") {
		if rest, ok := strings.CutPrefix(l, "@layout "); ok {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}

// theGuidesFile is the complete file of the guide called name.
func theGuidesFile(t *testing.T, name string) string {
	t.Helper()
	for _, src := range theGuidesFiles(t) {
		if layoutNameOf(src) == name {
			return src
		}
	}
	t.Fatalf("the guide holds no file called %s", name)
	return ""
}

func TestTheGuidesExamplesAreFiles(t *testing.T) {
	files := theGuidesFiles(t)
	if len(files) == 0 {
		t.Fatal("the guide holds no complete file")
	}
	for _, src := range files {
		name := layoutNameOf(src)
		t.Run(name, func(t *testing.T) {
			f, err := Parse(name, []byte(src), worldtest.Office().Pack)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			pane := paneOf(worldtest.Office().Pack.Room(), f.MinSize())
			fl, err := f.Resolve(layout.Full(pane.W, pane.H), nil)
			if err != nil {
				t.Fatalf("Resolve at %dx%d: %v", pane.W, pane.H, err)
			}
			if _, err := layout.Build(fl); err != nil {
				t.Fatalf("Build at %dx%d: %v", pane.W, pane.H, err)
			}
		})
	}
}
