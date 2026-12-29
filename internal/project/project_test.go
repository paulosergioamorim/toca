package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestList(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"programs/a", "programs/b", "work/x/api", "work/y/web", "work/.git/hooks"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "work/notes"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got, warnings := List([]string{
		root + "/programs", root + "/missing", root + "/work/*", root + "/none*", root + "/work/x",
	})
	want := []string{root + "/programs/a", root + "/programs/b", root + "/work/x/api", root + "/work/y/web"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if len(warnings) != 2 {
		t.Errorf("got warnings %q, want one for missing and one for none*", warnings)
	}
}

func TestWorktreesAndSort(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	api, web, fix, old := root+"/api", root+"/web", root+"/api/trees/fix", root+"/old"
	for _, dir := range []string{fix, web + "/src", old} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	projects := WithWorktrees([]string{api, old, web}, func(dir string) []string {
		if dir == api {
			return []string{fix, web, root + "/deleted"}
		}
		return nil
	})
	want := []Project{{"api", api}, {"api/fix", fix}, {"old", old}, {"web", web}}
	if !slices.Equal(projects, want) {
		t.Errorf("got %v, want %v", projects, want)
	}

	Sort(projects, []string{"/", web + "/src", root + "/gone", fix, web})
	want = []Project{{"web", web}, {"api/fix", fix}, {"api", api}, {"old", old}}
	if !slices.Equal(projects, want) {
		t.Errorf("sorted: got %v, want %v", projects, want)
	}
}

func TestNewDir(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := NewDir([]string{root + "/*", root}, "app"); err != nil || got != root+"/app" {
		t.Errorf("got %q, %v", got, err)
	}
	for _, name := range []string{"..", "a/b"} {
		if _, err := NewDir([]string{root}, name); err == nil {
			t.Errorf("%q: want an error", name)
		}
	}
	if _, err := NewDir([]string{root + "/*"}, "app"); err == nil {
		t.Error("only patterns: want an error")
	}
	if _, err := NewDir([]string{root + "/missing", root}, "app"); err == nil {
		t.Error("missing first source: want an error")
	}
}
