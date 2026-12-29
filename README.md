# toca

Open or resume a tmux session for a project.

## Usage

- `toca`: pick from a list. Open sessions come first, marked with `●`, followed by the projects in the configured sources (`~/programs` by default).
- `toca <dir>`: open or resume the session of a directory.
- `toca <repo>`: clone a repository into the first source and open it. Accepts `github.com/user/repo`, URLs and `git@host:user/repo`. If it is already there, just open it.
- `toca -`: go back to the previous session. Outside tmux, attach to the most recent one.

In the list:

- The preview shows the screen of a session, or the git state of a project.
- `ctrl-x` kills the selected session, except the current one.
- `enter` opens the selected line. If nothing matches, it does the same as `ctrl-t`.
- `ctrl-t` creates a project with the typed name in the first source, after confirmation, even if other names match.
- Git worktrees appear as `project/worktree`, each with its own session. They use the windows configured for their project.

Two projects with the same folder name get separate sessions: `api` and `work_api`.

## Config

Optional, in `~/.config/toca/config.toml`:

```toml
# directories that contain projects; ~/work/* looks inside each directory of ~/work
sources = ["~/programs", "~/work/*"]

# sort projects by use with zoxide, and count the ones opened with toca (default: false)
zoxide = true

# windows of new sessions; "run" is typed into the shell, and both fields are optional
windows = [
  { name = "editor", run = "nvim" },
  { name = "shell" },
]

# projects with at least one of the markers, which can be patterns such as "*.csproj"
[language.go]
markers = ["go.mod"]
windows = [
  { name = "editor", run = "nvim" },
  { name = "test", run = "go test ./..." },
]

[project."~/programs/toca"]
windows = [
  { name = "editor", run = "nvim main.go" },
]
```

New and cloned projects go to the first source that isn't a pattern.

The most specific list is used as a whole: project, then language, then the default. A project that matches several languages gets the default windows and a warning.

Windows are only set up when a session is created, not when it is resumed.

## Install

Requires Go (to build), `tmux` and `fzf`. `git` is needed for worktrees, cloning and the preview.

```sh
go install .
```

For completion of project names in zsh, add to `.zshrc`, after `compinit`:

```zsh
source <(toca --zsh)
```

To open it in a popup from any tmux pane, add to `tmux.conf`:

```tmux
bind f display-popup -E -w 80% -h 70% toca
```
