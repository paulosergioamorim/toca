# toca

Open or resume a tmux session for a project.

## Usage

- `toca`: pick from a list. Open sessions come first, marked with `●`, followed by the projects in `~/programs`.
- `toca <dir>`: open or resume the session of a directory.
- `toca -`: go back to the previous session. Outside tmux, attach to the most recent one.

Two projects with the same folder name get separate sessions: `api` and `work_api`.

## Install

Requires Go (to build), `tmux` and `fzf`.

```sh
go install .
```

To open it in a popup from any tmux pane, add to `tmux.conf`:

```tmux
bind f display-popup -E -w 80% -h 70% toca
```
