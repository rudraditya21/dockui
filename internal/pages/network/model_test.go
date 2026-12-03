package network

import (
	"reflect"
	"testing"

	"github.com/rudraditya21/dockui/internal/types"
)

func TestFilteredNetworksGroupsAndFilters(t *testing.T) {
	networks := []types.Network{
		{Name: "custom-z", Driver: "bridge", Scope: "local"},
		{Name: "bridge", Driver: "bridge", Scope: "local"},
		{Name: "custom-a", Driver: "overlay", Scope: "swarm"},
	}

	got := FilteredNetworks(networks, State{TypeFilter: "user", Search: SearchState{Query: "OVERLAY"}})
	if len(got) != 1 || got[0].Name != "custom-a" {
		t.Fatalf("filtered networks = %#v, want only custom-a", got)
	}

	got = FilteredNetworks(networks, State{})
	want := []string{"bridge", "custom-a", "custom-z"}
	if names := networkNames(got); !reflect.DeepEqual(names, want) {
		t.Fatalf("network order = %#v, want %#v", names, want)
	}
}

func networkNames(networks []types.Network) []string {
	names := make([]string, 0, len(networks))
	for _, network := range networks {
		names = append(names, network.Name)
	}
	return names
}
