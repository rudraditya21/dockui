package volume

import (
	"slices"
	"sort"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

func FilteredVolumes(volumes []docker.Volume, state State) []docker.Volume {
	filtered := make([]docker.Volume, 0, len(volumes))
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	scopeFilter := strings.TrimSpace(state.ScopeFilter)

	for _, volume := range volumes {
		if scopeFilter != "" && !strings.EqualFold(strings.TrimSpace(volume.Scope), scopeFilter) {
			continue
		}
		if query != "" && !matchesVolumeQuery(volume, query) {
			continue
		}
		filtered = append(filtered, volume)
	}

	sortVolumes(filtered, state.SortMode)
	return filtered
}

func FilterSummary(state State) string {
	scope := state.ScopeFilter
	if strings.TrimSpace(scope) == "" {
		scope = "all"
	}

	return "Scope: " + scope + " | Sort: " + SortLabel(state.SortMode)
}

func SortLabel(mode string) string {
	switch mode {
	case "driver":
		return "driver"
	case "created":
		return "created"
	case "size":
		return "size"
	default:
		return "name"
	}
}

func NextSortMode(current string) string {
	order := []string{"name", "driver", "created", "size"}
	index := slices.Index(order, strings.TrimSpace(current))
	if index == -1 {
		return order[0]
	}

	return order[(index+1)%len(order)]
}

func NextScopeFilter(current string, volumes []docker.Volume) string {
	options := []string{""}
	options = append(options, volumeScopes(volumes)...)

	index := slices.Index(options, strings.TrimSpace(current))
	if index == -1 {
		return options[0]
	}

	return options[(index+1)%len(options)]
}

func matchesVolumeQuery(volume docker.Volume, query string) bool {
	values := []string{
		volume.Name,
		volume.Driver,
		volume.Scope,
		volume.Mountpoint,
		volume.AttachedContainers,
		volume.Labels,
		volume.UsageSource,
		volume.Size,
	}

	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}

	return false
}

func volumeScopes(volumes []docker.Volume) []string {
	set := make(map[string]struct{})
	for _, volume := range volumes {
		scope := strings.TrimSpace(volume.Scope)
		if scope == "" {
			continue
		}
		set[scope] = struct{}{}
	}

	scopes := make([]string, 0, len(set))
	for scope := range set {
		scopes = append(scopes, scope)
	}
	sort.Strings(scopes)
	return scopes
}

func sortVolumes(volumes []docker.Volume, mode string) {
	sort.SliceStable(volumes, func(i, j int) bool {
		left := volumes[i]
		right := volumes[j]

		switch strings.TrimSpace(mode) {
		case "driver":
			if !strings.EqualFold(left.Driver, right.Driver) {
				return strings.ToLower(left.Driver) < strings.ToLower(right.Driver)
			}
		case "created":
			if left.CreatedAt != right.CreatedAt {
				return left.CreatedAt < right.CreatedAt
			}
		case "size":
			if left.Size != right.Size {
				return left.Size < right.Size
			}
		default:
			if !strings.EqualFold(left.Name, right.Name) {
				return strings.ToLower(left.Name) < strings.ToLower(right.Name)
			}
		}

		return strings.ToLower(left.Name) < strings.ToLower(right.Name)
	})
}
