// Package project finds project directories.
package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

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
