package pages

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

var containerStatusFilters = []string{
	"",
	"running",
	"exited",
	"paused",
	"created",
	"restarting",
	"unhealthy",
}

func FilteredContainers(containers []docker.Container, state ContainerState) []docker.Container {
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	statusFilter := strings.ToLower(strings.TrimSpace(state.StatusFilter))
	if query == "" && statusFilter == "" {
		return containers
	}

	filtered := make([]docker.Container, 0, len(containers))
	for _, container := range containers {
		if statusFilter != "" && containerStateLabel(container) != statusFilter {
			continue
		}
		if query != "" && !matchesContainerQuery(container, query) {
			continue
		}

		filtered = append(filtered, container)
	}

	return filtered
}

func FilteredImages(images []docker.Image, state ImageState) []docker.Image {
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	if query == "" {
		return images
	}

	filtered := make([]docker.Image, 0, len(images))
	for _, image := range images {
		if matchesImageQuery(image, query) {
			filtered = append(filtered, image)
		}
	}

	return filtered
}

func NextContainerStatusFilter(current string) string {
	current = strings.ToLower(strings.TrimSpace(current))
	for i, value := range containerStatusFilters {
		if value == current {
			return containerStatusFilters[(i+1)%len(containerStatusFilters)]
		}
	}

	return containerStatusFilters[0]
}

func ContainerFilterSummary(state ContainerState) string {
	parts := make([]string, 0, 2)
	if query := strings.TrimSpace(state.Search.Query); query != "" {
		parts = append(parts, "Search: "+query)
	}
	if status := strings.TrimSpace(state.StatusFilter); status != "" {
		parts = append(parts, "State: "+strings.ToUpper(status))
	}

	if len(parts) == 0 {
		return "Filters: none"
	}

	return "Filters: " + strings.Join(parts, " | ")
}

func ImageFilterSummary(state ImageState) string {
	if query := strings.TrimSpace(state.Search.Query); query != "" {
		return "Search: " + query
	}

	return "Search: none"
}

func matchesContainerQuery(container docker.Container, query string) bool {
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

func matchesImageQuery(image docker.Image, query string) bool {
	fields := []string{
		image.Repository,
		image.Tag,
		image.ID,
	}

	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}

	return false
}
