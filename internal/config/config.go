// Package config reads the user's configuration.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

// Config is the content of config.toml.
type Config struct {
	File     string              `toml:"-"` // where it was read from; empty for the defaults
	Sources  []string            `toml:"sources"`
	Windows  []tmux.Window       `toml:"windows"`
	Zoxide   bool                `toml:"zoxide"` // sort projects with zoxide
	Language map[string]Language `toml:"language"`
	Project  map[string]Project  `toml:"project"` // by directory
}

// Language sets the windows of the projects that contain one of its markers.
type Language struct {
	Markers []string      `toml:"markers"`
	Windows []tmux.Window `toml:"windows"`
}

// Project sets the windows of a single project.
type Project struct {
	Windows []tmux.Window `toml:"windows"`
}

// Load reads toca/config.toml from the user's config directory. Without the
// file, it returns the defaults.
func Load() (*Config, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	file := filepath.Join(base, "toca", "config.toml")
	c := Config{File: file}
	meta, err := toml.DecodeFile(file, &c)
	if errors.Is(err, fs.ErrNotExist) {
		c.File = ""
	} else if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return nil, fmt.Errorf("%s: unknown key %s", file, unknown[0])
	}
	if c.Sources == nil {
		c.Sources = []string{"~/programs"}
	}
	if err := c.normalize(); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return &c, nil
}

// normalize validates the config and expands its paths.
func (c *Config) normalize() error {
	for i, source := range c.Sources {
		expanded, err := expand(source)
		if err != nil {
			return fmt.Errorf("sources: %w", err)
		}
		c.Sources[i] = expanded
	}
	for name, lang := range c.Language {
		if len(lang.Markers) == 0 {
			return fmt.Errorf("language.%s: missing markers", name)
		}
		if lang.Windows == nil {
			return fmt.Errorf("language.%s: missing windows", name)
		}
		for _, marker := range lang.Markers {
			if _, err := path.Match(marker, ""); err != nil {
				return fmt.Errorf("language.%s: marker %q: %w", name, marker, err)
			}
		}
	}
	projects := make(map[string]Project, len(c.Project))
	for key, p := range c.Project {
		if p.Windows == nil {
			return fmt.Errorf("project.%q: missing windows", key)
		}
		dir, err := expand(key)
		if err != nil {
			return fmt.Errorf("project: %w", err)
		}
		// a project that doesn't exist (yet) is harmless
		if resolved, err := project.Resolve(dir); err == nil {
			dir = resolved
		}
		if _, ok := projects[dir]; ok {
			return fmt.Errorf("project.%q: %s is configured twice", key, dir)
		}
		projects[dir] = p
	}
	c.Project = projects
	return nil
}

// Selection is the list of windows chosen for a project.
type Selection struct {
	Windows []tmux.Window
	Origin  string // the part of the config they come from
	Warning string // not empty if the language is ambiguous
}

// WindowsFor returns the windows for a new session in dir: those of the
// project, else those of its language, else the default ones.
//
// If dir is a git worktree, mainDir is its main one, whose project windows
// also apply. Otherwise it is empty.
func (c *Config) WindowsFor(dir, mainDir string) Selection {
	for _, d := range []string{dir, mainDir} {
		if p, ok := c.Project[d]; ok {
			return Selection{Windows: p.Windows, Origin: "project " + project.Shorten(d)}
		}
	}
	var found []string
	for _, name := range slices.Sorted(maps.Keys(c.Language)) {
		if project.HasAny(dir, c.Language[name].Markers) {
			found = append(found, name)
		}
	}
	if len(found) == 1 {
		return Selection{Windows: c.Language[found[0]].Windows, Origin: "language " + found[0]}
	}
	s := Selection{Windows: c.Windows, Origin: "default"}
	if len(found) > 1 {
		s.Warning = fmt.Sprintf("%s matches several languages (%s), using the default windows",
			filepath.Base(dir), strings.Join(found, ", "))
	}
	return s
}

// expand returns a clean absolute path, replacing a leading ~.
func expand(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		p = home + p[1:]
	}
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("%q must start with / or ~/", p)
	}
	return filepath.Clean(p), nil
}
