package network

import (
	"slices"
	"sort"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

func FilteredNetworks(networks []docker.Network, state State) []docker.Network {
	system := make([]docker.Network, 0, len(networks))
	user := make([]docker.Network, 0, len(networks))
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	typeFilter := strings.TrimSpace(state.TypeFilter)

	for _, network := range networks {
		isSystem := IsSystemNetwork(network)
		if typeFilter == "system" && !isSystem {
			continue
		}
		if typeFilter == "user" && isSystem {
			continue
		}
		if query != "" && !matchesNetworkQuery(network, query) {
			continue
		}

		if isSystem {
			system = append(system, network)
			continue
		}

		user = append(user, network)
	}

	sortNetworks(system, state.SortMode)
	sortNetworks(user, state.SortMode)

	ordered := make([]docker.Network, 0, len(system)+len(user))
	ordered = append(ordered, system...)
	ordered = append(ordered, user...)
	return ordered
}

func FilterSummary(state State) string {
	filter := state.TypeFilter
	if strings.TrimSpace(filter) == "" {
		filter = "all"
	}

	return "Type: " + filter + " | Sort: " + SortLabel(state.SortMode)
}

func SortLabel(mode string) string {
	switch mode {
	case "driver":
		return "driver"
	case "scope":
		return "scope"
	default:
		return "name"
	}
}

func NextSortMode(current string) string {
	order := []string{"name", "driver", "scope"}
	index := slices.Index(order, strings.TrimSpace(current))
	if index == -1 {
		return order[0]
	}

	return order[(index+1)%len(order)]
}

func NextTypeFilter(current string) string {
	order := []string{"", "system", "user"}
	index := slices.Index(order, strings.TrimSpace(current))
	if index == -1 {
		return order[0]
	}

	return order[(index+1)%len(order)]
}

func matchesNetworkQuery(network docker.Network, query string) bool {
	values := []string{
		network.Name,
		network.Driver,
		network.Scope,
		networkTypeLabel(network),
	}

	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}

	return false
}

func sortNetworks(networks []docker.Network, mode string) {
	sort.SliceStable(networks, func(i, j int) bool {
		left := networks[i]
		right := networks[j]

		switch strings.TrimSpace(mode) {
		case "driver":
			if !strings.EqualFold(left.Driver, right.Driver) {
				return strings.ToLower(left.Driver) < strings.ToLower(right.Driver)
			}
		case "scope":
			if !strings.EqualFold(left.Scope, right.Scope) {
				return strings.ToLower(left.Scope) < strings.ToLower(right.Scope)
			}
		default:
			if !strings.EqualFold(left.Name, right.Name) {
				return strings.ToLower(left.Name) < strings.ToLower(right.Name)
			}
		}

		return strings.ToLower(left.Name) < strings.ToLower(right.Name)
	})
}

func IsSystemNetwork(network docker.Network) bool {
	switch network.Name {
	case "bridge", "host", "none":
		return true
	default:
		return false
	}
}
