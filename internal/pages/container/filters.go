package container

import (
	"slices"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

var statusPriority = []string{
	"running",
	"healthy",
	"unhealthy",
	"paused",
	"restarting",
	"created",
	"exited",
	"dead",
	"unknown",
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

func NextStatusFilter(current string, containers []docker.Container) string {
	options := availableStatusFilters(containers)
	current = strings.ToLower(strings.TrimSpace(current))
	for i, value := range options {
		if value == current {
			return options[(i+1)%len(options)]
		}
	}

	return options[0]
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

func availableStatusFilters(containers []docker.Container) []string {
	seen := make(map[string]struct{}, len(containers))
	available := []string{""}

	for _, state := range statusPriority {
		for _, container := range containers {
			label := StateLabel(container)
			if label != state {
				continue
			}
			if _, ok := seen[label]; ok {
				break
			}

			available = append(available, label)
			seen[label] = struct{}{}
			break
		}
	}

	extra := make([]string, 0)
	for _, container := range containers {
		label := StateLabel(container)
		if label == "" {
			continue
		}
		if _, ok := seen[label]; ok {
			continue
		}

		extra = append(extra, label)
		seen[label] = struct{}{}
	}

	slices.Sort(extra)
	return append(available, extra...)
}
