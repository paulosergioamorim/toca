---
name: toca
description: toca, the tmux session manager for projects. Use to set up or debug its config.toml (sources, startup windows, languages), or to open, prepare or inspect the tmux session of one of the user's projects.
---

# toca

`toca` gives each project a tmux session and opens configured windows when it creates one. `toca --help` lists the commands. The plain `toca` picker needs a person at a terminal; use the commands below instead.

## Configure

The file is `~/.config/toca/config.toml` (or under `$XDG_CONFIG_HOME`).

```toml
sources = ["~/programs", "~/work/*"]  # parents of projects; absolute or ~/
zoxide = true                         # sort projects by use; default false

windows = [                           # default for new sessions
  { name = "editor", run = "nvim" },  # run is typed into the shell
  { name = "shell" },
]

[language.go]                         # the name is free
markers = ["go.mod"]                  # any match in the project root; globs work
windows = [{ name = "editor", run = "nvim" }, { name = "test", run = "go test ./..." }]

[project."~/programs/toca"]           # also applies to its worktrees
windows = []                          # a single window with a shell
```

The most specific list **replaces** the others whole: project, then language, then default. So repeat the editor window in every list that needs it. A project that matches two languages gets the default; settle it with a `[project]`.

1. Read the current file, and run `toca --projects` (name, tab, directory) to see what the sources find. Look at the root of the projects concerned for their real markers and commands.
2. Edit only what the request needs, keeping the user's comments and other entries.
3. Run `toca --check`, then `toca --check <dir>` for a project of each list you changed. Done when the first exits 0 without unexpected warnings and the second shows the intended windows.

`run` commands start by themselves in every new session, including in freshly cloned repositories. For commands that execute project code (`pnpm dev`, `go test`), tell the user so when you add them.

Changes reach new sessions only. An open session keeps its windows; offer the user to recreate it.

## Navigate

Find the directory with `toca --projects`. If several projects fit the name, ask which one.

- **Prepare or inspect, staying in the background (the default):** `toca -d <dir>` creates or finds the session and prints its ID, such as `$3`. Creating it runs the project's `run` commands; preview them with `toca --check <dir>`.
- **Take the user there, when they ask to open or go to a project:** `toca <dir>` switches their screen at once. It needs `$TMUX` to be set; otherwise use `-d` and give them `toca <dir>` to run.
- **Go back:** `toca -`, also only inside tmux.

`toca -d <repo>` also clones, from `github.com/user/repo` or a URL. Do it when the user asks for that repository.

With the ID, read a window through tmux. Single-quote the ID, since the shell expands `$3`:

```sh
tmux list-windows -t '$3' -F '#{window_id} #{window_name} #{pane_current_command}'
tmux capture-pane -p -t @7        # add -S -200 for scrollback
```

Target windows by ID (`@7`): tmux matches names by prefix. Right after creation, commands may still be starting, so capture again before you conclude anything.

Sessions hold the user's live work, so reading is the default. Send keys or kill a session only when the user asks for that action on that session.
