// Command toca opens or resumes a tmux session for a project.
package main

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/paulosergioamorim/toca/internal/config"
	"github.com/paulosergioamorim/toca/internal/git"
	"github.com/paulosergioamorim/toca/internal/picker"
	"github.com/paulosergioamorim/toca/internal/preview"
	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/session"
	"github.com/paulosergioamorim/toca/internal/tmux"
	"github.com/paulosergioamorim/toca/internal/zoxide"
)

const usage = `usage:
  toca         pick an open session or a project
  toca <dir>   open or resume the session of a directory
  toca <repo>  clone a repository and open it, e.g. github.com/user/repo
  toca -       go back to the previous session
  toca --zsh   print the zsh completion

The config is read from ~/.config/toca/config.toml.
`

//go:embed completion.zsh
var zshCompletion string

func main() {
	err := run(os.Args[1:])
	if err == nil {
		return
	}
	if !errors.Is(err, picker.ErrCancelled) {
		fmt.Fprintln(os.Stderr, "toca:", err)
		if tmux.InPopup() {
			// the popup closes before its output can be read
			tmux.ShowMessage("toca: " + err.Error())
		}
	}
	os.Exit(1)
}

func run(args []string) error {
	if len(args) == 0 {
		return pickAndOpen()
	}
	if len(args) == 2 {
		// called by fzf
		switch args[0] {
		case "--preview":
			return printPreview(args[1])
		case "--new":
			fmt.Print(picker.NewAction(args[1]))
			return nil
		case "--kill":
			return kill(args[1])
		}
	}
	if len(args) > 1 {
		return fmt.Errorf("too many arguments\n%s", usage)
	}
	switch arg := args[0]; {
	case arg == "-h" || arg == "--help":
		fmt.Print(usage)
		return nil
	case arg == "--zsh":
		fmt.Print(zshCompletion)
		return nil
	case arg == "--list": // called by fzf
		return printEntries()
	case arg == "--projects": // called by the completion
		return printProjects()
	case arg == "-":
		return goBack()
	case strings.HasPrefix(arg, "-"):
		return fmt.Errorf("unknown option %s\n%s", arg, usage)
	default:
		return openArg(arg)
	}
}

func pickAndOpen() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	entries, warnings, err := listEntries(cfg)
	if err != nil {
		return err
	}
	chosen, err := picker.Pick(entries, warnings)
	if err != nil {
		return err
	}
	switch {
	case chosen.SessionID != "":
		return tmux.GoTo(chosen.SessionID, "")
	case chosen.New != "":
		return create(chosen.New, cfg)
	default:
		return openDir(chosen.Dir, cfg)
	}
}

func listEntries(cfg *config.Config) (entries []picker.Entry, warnings []string, err error) {
	sessions, err := tmux.List()
	if err != nil {
		return nil, nil, err
	}
	current := ""
	if tmux.Inside() {
		if current, err = tmux.CurrentID(); err != nil {
			return nil, nil, err
		}
	}
	projects, warnings := listProjects(cfg)
	return picker.Entries(sessions, projects, current), warnings, nil
}

// listProjects returns the projects of the sources and their worktrees.
func listProjects(cfg *config.Config) ([]project.Project, []string) {
	dirs, warnings := project.List(cfg.Sources)
	projects := project.WithWorktrees(dirs, func(dir string) []string {
		worktrees, err := git.Worktrees(dir)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", project.Shorten(dir), err))
		}
		return worktrees
	})
	if cfg.Zoxide {
		ranking, err := zoxide.List()
		if err != nil {
			warnings = append(warnings, err.Error())
		}
		project.Sort(projects, ranking)
	}
	return projects, warnings
}

func printEntries() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	entries, _, err := listEntries(cfg)
	if err != nil {
		return err
	}
	fmt.Print(picker.Format(entries))
	return nil
}

func printProjects() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	projects, _ := listProjects(cfg)
	for _, p := range projects {
		if !strings.ContainsAny(p.Name+p.Dir, "\t\n") {
			fmt.Printf("%s\t%s\n", p.Name, p.Dir)
		}
	}
	return nil
}

func printPreview(key string) error {
	id, dir, err := picker.ParseKey(key)
	if err != nil {
		return err
	}
	show, target := preview.Project, dir
	if id != "" {
		show, target = preview.Session, id
	}
	text, err := show(target)
	if err != nil {
		return err
	}
	fmt.Println(text)
	return nil
}

// kill ends the session of a picker entry and prints what fzf does next.
func kill(key string) error {
	id, _, err := picker.ParseKey(key)
	if err != nil || id == "" {
		return nil // an empty list or a project
	}
	if tmux.Inside() {
		// killing it would close the picker and could detach the client
		if current, err := tmux.CurrentID(); err != nil || current == id {
			fmt.Print(picker.MessageAction("can't kill the current session"))
			return nil
		}
	}
	if err := tmux.Kill(id); err != nil {
		fmt.Print(picker.MessageAction(err.Error()))
		return nil
	}
	action, err := picker.ReloadAction()
	fmt.Print(action)
	return err
}

// openArg opens a directory or, if there is none, clones a repository.
func openArg(arg string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if _, err := os.Stat(arg); err != nil {
		if url, name, ok := git.ParseURL(arg); ok {
			return clone(url, name, cfg)
		}
	}
	return openDir(arg, cfg)
}

// create asks for confirmation and creates a project in the first source.
func create(name string, cfg *config.Config) error {
	dir, err := project.NewDir(cfg.Sources, name)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dir); err == nil {
		return openDir(dir, cfg)
	}
	ok, err := confirm(fmt.Sprintf("Create %s?", project.Shorten(dir)))
	if err != nil {
		return err
	}
	if !ok {
		return picker.ErrCancelled
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	return openDir(dir, cfg)
}

func confirm(question string) (bool, error) {
	fmt.Fprint(os.Stderr, question, " [y/N] ")
	in := bufio.NewScanner(os.Stdin)
	in.Scan()
	answer := strings.ToLower(strings.TrimSpace(in.Text()))
	return answer == "y" || answer == "yes", in.Err()
}

// clone clones a repository into the first source, unless it is already there.
func clone(url, name string, cfg *config.Config) error {
	dir, err := project.NewDir(cfg.Sources, name)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dir); err == nil {
		if !git.IsCloneOf(dir, url) {
			return fmt.Errorf("%s already exists and isn't a clone of %s", project.Shorten(dir), url)
		}
	} else if err := git.Clone(url, dir); err != nil {
		return err
	}
	return openDir(dir, cfg)
}

func openDir(arg string, cfg *config.Config) error {
	dir, err := project.Resolve(arg)
	if err != nil {
		return err
	}
	var warning string
	id, err := session.Ensure(dir, func() (windows []tmux.Window) {
		windows, warning = cfg.WindowsFor(dir, git.MainWorktree(dir))
		return windows
	})
	if err != nil {
		return err
	}
	if cfg.Zoxide {
		if err := zoxide.Add(dir); err != nil && warning == "" {
			warning = err.Error()
		}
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
