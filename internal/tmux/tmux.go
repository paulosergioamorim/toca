// Package tmux runs tmux commands.
package tmux

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

const dirOption = "@toca_dir"

// Session is an open tmux session.
type Session struct {
	ID           string
	Name         string
	Dir          string // project directory from @toca_dir; empty if not created by toca
	Path         string // tmux's own working directory for the session
	LastAttached int64
}

// Inside reports whether the process runs in a tmux client.
func Inside() bool { return os.Getenv("TMUX") != "" }

// run runs a tmux command and returns its output. Errors carry tmux's message.
func run(args ...string) (string, error) {
	var stderr bytes.Buffer
	// -u keeps non-ASCII paths intact regardless of the locale
	cmd := exec.Command("tmux", append([]string{"-u"}, args...)...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			err = errors.New(msg)
		}
		return "", fmt.Errorf("tmux %s: %w", args[0], err)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

// List returns the open sessions, most recently attached first.
func List() ([]Session, error) {
	format := strings.Join([]string{
		"#{session_id}", "#{session_last_attached}", "#{session_name}",
		"#{" + dirOption + "}", "#{session_path}",
	}, "\t")
	out, err := run("list-sessions", "-F", format)
	if err != nil {
		if isNoServer(err) {
			return nil, nil
		}
		return nil, err
	}
	var sessions []Session
	for line := range strings.Lines(out) {
		f := strings.SplitN(strings.TrimSuffix(line, "\n"), "\t", 5)
		if len(f) != 5 {
			return nil, fmt.Errorf("unexpected tmux output: %q", line)
		}
		last, _ := strconv.ParseInt(f[1], 10, 64) // empty if never attached
		sessions = append(sessions, Session{ID: f[0], LastAttached: last, Name: f[2], Dir: f[3], Path: f[4]})
	}
	slices.SortStableFunc(sessions, func(a, b Session) int {
		return cmp.Compare(b.LastAttached, a.LastAttached)
	})
	return sessions, nil
}

func isNoServer(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "no server running") ||
		strings.Contains(msg, "error connecting to") && strings.Contains(msg, "No such file or directory")
}

// CurrentID returns the ID of the session this process runs in.
func CurrentID() (string, error) {
	return run("display-message", "-p", "#{session_id}")
}

// New creates a detached session and returns its ID.
func New(name, dir string) (string, error) {
	// tmux expands formats in -c, and #(...) would run a command
	return run("new-session", "-d", "-P", "-F", "#{session_id}",
		"-s", name, "-c", strings.ReplaceAll(dir, "#", "##"))
}

// Tag records the project directory of a session.
func Tag(id, dir string) error {
	_, err := run("set-option", "-t", id+":", dirOption, dir)
	return err
}

// GoTo replaces the current process with tmux, showing the given session.
func GoTo(id string) error {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		return err
	}
	action := "attach-session"
	if Inside() {
		action = "switch-client"
	}
	return syscall.Exec(bin, []string{"tmux", action, "-t", id}, os.Environ())
}

// SwitchBack shows the client's previous session.
func SwitchBack() error {
	_, err := run("switch-client", "-l")
	return err
}
