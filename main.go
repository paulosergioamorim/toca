// Command toca opens or resumes a tmux session for a project.
package main

import (
	"bufio"
	"cmp"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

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
  toca                pick an open session or a project
  toca <dir>          open or resume the session of a directory
  toca <repo>         clone a repository and open it, e.g. github.com/user/repo
  toca -              go back to the previous session
  toca -d <dir|repo>  create the session without showing it, and print its ID
  toca --check        validate the config
  toca --check <dir>  show the windows of a new session in a directory
  toca --projects     print the name and directory of each project
  toca --zsh          print the zsh completion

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
		switch args[0] {
		case "-d":
			return prepare(args[1])
		case "--check":
			return checkDir(args[1])
		// called by fzf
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
	case arg == "--check":
		return check()
	case arg == "-d":
		return fmt.Errorf("-d needs a directory or repository\n%s", usage)
	case arg == "--projects": // also called by the completion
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

// printProjects prints the name and directory of each project: in columns on a
// terminal, else separated by a tab for scripts.
func printProjects() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	projects, _ := listProjects(cfg)
	projects = slices.DeleteFunc(projects, func(p project.Project) bool {
		return strings.ContainsAny(p.Name+p.Dir, "\t\n")
	})
	width, separator := 0, "\t"
	if isTerminal(os.Stdout) {
		separator = "  "
		for _, p := range projects {
			width = max(width, utf8.RuneCountInString(p.Name))
		}
	}
	for _, p := range projects {
		fmt.Printf("%-*s%s%s\n", width, p.Name, separator, p.Dir)
	}
	return nil
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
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

// check validates the config and reports what it finds.
func check() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.File == "" {
		fmt.Println("no config file, using the defaults")
	} else {
		fmt.Printf("%s: ok\n", project.Shorten(cfg.File))
	}
	projects, warnings := listProjects(cfg)
	for _, w := range warnings {
		fmt.Println("warning:", w)
	}
	fmt.Println("projects found:", len(projects))
	return nil
}

// checkDir shows the windows that a new session in a directory would have.
func checkDir(arg string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dir, err := project.Resolve(arg)
	if err != nil {
		return err
	}
	selected := cfg.WindowsFor(dir, git.MainWorktree(dir))
	if selected.Warning != "" {
		fmt.Println("warning:", selected.Warning)
	}
	fmt.Printf("windows from %s:\n", selected.Origin)
	if len(selected.Windows) == 0 {
		fmt.Println("  one with a shell")
	}
	for _, w := range selected.Windows {
		fmt.Printf("  %s: %s\n", cmp.Or(w.Name, "(unnamed)"), cmp.Or(w.Run, "(shell)"))
	}
	return nil
}

// openArg opens a directory or repository.
func openArg(arg string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dir, err := locate(arg, cfg)
	if err != nil {
		return err
	}
	return openDir(dir, cfg)
}

// prepare creates the session of a directory or repository if needed and
// prints its ID, without showing it.
func prepare(arg string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dir, err := locate(arg, cfg)
	if err != nil {
		return err
	}
	id, warning, err := ensure(dir, cfg)
	if err != nil {
		return err
	}
	if warning != "" {
		fmt.Fprintln(os.Stderr, "warning:", warning)
	}
	fmt.Println(id)
	return nil
}

// locate returns the directory that arg refers to, cloning it if it is a
// repository address.
func locate(arg string, cfg *config.Config) (string, error) {
	if _, err := os.Stat(arg); err != nil {
		if url, name, ok := git.ParseURL(arg); ok {
			return clone(url, name, cfg)
		}
	}
	return project.Resolve(arg)
}

// clone clones a repository into the first source, unless it is already there,
// and returns its directory.
func clone(url, name string, cfg *config.Config) (string, error) {
	dir, err := project.NewDir(cfg.Sources, name)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(dir); err == nil {
		if !git.IsCloneOf(dir, url) {
			return "", fmt.Errorf("%s already exists and isn't a clone of %s", project.Shorten(dir), url)
		}
	} else if err := git.Clone(url, dir); err != nil {
		return "", err
	}
	return project.Resolve(dir)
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

// openDir shows the session of a directory, creating it if needed.
func openDir(arg string, cfg *config.Config) error {
	dir, err := project.Resolve(arg)
	if err != nil {
		return err
	}
	id, warning, err := ensure(dir, cfg)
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

// ensure returns the session of a directory, creating it if needed.
func ensure(dir string, cfg *config.Config) (id, warning string, err error) {
	id, err = session.Ensure(dir, func() []tmux.Window {
		selected := cfg.WindowsFor(dir, git.MainWorktree(dir))
		warning = selected.Warning
		return selected.Windows
	})
	return id, warning, err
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
