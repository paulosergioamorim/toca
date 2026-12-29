package session

import (
	"slices"
	"testing"

	"github.com/paulosergioamorim/toca/internal/tmux"
)

func TestCandidateNames(t *testing.T) {
	got := candidateNames("/home/me/my.api")
	want := []string{"my_api", "me_my_api", "home_me_my_api"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestFind(t *testing.T) {
	const dir = "/h/work/api"
	tests := []struct {
		name     string
		dir      string
		sessions []tmux.Session
		wantID   string
		wantName string
	}{
		{"no sessions", dir, nil, "", "api"},
		{"tagged", dir, []tmux.Session{{ID: "$1", Name: "renamed", Dir: dir}}, "$1", ""},
		{"name taken by another project", dir,
			[]tmux.Session{{ID: "$1", Name: "api", Dir: "/h/programs/api"}}, "", "work_api"},
		{"restored in a subdirectory", dir,
			[]tmux.Session{{ID: "$1", Name: "api", Path: dir + "/cmd"}}, "$1", ""},
		{"restored in an unrelated directory", dir,
			[]tmux.Session{{ID: "$1", Name: "api", Path: "/h"}}, "$1", ""},
		{"restored session of another project", dir,
			[]tmux.Session{{ID: "$1", Name: "api", Path: "/h/programs/api"}}, "", "work_api"},
		{"restored with the long name while the short one is free", dir,
			[]tmux.Session{{ID: "$1", Name: "work_api", Path: dir}}, "$1", ""},
		{"names equal after sanitizing", "/a.b",
			[]tmux.Session{{ID: "$1", Name: "a_b", Dir: "/a_b"}}, "", "a_b_2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, name := Find(tt.dir, tt.sessions)
			id := ""
			if found != nil {
				id = found.ID
			}
			if id != tt.wantID || name != tt.wantName {
				t.Errorf("got (%q, %q), want (%q, %q)", id, name, tt.wantID, tt.wantName)
			}
		})
	}
}
