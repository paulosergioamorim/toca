package picker

import (
	"slices"
	"strings"
	"testing"

	"github.com/paulosergioamorim/toca/internal/project"
	"github.com/paulosergioamorim/toca/internal/tmux"
)

func TestEntries(t *testing.T) {
	sessions := []tmux.Session{
		{ID: "$1", Name: "api", Dir: "/p/api"},
		{ID: "$2", Name: "notes", Path: "/n"},
	}
	got := Entries(sessions, []project.Project{{Name: "api", Dir: "/p/api"}, {Name: "web", Dir: "/p/web"}}, "$1")
	want := []Entry{
		{"$2", "notes", "/n"},
		{"$1", "api", "/p/api"},
		{"", "web", "/p/web"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseChoice(t *testing.T) {
	const dir = "/p/a\tb\n'c' é"
	project := Format([]Entry{{Name: "a\tb\nc", Dir: dir}})
	if strings.Count(project, "\n") != 1 || strings.Count(project, "\t") != 2 {
		t.Errorf("the entry breaks the line format: %q", project)
	}
	tests := []struct {
		name, out string
		want      Choice
		ok        bool
	}{
		{"session", "ap\n" + Format([]Entry{{SessionID: "$3", Name: "api", Dir: "/p/api"}}), Choice{SessionID: "$3"}, true},
		{"project", "\n" + project, Choice{Dir: dir}, true},
		{"no match", "my app\n", Choice{New: "my app"}, true},
		{"new while something matches", "ap\nctrl-t\n" + project, Choice{New: "ap"}, true},
		{"new while nothing matches", "ap\nctrl-t\n", Choice{New: "ap"}, true},
		{"no match and no name", " \n", Choice{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseChoice(tt.out)
			if got != tt.want || (err == nil) != tt.ok {
				t.Errorf("got %+v, %v; want %+v, ok %v", got, err, tt.want, tt.ok)
			}
		})
	}
}
