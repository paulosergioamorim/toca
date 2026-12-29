// Package zoxide reads and updates zoxide's directory ranking.
package zoxide

import (
	"fmt"
	"os/exec"
	"strings"
)

// List returns the directories known to zoxide, best first.
func List() ([]string, error) {
	out, err := exec.Command("zoxide", "query", "--list").Output()
	if err != nil {
		return nil, fmt.Errorf("zoxide: %w", err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n"), nil
}

// Add records a visit to dir. Its shell hook misses the sessions that start
// there, since it only sees directory changes.
func Add(dir string) error {
	if err := exec.Command("zoxide", "add", "--", dir).Run(); err != nil {
		return fmt.Errorf("zoxide: %w", err)
	}
	return nil
}
