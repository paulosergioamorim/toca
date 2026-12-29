package picker

import (
	"slices"
	"testing"

	"github.com/paulosergioamorim/toca/internal/tmux"
)

func TestEntries(t *testing.T) {
	sessions := []tmux.Session{
		{ID: "$1", Name: "api", Dir: "/p/api"},
		{ID: "$2", Name: "notes", Path: "/n"},
	}
	got := Entries(sessions, []string{"/p/api", "/p/web"}, "$1")
	want := []Entry{
		{"$2", "notes", "/n"},
		{"$1", "api", "/p/api"},
		{"", "web", "/p/web"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
