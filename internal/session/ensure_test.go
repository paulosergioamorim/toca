package session

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/paulosergioamorim/toca/internal/tmux"
)

// isolateTmux points tmux at a private server that ignores the user's config,
// so tests never touch real sessions or trigger tmux-continuum.
func isolateTmux(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux not installed")
	}
	home := t.TempDir()
	socketDir, err := os.MkdirTemp("", "toca") // short: socket paths are limited
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("TMUX_TMPDIR", socketDir)
	t.Setenv("TMUX", "")
	os.Unsetenv("TMUX")
	t.Cleanup(func() {
		exec.Command("tmux", "kill-server").Run()
		os.RemoveAll(socketDir)
	})
	return home
}

func TestEnsure(t *testing.T) {
	home := isolateTmux(t)

	if sessions, err := tmux.List(); err != nil || len(sessions) != 0 {
		t.Fatalf("without a server: got %v, %v", sessions, err)
	}

	ids := map[string]string{}
	for _, name := range []string{"programs/api", "work/api", "ação #{pid}", "x#(touch pwned)"} {
		dir := filepath.Join(home, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		id, err := Ensure(dir)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Ensure(dir)
		if err != nil || again != id {
			t.Errorf("%s: reopened as %q, %v; want %q", name, again, err, id)
		}
		ids[id] = dir
	}

	sessions, err := tmux.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != len(ids) {
		t.Errorf("got %d sessions, want %d", len(sessions), len(ids))
	}
	for _, s := range sessions {
		if s.Dir != ids[s.ID] || s.Path != ids[s.ID] {
			t.Errorf("%s: dir %q, path %q, want %q", s.Name, s.Dir, s.Path, ids[s.ID])
		}
	}
}
