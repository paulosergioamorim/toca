package git

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseURL(t *testing.T) {
	tests := []struct{ arg, url, name string }{
		{"github.com/user/repo", "https://github.com/user/repo", "repo"},
		{"gitlab.com/group/sub/repo.git/", "https://gitlab.com/group/sub/repo.git/", "repo"},
		{"https://github.com/user/my.repo.git", "https://github.com/user/my.repo.git", "my.repo"},
		{"git@github.com:user/repo.git", "git@github.com:user/repo.git", "repo"},
		{"git@host:repo", "git@host:repo", "repo"},
		{"api", "", ""},
		{"work/api", "", ""},
		{"./github.com/user/repo", "", ""},
		{"~/programs/api", "", ""},
		{"github.com/user", "", ""},
		{"https://host/..", "", ""},
	}
	for _, tt := range tests {
		url, name, ok := ParseURL(tt.arg)
		if url != tt.url || name != tt.name || ok != (tt.url != "") {
			t.Errorf("%s: got (%q, %q, %v), want (%q, %q)", tt.arg, url, name, ok, tt.url, tt.name)
		}
	}
}

func TestNormalizeURL(t *testing.T) {
	for _, url := range []string{
		"https://github.com/User/repo", "https://token@github.com/user/repo.git/",
		"git@github.com:user/repo.git", "ssh://git@github.com/user/repo",
	} {
		if got := normalizeURL(url); got != "github.com/user/repo" {
			t.Errorf("%s: got %q", url, got)
		}
	}
}

func TestRepository(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	main, linked, clone := root+"/main", root+"/li nked", root+"/clone"
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", main)
	if _, err := Summary(main); err != nil {
		t.Errorf("without commits: %v", err)
	}
	git("-C", main, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "First commit")

	if got, err := Worktrees(main); err != nil || got != nil {
		t.Errorf("without worktrees: got %q, %v", got, err)
	}
	git("-C", main, "worktree", "add", "-q", "--detach", linked)
	if got, err := Worktrees(main); err != nil || !slices.Equal(got, []string{linked}) {
		t.Errorf("got worktrees %q, %v; want %q", got, err, linked)
	}
	if got := MainWorktree(linked); got != main {
		t.Errorf("got main worktree %q, want %q", got, main)
	}
	if got := MainWorktree(main); got != "" {
		t.Errorf("main worktree: got %q, want none", got)
	}
	if got, err := Summary(linked); err != nil || !strings.Contains(got, "First commit") {
		t.Errorf("got summary %q, %v", got, err)
	}

	url := "file://" + main
	if err := Clone(url, clone); err != nil {
		t.Fatal(err)
	}
	if !IsCloneOf(clone, url) || IsCloneOf(clone, url+"2") || IsCloneOf(main, url) {
		t.Error("IsCloneOf doesn't match only the origin")
	}
}
