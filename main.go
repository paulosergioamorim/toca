// Command toca opens or resumes a tmux session for a project.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/paulosergioamorim/toca/internal/config"
	"github.com/paulosergioamorim/toca/internal/picker"
	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/session"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

const usage = `usage:
  toca         pick an open session or a project
  toca <dir>   open or resume the session of a directory
  toca -       go back to the previous session

The config is read from ~/.config/toca/config.toml.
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
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		return openDir(arg, cfg)
	}
}

func pickAndOpen() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	sessions, err := tmux.List()
	if err != nil {
		return err
	}
	projects, warnings := project.List(cfg.Sources)
	current := ""
	if tmux.Inside() {
		if current, err = tmux.CurrentID(); err != nil {
			return err
		}
	}
	chosen, err := picker.Pick(picker.Entries(sessions, projects, current), warnings)
	if err != nil {
		return err
	}
	if chosen.SessionID != "" {
		return tmux.GoTo(chosen.SessionID, "")
	}
	return openDir(chosen.Dir, cfg)
}

func openDir(arg string, cfg *config.Config) error {
	dir, err := project.Resolve(arg)
	if err != nil {
		return err
	}
	var warning string
	id, err := session.Ensure(dir, func() (windows []tmux.Window) {
		windows, warning = cfg.WindowsFor(dir)
		return windows
	})
	if err != nil {
		return err
	}
	return tmux.GoTo(id, warning)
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
	return tmux.GoTo(sessions[0].ID, "")
}
