// Package git runs git commands.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// run runs a git command in dir and returns its output. Errors carry git's
// message.
func run(dir string, args ...string) (string, error) {
	var stderr bytes.Buffer
	// fsmonitor and showSignature can run programs set in the repository
	base := []string{"-C", dir, "--no-optional-locks", "-c", "core.fsmonitor=false", "-c", "log.showSignature=false"}
	cmd := exec.Command("git", append(base, args...)...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			err = errors.New(msg)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(out), nil
}

// IsRepo reports whether dir is the root of a repository or worktree.
func IsRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// Summary returns the branch, the changed files and the last commits of a
// repository, with colors.
func Summary(dir string) (string, error) {
	status, err := run(dir, "-c", "color.status=always", "status", "--short", "--branch")
	if err != nil {
		return "", err
	}
	// fails in a repository without commits, which has nothing to show
	log, _ := run(dir, "log", "--color=always", "--format=%C(yellow)%h%C(reset) %s %C(dim)%cr%C(reset)", "-n", "15")
	return status + "\n" + log, nil
}

// Worktrees returns the directories of the linked worktrees of a repository.
func Worktrees(dir string) ([]string, error) {
	// most projects have none, so avoid running git for them
	if linked, err := os.ReadDir(filepath.Join(dir, ".git", "worktrees")); err != nil || len(linked) == 0 {
		return nil, nil
	}
	out, err := run(dir, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	var dirs []string
	for field := range strings.SplitSeq(out, "\x00") {
		if d, ok := strings.CutPrefix(field, "worktree "); ok {
			dirs = append(dirs, d)
		}
	}
	return dirs[min(1, len(dirs)):], nil // the first one is the main worktree
}

// MainWorktree returns the main worktree of a linked one, or "" if dir isn't
// a linked worktree.
func MainWorktree(dir string) string {
	content, err := os.ReadFile(filepath.Join(dir, ".git")) // a directory in the main worktree
	if err != nil {
		return ""
	}
	gitDir, ok := strings.CutPrefix(strings.TrimSpace(string(content)), "gitdir: ")
	if !ok {
		return ""
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(dir, gitDir)
	}
	worktrees := filepath.Dir(gitDir) // <main>/.git/worktrees/<name>
	if filepath.Base(worktrees) != "worktrees" || filepath.Base(filepath.Dir(worktrees)) != ".git" {
		return ""
	}
	return filepath.Dir(filepath.Dir(worktrees))
}

var (
	scpURL   = regexp.MustCompile(`^[\w.-]+@[\w.-]+:.+$`)
	shortURL = regexp.MustCompile(`^([\w-]+\.)+[A-Za-z]{2,}(/[\w.~-]+){2,}/?$`)
)

// ParseURL recognizes a repository address and returns the URL to clone and
// the name of the repository. It accepts URLs, git@host:user/repo and
// host/user/repo, which becomes an https URL.
func ParseURL(arg string) (url, name string, ok bool) {
	switch {
	case strings.Contains(arg, "://"), scpURL.MatchString(arg):
		url = arg
	case shortURL.MatchString(arg):
		url = "https://" + arg
	default:
		return "", "", false
	}
	name = path.Base(strings.ReplaceAll(url, ":", "/"))
	name = strings.TrimSuffix(name, ".git")
	if name == "" || name == "." || name == ".." {
		return "", "", false
	}
	return url, name, true
}

// Clone clones a repository into dir, showing git's progress.
func Clone(url, dir string) error {
	cmd := exec.Command("git", "clone", "--", url, dir)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git clone %s: %w", url, err)
	}
	return nil
}

// IsCloneOf reports whether the origin of the repository in dir is url, no
// matter the protocol.
func IsCloneOf(dir, url string) bool {
	if !IsRepo(dir) {
		return false
	}
	origin, err := run(dir, "config", "--get", "remote.origin.url")
	return err == nil && normalizeURL(strings.TrimSpace(origin)) == normalizeURL(url)
}

// normalizeURL reduces the addresses of a repository to host/user/repo.
func normalizeURL(url string) string {
	if _, rest, ok := strings.Cut(url, "://"); ok {
		url = rest
	} else {
		url = strings.Replace(url, ":", "/", 1)
	}
	host, rest, _ := strings.Cut(url, "/")
	host = host[strings.LastIndex(host, "@")+1:]
	rest = strings.TrimSuffix(strings.Trim(rest, "/"), ".git")
	return strings.ToLower(host + "/" + rest)
}
