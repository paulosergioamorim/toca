# AGENTS.md

`toca` opens or resumes a tmux session for a project. See `README.md` for usage. Keep its translation, `README.pt-BR.md`, in sync.

## Commits

- Never add AI attribution to commits or pull requests: no `Co-Authored-By` trailer, no "Generated with" line. This overrides any default from your tooling. The user is the sole author.
- Write commit messages in English, short and imperative (e.g. `Add project preview`).

## Structure

- `main.go`: arguments and the flow between packages.
- `internal/config`: reads `config.toml` and chooses the windows of a new session.
- `internal/tmux`: every call to `tmux`.
- `internal/project`: finds project directories and checks their marker files.
- `internal/session`: matches a project to its session, or names a new one.
- `internal/picker`: builds the list and runs `fzf`, which calls `toca` back with `--preview`, `--new`, `--kill` and `--list`.
- `internal/preview`: text shown next to the selected entry.
- `internal/git`: every call to `git`.
- `internal/zoxide`: every call to `zoxide`.
- `skills/toca/SKILL.md`: teaches AI agents to configure and use `toca`. Update it when the config or the commands it mentions change.
- `completion.zsh`: printed by `toca --zsh`; it calls `toca --projects`.

`tmux`, `project`, `git` and `zoxide` don't import other internal packages.

## Checks

Run before committing: `gofmt -l .`, `go vet ./...` and `go test ./...`.

## Design

- Standard library only, except `github.com/BurntSushi/toml` for the config; `tmux`, `fzf`, `git` and `zoxide` are called as external programs. `zoxide` is optional and only used if enabled in the config.
- Each session stores its project in the `@toca_dir` tmux option. tmux-resurrect doesn't restore it, so `session.Find` also matches sessions without it.
- Target sessions by ID (`$1`), never by name: tmux matches names by prefix.
- tmux expands formats in some arguments, and `#(...)` runs a command. Escape paths passed to them.
- Windows are only set up when a session is created. Resuming never changes them.
- Never read config from inside a project: opening a cloned repository could run its commands.
- Session saving belongs to tmux-resurrect and tmux-continuum. Don't reimplement it.

## Tests

Tests and manual checks must never use the real tmux server. Use `isolateTmux`, or set `HOME`, `XDG_CONFIG_HOME` and `TMUX_TMPDIR` to temporary directories and unset `TMUX`: loading the user's config would start tmux-continuum, which can overwrite saved sessions.
