package container

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

var statusFilters = []string{
	"",
	"running",
	"exited",
	"paused",
	"created",
	"restarting",
	"unhealthy",
}

func FilteredContainers(containers []docker.Container, state State) []docker.Container {
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	statusFilter := strings.ToLower(strings.TrimSpace(state.StatusFilter))

	filtered := make([]docker.Container, 0, len(containers))
	for _, item := range containers {
		if statusFilter != "" && StateLabel(item) != statusFilter {
			continue
		}
		if query != "" && !matchesQuery(item, query) {
			continue
		}

		filtered = append(filtered, item)
	}

	applySort(filtered, state.SortMode)
	return filtered
}

func NextStatusFilter(current string) string {
	current = strings.ToLower(strings.TrimSpace(current))
	for i, value := range statusFilters {
		if value == current {
			return statusFilters[(i+1)%len(statusFilters)]
		}
	}

	return statusFilters[0]
}

func FilterSummary(state State) string {
	parts := make([]string, 0, 3)
	if query := strings.TrimSpace(state.Search.Query); query != "" {
		parts = append(parts, "Search: "+query)
	}
	if status := strings.TrimSpace(state.StatusFilter); status != "" {
		parts = append(parts, "State: "+strings.ToUpper(status))
	}
	parts = append(parts, "Sort: "+SortLabel(state.SortMode))

	if len(parts) == 1 && parts[0] == "Sort: default" {
		return "Filters: none | Sort: default"
	}

	return "Filters: " + strings.Join(parts, " | ")
}

func matchesQuery(container docker.Container, query string) bool {
	fields := []string{
		container.Name,
		container.Image,
		container.ID,
		container.Ports,
		container.State,
		container.Status,
		container.Networks,
	}

	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}

	return false
}
