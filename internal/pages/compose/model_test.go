package compose

import (
	"reflect"
	"testing"

	"github.com/rudraditya21/dockui/internal/types"
)

func TestFilteredProjectsSearchStatusAndSort(t *testing.T) {
	projects := []types.Project{
		{Name: "z-api", Status: "running(2)"},
		{Name: "a-api", Status: "exited(1)"},
		{Name: "b-api", Status: "running(1)"},
	}

	got := FilteredProjects(projects, State{
		Search:       SearchState{Query: "API"},
		StatusFilter: "running",
		SortMode:     "name",
	})
	want := []string{"b-api", "z-api"}
	if names := projectNames(got); !reflect.DeepEqual(names, want) {
		t.Fatalf("filtered project names = %#v, want %#v", names, want)
	}
}

func projectNames(projects []types.Project) []string {
	names := make([]string, 0, len(projects))
	for _, project := range projects {
		names = append(names, project.Name)
	}
	return names
}
