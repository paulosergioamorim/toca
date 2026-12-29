// Package project finds project directories.
package project

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Project is a directory that can have its own session.
type Project struct {
	Name string // shown to the user; worktrees include the name of their project
	Dir  string
}

// Resolve returns the absolute path of a directory, without symlinks.
func Resolve(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a directory", path)
	}
	return dir, nil
}

// List returns the directories directly under each source, without duplicates.
// Sources are absolute paths and may be glob patterns: ~/work/* lists the
// directories inside each directory of ~/work. Sources that can't be read are
// reported as warnings.
func List(sources []string) (dirs, warnings []string) {
	for _, source := range sources {
		roots, err := expandSource(source)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("source %s: %v", source, err))
			continue
		}
		for _, root := range roots {
			entries, err := os.ReadDir(root)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("source %s: %v", source, err))
				continue
			}
			for _, e := range entries {
				dir := filepath.Join(root, e.Name())
				if e.IsDir() && !slices.Contains(dirs, dir) {
					dirs = append(dirs, dir)
				}
			}
		}
	}
	return dirs, warnings
}

// expandSource returns the directories that a source refers to.
func expandSource(source string) ([]string, error) {
	root, err := Resolve(source)
	if err == nil {
		return []string{root}, nil
	}
	if !strings.ContainsAny(source, "*?[") {
		return nil, errors.New("not a readable directory")
	}
	matches, err := filepath.Glob(source)
	if err != nil {
		return nil, err
	}
	var roots []string
	for _, match := range matches {
		if matchesHidden(source, match) {
			continue
		}
		if root, err := Resolve(match); err == nil {
			roots = append(roots, root)
		}
	}
	if len(roots) == 0 {
		return nil, errors.New("no directory matches")
	}
	return roots, nil
}

// matchesHidden reports whether a wildcard matched a hidden name, as in
// ~/work/* matching ~/work/.git. Shells skip those, but filepath.Glob doesn't.
func matchesHidden(pattern, match string) bool {
	patterns := strings.Split(pattern, "/")
	for i, name := range strings.Split(match, "/") {
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(patterns[i], ".") {
			return true
		}
	}
	return false
}

// WithWorktrees names the projects in dirs and adds the worktrees of each one
// after it, except those that are in dirs too.
func WithWorktrees(dirs []string, worktrees func(dir string) []string) []Project {
	var projects []Project
	seen := make(map[string]bool)
	for _, dir := range dirs {
		seen[dir] = true
	}
	for _, dir := range dirs {
		name := filepath.Base(dir)
		projects = append(projects, Project{name, dir})
		for _, w := range worktrees(dir) {
			w, err := Resolve(w)
			if err != nil || seen[w] {
				continue // git keeps listing deleted worktrees until it prunes them
			}
			seen[w] = true
			projects = append(projects, Project{name + "/" + filepath.Base(w), w})
		}
	}
	return projects
}

// Sort puts the projects in the order of a ranking of directories. A project
// ranks as its best directory, and those without one stay at the end.
func Sort(projects []Project, ranking []string) {
	rank := make(map[string]int, len(projects))
	for _, p := range projects {
		rank[p.Dir] = len(ranking)
	}
	for i, visited := range ranking {
		dir, err := Resolve(visited)
		if err != nil {
			continue
		}
		// the closest project, so a worktree inside another project counts alone
		for ; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			if best, ok := rank[dir]; ok {
				rank[dir] = min(best, i)
				break
			}
		}
	}
	slices.SortStableFunc(projects, func(a, b Project) int {
		return cmp.Compare(rank[a.Dir], rank[b.Dir])
	})
}

// NewDir returns the path of a new project in the first source that isn't a
// pattern.
func NewDir(sources []string, name string) (string, error) {
	if name == "." || name == ".." || strings.ContainsRune(name, '/') {
		return "", fmt.Errorf("invalid project name %q", name)
	}
	for _, source := range sources {
		root, err := Resolve(source)
		if err == nil {
			return filepath.Join(root, name), nil
		}
		if !strings.ContainsAny(source, "*?[") {
			return "", err
		}
	}
	return "", errors.New("no source to put the project in: all of them are patterns")
}

// Shorten replaces the home directory with ~.
func Shorten(dir string) string {
	if home, err := os.UserHomeDir(); err == nil && Contains(home, dir) {
		return "~" + strings.TrimPrefix(dir, home)
	}
	return dir
}

// HasAny reports whether dir has a file that matches one of the patterns.
func HasAny(dir string, patterns []string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		matches, _ := fs.Glob(os.DirFS(dir), pattern)
		return len(matches) > 0
	})
}

// Contains reports whether path is dir or is inside it.
func Contains(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, "../")
}
