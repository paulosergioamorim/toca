package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/paulosergioamorim/toca/internal/tmux"
)

// load writes content as the config of a temporary home and loads it.
func load(t *testing.T, content string) (*Config, string, error) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if content != "" {
		write(t, filepath.Join(home, ".config/toca/config.toml"), content)
	}
	c, err := Load()
	return c, home, err
}

func write(t *testing.T, file, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadWithoutFile(t *testing.T) {
	c, home, err := load(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{home + "/programs"}; !slices.Equal(c.Sources, want) || c.Windows != nil || c.File != "" {
		t.Errorf("got %+v, want only sources %q", c, want)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"syntax", "sources = [", "config.toml"},
		{"unknown key", "source = []", "unknown key source"},
		{"unknown window key", `windows = [{ nam = "x" }]`, "unknown key windows.nam"},
		{"relative source", `sources = ["programs"]`, "must start with"},
		{"relative project", "[project.toca]\nwindows = []", "must start with"},
		{"no markers", "[language.go]\nwindows = []", "missing markers"},
		{"no language windows", "[language.go]\nmarkers = [\"go.mod\"]", "missing windows"},
		{"no project windows", `[project."/p"]`, "missing windows"},
		{"bad marker", "[language.go]\nmarkers = [\"[\"]\nwindows = []", "syntax error"},
		{"repeated project", "[project.\"/p\"]\nwindows = []\n[project.\"/p/\"]\nwindows = []", "configured twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := load(t, tt.content); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want an error with %q", err, tt.want)
			}
		})
	}
}

func TestWindowsFor(t *testing.T) {
	c, home, err := load(t, `
windows = [{ name = "default" }]

[language.go]
markers = ["go.mod"]
windows = [
  { name = "editor", run = "nvim" },
  { name = "test", run = "go test ./..." },
]

[language.csharp]
markers = ["*.sln", "*.csproj"]
windows = [{ name = "csharp" }]

[project."~/p/special"]
windows = [{ name = "special" }]

[project."~/p/plain"]
windows = []
`)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		dir     string
		files   []string
		want    []tmux.Window
		origin  string
		warning bool
	}{
		{"none", []string{"README"}, []tmux.Window{{Name: "default"}}, "default", false},
		{"go", []string{"go.mod"}, []tmux.Window{{Name: "editor", Run: "nvim"}, {Name: "test", Run: "go test ./..."}}, "language go", false},
		{"glob", []string{"App.csproj"}, []tmux.Window{{Name: "csharp"}}, "language csharp", false},
		{"both", []string{"go.mod", "App.sln"}, []tmux.Window{{Name: "default"}}, "default", true},
		{"special", []string{"go.mod", "App.sln"}, []tmux.Window{{Name: "special"}}, "project ~/p/special", false},
		{"plain", []string{"go.mod"}, nil, "project ~/p/plain", false},
	}
	for _, tt := range tests {
		t.Run(tt.dir, func(t *testing.T) {
			dir := filepath.Join(home, "p", tt.dir)
			for _, f := range tt.files {
				write(t, filepath.Join(dir, f), "")
			}
			got := c.WindowsFor(dir, "")
			if worktree := c.WindowsFor(home+"/worktree", dir); tt.dir == "special" && !slices.Equal(worktree.Windows, tt.want) {
				t.Errorf("worktree: got %v, want %v", worktree, tt.want)
			}
			if !slices.Equal(got.Windows, tt.want) || got.Origin != tt.origin || (got.Warning != "") != tt.warning {
				t.Errorf("got %+v; want %v from %s, warning %v", got, tt.want, tt.origin, tt.warning)
			}
		})
	}
}
