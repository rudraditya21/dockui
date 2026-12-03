package volume

import (
	"reflect"
	"testing"

	"github.com/rudraditya21/dockui/internal/types"
)

func TestFilteredVolumesSearchScopeAndSort(t *testing.T) {
	volumes := []types.Volume{
		{Name: "db-data", Driver: "local", Scope: "local", Size: "20MiB"},
		{Name: "cache", Driver: "local", Scope: "global", Size: "2MiB"},
		{Name: "db-backup", Driver: "local", Scope: "local", Size: "5MiB"},
	}

	got := FilteredVolumes(volumes, State{
		Search:      SearchState{Query: "db-"},
		ScopeFilter: "local",
		SortMode:    "name",
	})
	want := []string{"db-backup", "db-data"}
	if names := volumeNames(got); !reflect.DeepEqual(names, want) {
		t.Fatalf("filtered volume names = %#v, want %#v", names, want)
	}
}

func volumeNames(volumes []types.Volume) []string {
	names := make([]string, 0, len(volumes))
	for _, volume := range volumes {
		names = append(names, volume.Name)
	}
	return names
}
