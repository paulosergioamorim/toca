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
	newKey = "ctrl-t"
	// headerEnv gives fzf's child processes the header to restore after a message
	headerEnv = "TOCA_HEADER"
	help      = "enter: open  " + newKey + ": new project  ctrl-x: kill session"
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
// the list. fzf calls toca back with --preview, --new, --kill and --list.
func Pick(entries []Entry, warnings []string) (Choice, error) {
	self, err := selfCommand()
	if err != nil {
		return Choice{}, err
	}
	header := strings.Join(append(warnings, help), "\n")
	// the hidden first field is the key; only the name is searched
	cmd := exec.Command("fzf", "--no-multi", "--ansi", "--delimiter=\t",
		"--with-nth=2..", "--nth=1", "--prompt=toca> ",
		"--print-query",
		"--header="+header,
		"--preview="+self+" --preview {1}",
		"--preview-window=right,50%,<90(down,50%)",
		"--bind="+newKey+":transform:"+self+" --new {q}",
		"--bind=ctrl-x:transform:"+self+" --kill {1}")
	cmd.Env = append(os.Environ(), headerEnv+"="+header)
	cmd.Stdin = strings.NewReader(Format(entries))
	cmd.Stderr = os.Stderr // fzf draws its interface here
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		switch exit.ExitCode() {
		case 1: // no match, so the query names a new project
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

// parseChoice reads fzf's output: the query, newKey if it was pressed, and the
// selected line. The query names a new project if newKey was pressed or if
// nothing matched, which leaves out the line.
func parseChoice(out string) (Choice, error) {
	query, rest, _ := strings.Cut(out, "\n")
	line, _, _ := strings.Cut(rest, "\n")
	if line == newKey || line == "" {
		if name := strings.TrimSpace(query); name != "" {
			return Choice{New: name}, nil
		}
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

// NewAction returns the fzf action for newKey: leave with the typed name or, if
// there is none, ask for it and stay open.
func NewAction(query string) string {
	if strings.TrimSpace(query) == "" {
		return MessageAction("type the name of the new project, then press " + newKey)
	}
	return "print(" + newKey + ")+accept"
}

// ReloadAction returns the fzf action that updates the list.
func ReloadAction() (string, error) {
	self, err := selfCommand()
	return "reload:" + self + " --list", err
}

// MessageAction returns the fzf action that shows a message above the list for
// two seconds, in place of the header.
func MessageAction(message string) string {
	// bg-cancel stops the timer of a previous message, which would hide this one
	return "bg-cancel+bg-transform-header(sleep 2; printf '%s' \"$" + headerEnv + "\")" +
		"+change-header:" + printable(message)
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
