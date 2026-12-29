package session

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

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
	t.Setenv("SHELL", "/bin/sh") // zsh asks to be configured in an empty home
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
		id, err := Ensure(dir, noWindows)
		if err != nil {
			t.Fatal(err)
		}
		again, err := Ensure(dir, noWindows)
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

func noWindows() []tmux.Window { return nil }

func TestEnsureWindows(t *testing.T) {
	home := isolateTmux(t)
	dir := filepath.Join(home, "x#(touch pwned)")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	calls := 0
	windows := func() []tmux.Window {
		calls++
		return []tmux.Window{
			{Name: "a#{pid}", Run: "pwd > first"},
			{Name: "b#{pid}", Run: "echo '#{pid}; $HOME' > second"},
			{Name: "shell"},
		}
	}
	id, err := Ensure(dir, windows)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Ensure(dir, windows); err != nil || calls != 1 {
		t.Errorf("reopening: %v, windows used %d times, want 1", err, calls)
	}

	out, err := exec.Command("tmux", "list-windows", "-t", id, "-F", "#{window_active} #{window_name}").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(out), "1 a#{pid}\n0 b#{pid}\n0 shell\n"; got != want {
		t.Errorf("got windows %q, want %q", got, want)
	}
	waitFor(t, filepath.Join(dir, "first"), dir+"\n")
	waitFor(t, filepath.Join(dir, "second"), "#{pid}; $HOME\n")
}

// waitFor waits until a command in a window writes the content to the file.
func waitFor(t *testing.T, file, want string) {
	t.Helper()
	var got []byte
	for range 100 {
		if got, _ = os.ReadFile(file); string(got) == want {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("%s: got %q, want %q", filepath.Base(file), got, want)
}
