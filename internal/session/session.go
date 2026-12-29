// Package session matches projects to tmux sessions.
package session

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

// Ensure returns the ID of the session that belongs to dir, creating
// it with the given windows if needed. windows is only called in that case.
func Ensure(dir string, windows func() []tmux.Window) (string, error) {
	sessions, err := tmux.List()
	if err != nil {
		return "", err
	}
	found, name := Find(dir, sessions)
	if found == nil {
		id, err := tmux.New(name, dir, windows())
		if err != nil {
			return "", err
		}
		return id, tmux.Tag(id, dir)
	}
	if found.Dir == "" {
		return found.ID, tmux.Tag(found.ID, dir)
	}
	return found.ID, nil
}

// Find returns the session that belongs to dir. If there is none, it returns
// a free name for a new one.
//
// tmux-resurrect restores sessions without @toca_dir, so sessions lacking it
// are matched by name and path.
func Find(dir string, sessions []tmux.Session) (*tmux.Session, string) {
	byName := make(map[string]*tmux.Session, len(sessions))
	for i := range sessions {
		s := &sessions[i]
		if s.Dir == dir {
			return s, ""
		}
		byName[s.Name] = s
	}

	names := candidateNames(dir)
	for _, name := range names {
		if s := byName[name]; s != nil && s.Dir == "" && project.Contains(dir, s.Path) {
			return s, ""
		}
	}
	for _, name := range names {
		s := byName[name]
		if s == nil {
			return nil, name
		}
		if s.Dir == "" && !belongsElsewhere(s, dir) {
			return s, ""
		}
	}
	for i := 2; ; i++ {
		name := fmt.Sprintf("%s_%d", names[0], i)
		if byName[name] == nil {
			return nil, name
		}
	}
}

// belongsElsewhere reports whether an untagged session sits inside another
// directory that would give it the same name.
func belongsElsewhere(s *tmux.Session, dir string) bool {
	for p := s.Path; p != "" && p != filepath.Dir(p); p = filepath.Dir(p) {
		if p != dir && sanitize(filepath.Base(p)) == s.Name {
			return true
		}
	}
	return false
}

// candidateNames lists session names for dir from shortest to longest:
// /work/api gives "api" and then "work_api".
func candidateNames(dir string) []string {
	name := sanitize(filepath.Base(dir))
	names := []string{name}
	for p := filepath.Dir(dir); p != filepath.Dir(p); p = filepath.Dir(p) {
		name = sanitize(filepath.Base(p)) + "_" + name
		names = append(names, name)
	}
	return names
}

// sanitize replaces the characters that tmux gives a special meaning to.
func sanitize(name string) string {
	return strings.NewReplacer(".", "_", ":", "_", "#", "_").Replace(name)
}
