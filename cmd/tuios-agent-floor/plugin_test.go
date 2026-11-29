package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

// manifest holds the keys of tuios's PLUGINS.md that this plugin uses.
type manifest struct {
	API         int      `toml:"api"`
	ID          string   `toml:"id"`
	Name        string   `toml:"name"`
	Version     string   `toml:"version"`
	Description string   `toml:"description"`
	MinTuios    string   `toml:"min_tuios"`
	Platforms   []string `toml:"platforms"`
	Permissions struct {
		Grants []string `toml:"grants"`
	} `toml:"permissions"`
	Build []struct {
		Command []string `toml:"command"`
	} `toml:"build"`
	Process []process `toml:"process"`
	Cell    []struct {
		ID   string `toml:"id"`
		Side string `toml:"side"`
	} `toml:"cell"`
}

type process struct {
	ID        string   `toml:"id"`
	Run       string   `toml:"run"`
	Title     string   `toml:"title"`
	Placement string   `toml:"placement"`
	Command   []string `toml:"command"`
}

func TestTheManifestIsWhatTuiosReads(t *testing.T) {
	var m manifest
	md, err := toml.DecodeFile("../../tuios-plugin.toml", &m)
	if err != nil {
		t.Fatal(err)
	}
	if u := md.Undecoded(); len(u) > 0 {
		t.Errorf("keys tuios does not know: %v", u)
	}
	if m.API != 1 || m.ID != pluginID || m.Version != "0.2.0" || m.MinTuios != "0.13.3" {
		t.Errorf("api %d id %q version %q min_tuios %q", m.API, m.ID, m.Version, m.MinTuios)
	}
	if !slices.Equal(m.Platforms, []string{"linux", "macos"}) {
		t.Errorf("platforms = %v", m.Platforms)
	}
	for _, g := range []string{"admin", "ui"} {
		if !slices.Contains(m.Permissions.Grants, g) {
			t.Errorf("grants %v lack %s", m.Permissions.Grants, g)
		}
	}
	checkProcesses(t, m.Process)
	if len(m.Cell) != 1 || m.Cell[0].ID != dockCell || m.Cell[0].Side != "right" {
		t.Errorf("cells = %+v", m.Cell)
	}
}

// checkProcesses wants the pane, the open action and one startup process, and no other.
func checkProcesses(t *testing.T, procs []process) {
	t.Helper()
	startups := 0
	for _, p := range procs {
		switch {
		case p.ID == paneEntry:
			if p.Run != "pane" || p.Placement != "split" || !slices.Equal(p.Command, []string{"./bin/tuios-agent-floor"}) {
				t.Errorf("process %s = %+v", p.ID, p)
			}
		case p.ID == openAction:
			if p.Run != "action" || !slices.Equal(p.Command, []string{"./bin/tuios-agent-floor", "--open"}) {
				t.Errorf("process %s = %+v", p.ID, p)
			}
		case p.Run == "startup":
			startups++
			if !slices.Equal(p.Command, []string{"./bin/tuios-agent-floor", "--dock"}) {
				t.Errorf("startup process = %+v", p)
			}
		default:
			t.Errorf("unexpected process %+v", p)
		}
	}
	if startups != 1 || len(procs) != 3 {
		t.Errorf("%d startup processes in %d, want 1 in 3", startups, len(procs))
	}
}

func TestTuiosLoadsTheManifest(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	bin, err := exec.LookPath("tuios")
	if err != nil {
		t.Skip("tuios is not on PATH")
	}
	body, err := os.ReadFile("../../tuios-plugin.toml")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	plugin := filepath.Join(dir, "plugin")
	if err := os.MkdirAll(filepath.Join(plugin, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plugin, "tuios-plugin.toml"), body, 0o600); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(plugin, "bin", "tuios-agent-floor")
	if err := os.WriteFile(program, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(program, 0o755); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(dir, "home")
	env := make([]string, 0, 6)
	env = append(env, "PATH="+os.Getenv("PATH"), "HOME="+home)
	for _, k := range []string{"CONFIG", "DATA", "STATE", "CACHE"} {
		env = append(env, "XDG_"+k+"_HOME="+filepath.Join(dir, strings.ToLower(k)))
	}
	cmd := exec.CommandContext(t.Context(), bin, "plugins", "check", plugin)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("tuios plugins check: %v\n%s", err, out)
	}
}
