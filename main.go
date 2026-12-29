// Command toca opens or resumes a tmux session for a project.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/paulosergioamorim/toca/internal/picker"
	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/session"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

const usage = `usage:
  toca         pick an open session or a project from ~/programs
  toca <dir>   open or resume the session of a directory
  toca -       go back to the previous session
`

func main() {
	err := run(os.Args[1:])
	if err == nil {
		return
	}
	if !errors.Is(err, picker.ErrCancelled) {
		fmt.Fprintln(os.Stderr, "toca:", err)
	}
	os.Exit(1)
}

func run(args []string) error {
	if len(args) == 0 {
		return pickAndOpen()
	}
	if len(args) > 1 {
		return fmt.Errorf("too many arguments\n%s", usage)
	}
	switch arg := args[0]; {
	case arg == "-h" || arg == "--help":
		fmt.Print(usage)
		return nil
	case arg == "-":
		return goBack()
	case strings.HasPrefix(arg, "-"):
		return fmt.Errorf("unknown option %s\n%s", arg, usage)
	default:
		return openDir(arg)
	}
}

func pickAndOpen() error {
	sessions, err := tmux.List()
	if err != nil {
		return err
	}
	projects, err := project.List()
	if err != nil {
		return err
	}
	current := ""
	if tmux.Inside() {
		if current, err = tmux.CurrentID(); err != nil {
			return err
		}
	}
	chosen, err := picker.Pick(picker.Entries(sessions, projects, current))
	if err != nil {
		return err
	}
	if chosen.SessionID != "" {
		return tmux.GoTo(chosen.SessionID)
	}
	return openDir(chosen.Dir)
}

func openDir(arg string) error {
	dir, err := project.Resolve(arg)
	if err != nil {
		return err
	}
	id, err := session.Ensure(dir)
	if err != nil {
		return err
	}
	return tmux.GoTo(id)
}

// goBack returns to the client's previous session or, outside tmux, to the
// most recently attached one.
func goBack() error {
	if tmux.Inside() {
		return tmux.SwitchBack()
	}
	sessions, err := tmux.List()
	if err != nil {
		return err
	}
	if len(sessions) == 0 {
		return errors.New("no open sessions")
	}
	return tmux.GoTo(sessions[0].ID)
}
