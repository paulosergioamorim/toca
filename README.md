# toca

Open or resume a tmux session for a project.

## Usage

- `toca`: pick from a list. Open sessions come first, marked with `●`, followed by the projects in the configured sources (`~/programs` by default).
- `toca <dir>`: open or resume the session of a directory.
- `toca -`: go back to the previous session. Outside tmux, attach to the most recent one.

Two projects with the same folder name get separate sessions: `api` and `work_api`.

## Config

Optional, in `~/.config/toca/config.toml`:

```toml
# directories that contain projects; ~/work/* looks inside each directory of ~/work
sources = ["~/programs", "~/work/*"]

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

The most specific list is used as a whole: project, then language, then the default. A project that matches several languages gets the default windows and a warning.

Windows are only set up when a session is created, not when it is resumed.

## Install

Requires Go (to build), `tmux` and `fzf`.

```sh
go install .
```

To open it in a popup from any tmux pane, add to `tmux.conf`:

```tmux
bind f display-popup -E -w 80% -h 70% toca
```
