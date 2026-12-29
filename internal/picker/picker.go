// Package picker lets the user choose a session or project with fzf.
package picker

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/session"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

// ErrCancelled means that the user left the picker without choosing.
var ErrCancelled = errors.New("cancelled")

// Entry is a line in the picker: an open session, or a project without one.
type Entry struct {
	SessionID string // empty for projects
	Name      string
	Dir       string
}

// Entries lists the sessions followed by the projects that have none.
// The current session goes after the others, so Enter switches away from it.
func Entries(sessions []tmux.Session, projects []string, current string) []Entry {
	var entries, last []Entry
	for _, s := range sessions {
		e := Entry{SessionID: s.ID, Name: s.Name, Dir: s.Dir}
		if e.Dir == "" {
			e.Dir = s.Path
		}
		if s.ID == current {
			last = append(last, e)
		} else {
			entries = append(entries, e)
		}
	}
	entries = append(entries, last...)
	for _, dir := range projects {
		if found, _ := session.Find(dir, sessions); found == nil {
			entries = append(entries, Entry{Name: filepath.Base(dir), Dir: dir})
		}
	}
	return entries
}

// Pick asks the user to choose an entry with fzf, showing the warnings above
// the list.
func Pick(entries []Entry, warnings []string) (Entry, error) {
	if len(entries) == 0 {
		return Entry{}, errors.New(strings.Join(append([]string{"no sessions or projects found"}, warnings...), "\n"))
	}
	// the hidden first field is the index; only the name is searched
	cmd := exec.Command("fzf", "--no-multi", "--ansi", "--delimiter=\t",
		"--with-nth=2..", "--nth=1", "--prompt=toca> ")
	if len(warnings) > 0 {
		cmd.Args = append(cmd.Args, "--header="+strings.Join(warnings, "\n"))
	}
	cmd.Stdin = strings.NewReader(formatEntries(entries))
	cmd.Stderr = os.Stderr // fzf draws its interface here
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		// 1: no match, 130: cancelled with Esc or Ctrl-C
		if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 130) {
			return Entry{}, ErrCancelled
		}
		return Entry{}, fmt.Errorf("fzf: %w", err)
	}
	field, _, _ := strings.Cut(string(out), "\t")
	i, err := strconv.Atoi(field)
	if err != nil || i < 0 || i >= len(entries) {
		return Entry{}, fmt.Errorf("unexpected fzf output: %q", out)
	}
	return entries[i], nil
}

func formatEntries(entries []Entry) string {
	width := 0
	for _, e := range entries {
		width = max(width, utf8.RuneCountInString(e.Name))
	}
	home, _ := os.UserHomeDir()
	var b strings.Builder
	for i, e := range entries {
		mark := " "
		if e.SessionID != "" {
			mark = "\x1b[32m●\x1b[0m"
		}
		fmt.Fprintf(&b, "%d\t%s %-*s\t\x1b[2m%s\x1b[0m\n", i, mark, width, e.Name, shorten(e.Dir, home))
	}
	return b.String()
}

func shorten(dir, home string) string {
	if home != "" && project.Contains(home, dir) {
		return "~" + strings.TrimPrefix(dir, home)
	}
	return dir
}
