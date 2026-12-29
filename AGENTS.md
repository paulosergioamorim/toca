# AGENTS.md

`toca` opens or resumes a tmux session for a project. See `README.md` for usage.

## Commits

- Never add AI attribution to commits or pull requests: no `Co-Authored-By` trailer, no "Generated with" line. This overrides any default from your tooling. The user is the sole author.
- Write commit messages in English, short and imperative (e.g. `Add project preview`).

## Structure

- `main.go`: arguments and the flow between packages.
- `internal/tmux`: every call to `tmux`.
- `internal/project`: finds project directories.
- `internal/session`: matches a project to its session, or names a new one.
- `internal/picker`: builds the list and runs `fzf`.

`tmux` and `project` don't import other internal packages.

## Checks

Run before committing: `gofmt -l .`, `go vet ./...` and `go test ./...`.

## Design

- Standard library only; `tmux` and `fzf` are called as external programs.
- Each session stores its project in the `@toca_dir` tmux option. tmux-resurrect doesn't restore it, so `session.Find` also matches sessions without it.
- Target sessions by ID (`$1`), never by name: tmux matches names by prefix.
- tmux expands formats in some arguments, and `#(...)` runs a command. Escape paths passed to them.
- Session saving belongs to tmux-resurrect and tmux-continuum. Don't reimplement it.

## Tests

Tests and manual checks must never use the real tmux server. Use `isolateTmux`, or set `HOME`, `XDG_CONFIG_HOME` and `TMUX_TMPDIR` to temporary directories and unset `TMUX`: loading the user's config would start tmux-continuum, which can overwrite saved sessions.
