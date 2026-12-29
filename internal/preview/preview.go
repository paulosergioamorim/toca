// Package preview describes a session or project for the picker.
package preview

import (
	"os"
	"strconv"
	"strings"

	"github.com/paulosergioamorim/toca/internal/git"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

// Session returns the windows of a session and what its active pane shows.
func Session(id string) (string, error) {
	windows, err := tmux.Windows(id)
	if err != nil {
		return "", err
	}
	screen, err := tmux.Capture(id)
	if err != nil {
		return "", err
	}
	height, _ := strconv.Atoi(os.Getenv("FZF_PREVIEW_LINES"))
	return strings.Join(windows, "  ") + "\n\n" + tail(screen, height-2), nil
}

// Project returns the git state of a project, or its files if it isn't a
// repository.
func Project(dir string) (string, error) {
	if git.IsRepo(dir) {
		return git.Summary(dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(e.Name())
		if e.IsDir() {
			b.WriteByte('/')
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// tail returns the last n lines of a screen, without the blank ones at the
// end. All lines are kept if n isn't positive.
func tail(screen string, n int) string {
	lines := strings.Split(strings.TrimRight(screen, " \n"), "\n")
	if n > 0 && len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
