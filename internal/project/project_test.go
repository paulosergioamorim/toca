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
