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

// Window is a window to create in a new session.
type Window struct {
	Name string `toml:"name"` // empty lets tmux name it
	Run  string `toml:"run"`  // command typed into the shell; may be empty
}

// Inside reports whether the process runs in a tmux client.
func Inside() bool { return os.Getenv("TMUX") != "" }

// InPopup reports whether the process runs in a tmux popup, which unlike a
// pane has no ID.
func InPopup() bool { return Inside() && os.Getenv("TMUX_PANE") == "" }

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

// New creates a detached session and returns its ID. Without windows, the
// session gets a single one with a shell.
func New(name, dir string, windows []Window) (string, error) {
	if len(windows) == 0 {
		windows = []Window{{}}
	}
	args := []string{"new-session", "-d", "-P", "-F", "#{session_id} #{window_id}", "-s", name}
	out, err := run(append(args, windowArgs(windows[0], dir)...)...)
	if err != nil {
		return "", err
	}
	id, windowID, _ := strings.Cut(out, " ")
	if err := fill(id, windowID, dir, windows); err != nil {
		// a half-built session would be resumed as if it were complete
		run("kill-session", "-t", id)
		return "", err
	}
	return id, nil
}

// fill runs the command of the first window and creates the other ones.
func fill(id, windowID, dir string, windows []Window) error {
	for i, w := range windows {
		if i > 0 {
			args := []string{"new-window", "-d", "-P", "-F", "#{window_id}", "-t", id + ":"}
			var err error
			if windowID, err = run(append(args, windowArgs(w, dir)...)...); err != nil {
				return err
			}
		}
		if w.Run == "" {
			continue
		}
		// typed into the shell, so the window outlives the command
		if _, err := run("send-keys", "-t", windowID, "-l", "--", w.Run); err != nil {
			return err
		}
		if _, err := run("send-keys", "-t", windowID, "Enter"); err != nil {
			return err
		}
	}
	return nil
}

func windowArgs(w Window, dir string) []string {
	args := []string{"-c", escape(dir)}
	if w.Name != "" {
		args = append(args, "-n", escape(w.Name))
	}
	return args
}

// escape protects text from tmux's format expansion, where #(...) would run
// a command.
func escape(s string) string { return strings.ReplaceAll(s, "#", "##") }

// Kill ends a session.
func Kill(id string) error {
	_, err := run("kill-session", "-t", id)
	return err
}

// Windows returns the windows of a session, such as "1:editor*".
func Windows(id string) ([]string, error) {
	out, err := run("list-windows", "-t", id, "-F", "#{window_index}:#{window_name}#{window_flags}")
	return strings.Split(out, "\n"), err
}

// Capture returns what the active pane of a session shows, with colors.
func Capture(id string) (string, error) {
	return run("capture-pane", "-p", "-e", "-t", id+":")
}

// ShowMessage shows a message in the status line.
func ShowMessage(message string) error {
	_, err := run(messageArgs(message)...)
	return err
}

func messageArgs(message string) []string {
	message = strings.ReplaceAll(strings.TrimSpace(message), "\n", " ")
	return []string{"display-message", "-d", "5000", "-l", message}
}

// Tag records the project directory of a session.
func Tag(id, dir string) error {
	_, err := run("set-option", "-t", id+":", dirOption, dir)
	return err
}

// GoTo replaces the current process with tmux, showing the given session and,
// if not empty, a message in its status line.
func GoTo(id, message string) error {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		return err
	}
	action := "attach-session"
	if Inside() {
		action = "switch-client"
	}
	args := []string{"tmux", action, "-t", id}
	if message != "" {
		args = append(append(args, ";"), messageArgs(message)...)
	}
	return syscall.Exec(bin, args, os.Environ())
}

// SwitchBack shows the client's previous session.
func SwitchBack() error {
	_, err := run("switch-client", "-l")
	return err
}
