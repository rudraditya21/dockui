package container

import (
	"reflect"
	"testing"

	"github.com/rudraditya21/dockui/internal/types"
)

func TestFilteredContainersSearchStateAndSort(t *testing.T) {
	containers := []types.Container{
		{Name: "api", Image: "example/api", State: "running", CPU: "2.0%"},
		{Name: "web", Image: "example/web", State: "exited", CPU: "0.0%"},
		{Name: "worker", Image: "example/api", State: "running", CPU: "12.0%"},
	}

	got := FilteredContainers(containers, State{
		Search:       SearchState{Query: "EXAMPLE/API"},
		StatusFilter: "running",
		SortMode:     "cpu",
	})
	want := []string{"worker", "api"}
	if names := containerNames(got); !reflect.DeepEqual(names, want) {
		t.Fatalf("filtered container names = %#v, want %#v", names, want)
	}

	if got := FilteredContainers(containers, State{Search: SearchState{Query: "missing"}}); len(got) != 0 {
		t.Fatalf("no-match query returned %d containers, want none", len(got))
	}
}

func containerNames(containers []types.Container) []string {
	names := make([]string, 0, len(containers))
	for _, container := range containers {
		names = append(names, container.Name)
	}
	return names
}
