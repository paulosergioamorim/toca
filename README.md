# toca

English | [Português](README.pt-BR.md)

Open or resume a tmux session for a project.

`toca` lists your open sessions and your projects in `fzf`. Pick one, and it takes you to its session, creating it with the windows you configured if it doesn't exist yet.

It was inspired by ThePrimeagen's [tmux-sessionizer](https://github.com/ThePrimeagen/tmux-sessionizer).

## Features

- One session per project, even for projects with the same folder name.
- Projects from several directories, plus their git worktrees.
- Startup windows by default, by language or by project.
- Preview of what a session shows, or of the git state of a project.
- Create projects, clone repositories and kill sessions.
- Optional sorting by use with `zoxide`.
- Works inside and outside tmux, and in a tmux popup.
- Recognizes sessions restored by tmux-resurrect.

## Requirements

- [Go](https://go.dev/dl/) 1.27 or later, only to build
- [tmux](https://github.com/tmux/tmux)
- [fzf](https://github.com/junegunn/fzf) 0.63 or later
- [git](https://git-scm.com), for worktrees, cloning and the preview
- [zoxide](https://github.com/ajeetdsouza/zoxide), optional

## Install

### With `go install`

```sh
go install github.com/paulosergioamorim/toca@latest
```

### From a clone

```sh
git clone https://github.com/paulosergioamorim/toca
cd toca
go install .
```

Both put the binary in `$(go env GOPATH)/bin`, usually `~/go/bin`, unless `GOBIN` is set. That directory must be in your `PATH`:

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Build only

To get the binary without installing it, run in the clone:

```sh
go build
```

This creates `./toca`, which you can move to any directory in your `PATH`:

```sh
mkdir -p ~/.local/bin
mv toca ~/.local/bin/
```

## Setup

All of them are optional.

### zsh completion

Add to `.zshrc`, after `compinit`:

```zsh
source <(toca --zsh)
```

`toca we<Tab>` then completes to the path of the project `web`, from any directory.

### tmux popup

To open `toca` with `prefix f` from any pane, add to `tmux.conf`:

```tmux
bind f display-popup -E -w 80% -h 70% toca
```

tmux must find `toca` in its own `PATH`. If it doesn't, use the full path of the binary.

### AI agents

The [skill](skills/toca/SKILL.md) teaches an agent to write your config and to open, prepare or inspect sessions. For Claude Code, run in the clone:

```sh
mkdir -p ~/.claude/skills
cp -r skills/toca ~/.claude/skills/
```

For other agents that read `SKILL.md`, copy the folder to their skills directory.

## Usage

| Command | Action |
| --- | --- |
| `toca` | Pick an open session or a project. |
| `toca <dir>` | Open or resume the session of a directory. |
| `toca <repo>` | Clone a repository and open it. If it is already there, just open it. |
| `toca -` | Go back to the previous session. Outside tmux, attach to the most recent one. |
| `toca -d <dir>` | Create the session without showing it, and print its ID. Also accepts `<repo>`. |
| `toca --check` | Validate the config. |
| `toca --check <dir>` | Show the windows that a new session would have, and which part of the config they come from. |
| `toca --projects` | Print the name and directory of each project, separated by a tab when the output isn't a terminal. |
| `toca --zsh` | Print the zsh completion. |
| `toca --help` | Show the usage. |

`<repo>` can be `github.com/user/repo`, a URL or `git@host:user/repo`.

### Picker

Open sessions come first, marked with `●`, followed by the projects without one.

| Key | Action |
| --- | --- |
| `enter` | Open the selected line. If nothing matches, same as `ctrl-t`. |
| `ctrl-t` | Create a project with the typed name, after confirmation, even if other names match. |
| `ctrl-x` | Kill the selected session, without confirmation. The current one is protected. |
| `esc` | Leave. |

The other keys are the ones from `fzf`, such as `ctrl-n` and `ctrl-p` to move.

Git worktrees appear as `project/worktree`, each with its own session.

### Session names

A session has the name of its folder. If another project already uses it, the parent folder is added: `api` and `work_api`.

## Config

Optional, in `~/.config/toca/config.toml`. Without it, `toca` lists `~/programs` and opens sessions with a single window.

```toml
# directories that contain projects; ~/work/* looks inside each directory of ~/work
sources = ["~/programs", "~/work/*"]

# sort projects by use with zoxide, and count the ones opened with toca
zoxide = true

# windows of new sessions
windows = [
  { name = "editor", run = "nvim" },
  { name = "shell" },
]

# windows of the projects that contain at least one of the markers
[language.go]
markers = ["go.mod"]
windows = [
  { name = "editor", run = "nvim" },
  { name = "test", run = "go test ./..." },
]

# windows of a single project
[project."~/programs/toca"]
windows = [
  { name = "editor", run = "nvim main.go" },
]
```

| Key | Description | Default |
| --- | --- | --- |
| `sources` | Directories that contain projects. They start with `/` or `~/` and can be patterns. | `["~/programs"]` |
| `zoxide` | Sort projects by use with `zoxide`. | `false` |
| `windows` | Windows of new sessions. | one with a shell |
| `language.<name>` | `markers` and `windows` of a language. The name is up to you, and markers can be patterns such as `*.csproj`. | none |
| `project."<dir>"` | `windows` of a project. | none |

New and cloned projects go to the first source that isn't a pattern.

### Windows

- `name` and `run` are both optional. `run` is typed into the shell, so the window stays open when the command ends.
- The most specific list is used as a whole: project, then language, then the default.
- `windows = []` opens a single window with a shell.
- A project that matches several languages gets the default windows and a warning.
- Worktrees use the windows configured for their project.
- Windows are only set up when a session is created, not when it is resumed.

`toca` never reads config from inside a project. Still, commands such as `go test` or `pnpm dev` run code from the project, so be careful when opening repositories you don't trust.

## License

[MIT](LICENSE)
