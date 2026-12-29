// Package picker lets the user choose a session or project with fzf.
package picker

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/session"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

// ErrCancelled means that the user left the picker without choosing.
var ErrCancelled = errors.New("cancelled")

const (
	newKey = "ctrl-n"
	help   = "ctrl-n: new project  ctrl-x: kill session"
)

// Entry is a line in the picker: an open session, or a project without one.
type Entry struct {
	SessionID string // empty for projects
	Name      string
	Dir       string
}

// Choice is what the user chose. Only one field is set.
type Choice struct {
	SessionID string
	Dir       string
	New       string // name of a project to create
}

// Entries lists the sessions followed by the projects that have none.
// The current session goes after the others, so Enter switches away from it.
func Entries(sessions []tmux.Session, projects []project.Project, current string) []Entry {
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
	for _, p := range projects {
		if found, _ := session.Find(p.Dir, sessions); found == nil {
			entries = append(entries, Entry{Name: p.Name, Dir: p.Dir})
		}
	}
	return entries
}

// Pick asks the user to choose an entry with fzf, showing the warnings above
// the list. fzf calls toca back with --preview, --kill and --list.
func Pick(entries []Entry, warnings []string) (Choice, error) {
	self, err := selfCommand()
	if err != nil {
		return Choice{}, err
	}
	// the hidden first field is the key; only the name is searched
	cmd := exec.Command("fzf", "--no-multi", "--ansi", "--delimiter=\t",
		"--with-nth=2..", "--nth=1", "--prompt=toca> ",
		"--print-query", "--expect="+newKey,
		"--header="+strings.Join(append(warnings, help), "\n"),
		"--preview="+self+" --preview {1}",
		"--preview-window=right,50%,<90(down,50%)",
		"--bind=ctrl-x:transform:"+self+" --kill {1}")
	cmd.Stdin = strings.NewReader(Format(entries))
	cmd.Stderr = os.Stderr // fzf draws its interface here
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		switch exit.ExitCode() {
		case 1: // no match, but the query may name a new project
			err = nil
		case 130: // Esc or Ctrl-C
			return Choice{}, ErrCancelled
		}
	}
	if err != nil {
		return Choice{}, fmt.Errorf("fzf: %w", err)
	}
	return parseChoice(string(out))
}

// parseChoice reads fzf's output: the query, the key pressed and the line.
func parseChoice(out string) (Choice, error) {
	query, rest, _ := strings.Cut(out, "\n")
	pressed, line, _ := strings.Cut(rest, "\n")
	if pressed == newKey {
		if name := strings.TrimSpace(query); name != "" {
			return Choice{New: name}, nil
		}
		return Choice{}, errors.New("type the name of the new project before pressing " + newKey)
	}
	if line == "" {
		return Choice{}, ErrCancelled
	}
	key, _, _ := strings.Cut(line, "\t")
	id, dir, err := ParseKey(key)
	return Choice{SessionID: id, Dir: dir}, err
}

// ParseKey returns the session or, for a project, the directory that a key
// refers to.
func ParseKey(key string) (sessionID, dir string, err error) {
	if strings.HasPrefix(key, "$") {
		return key, "", nil
	}
	if dir, err = strconv.Unquote(key); err != nil {
		return "", "", fmt.Errorf("unexpected key from fzf: %q", key)
	}
	return "", dir, nil
}

// key identifies the entry on its own, since the list may be reloaded.
func (e Entry) key() string {
	if e.SessionID != "" {
		return e.SessionID
	}
	return strconv.Quote(e.Dir) // escapes tabs and newlines
}

// ReloadAction returns the fzf action that updates the list.
func ReloadAction() (string, error) {
	self, err := selfCommand()
	return "reload:" + self + " --list", err
}

// MessageAction returns the fzf action that shows a message above the list.
func MessageAction(message string) string {
	return "change-header:" + printable(message)
}

// selfCommand returns the path of this program, quoted for a shell.
func selfCommand() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return "'" + strings.ReplaceAll(self, "'", `'\''`) + "'", nil
}

// Format returns the entries as lines for fzf.
func Format(entries []Entry) string {
	width := 0
	for _, e := range entries {
		width = max(width, utf8.RuneCountInString(e.Name))
	}
	var b strings.Builder
	for _, e := range entries {
		mark := " "
		if e.SessionID != "" {
			mark = "\x1b[32m●\x1b[0m"
		}
		fmt.Fprintf(&b, "%s\t%s %-*s\t\x1b[2m%s\x1b[0m\n",
			e.key(), mark, width, printable(e.Name), printable(project.Shorten(e.Dir)))
	}
	return b.String()
}

// printable replaces the control characters, which would break the lines.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '?'
		}
		return r
	}, s)
}
