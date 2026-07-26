package pages

import (
	"fmt"
	"sort"
	"strconv"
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

var containerSortModes = []string{
	"",
	"name",
	"state",
	"cpu",
	"memory",
	"age",
}

func FilteredContainers(containers []docker.Container, state ContainerState) []docker.Container {
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	statusFilter := strings.ToLower(strings.TrimSpace(state.StatusFilter))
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

	applyContainerSort(filtered, state.SortMode)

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

func NextContainerSortMode(current string) string {
	current = strings.ToLower(strings.TrimSpace(current))
	for i, value := range containerSortModes {
		if value == current {
			return containerSortModes[(i+1)%len(containerSortModes)]
		}
	}

	return containerSortModes[0]
}

func ContainerFilterSummary(state ContainerState) string {
	parts := make([]string, 0, 3)
	if query := strings.TrimSpace(state.Search.Query); query != "" {
		parts = append(parts, "Search: "+query)
	}
	if status := strings.TrimSpace(state.StatusFilter); status != "" {
		parts = append(parts, "State: "+strings.ToUpper(status))
	}
	parts = append(parts, "Sort: "+ContainerSortLabel(state.SortMode))

	if len(parts) == 1 && parts[0] == "Sort: default" {
		return "Filters: none | Sort: default"
	}

	return "Filters: " + strings.Join(parts, " | ")
}

func ContainerSortLabel(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "name":
		return "name"
	case "state":
		return "state"
	case "cpu":
		return "cpu desc"
	case "memory":
		return "memory desc"
	case "age":
		return "age desc"
	default:
		return "default"
	}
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

func applyContainerSort(containers []docker.Container, mode string) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "name":
		sort.SliceStable(containers, func(i, j int) bool {
			left := strings.ToLower(containers[i].Name)
			right := strings.ToLower(containers[j].Name)
			if left == right {
				return containers[i].CreatedUnix > containers[j].CreatedUnix
			}
			return left < right
		})
	case "state":
		sort.SliceStable(containers, func(i, j int) bool {
			leftState := containerStateRank(containerStateLabel(containers[i]))
			rightState := containerStateRank(containerStateLabel(containers[j]))
			if leftState == rightState {
				return strings.ToLower(containers[i].Name) < strings.ToLower(containers[j].Name)
			}
			return leftState < rightState
		})
	case "cpu":
		sort.SliceStable(containers, func(i, j int) bool {
			left := parseContainerPercent(containers[i].CPU)
			right := parseContainerPercent(containers[j].CPU)
			if left == right {
				return strings.ToLower(containers[i].Name) < strings.ToLower(containers[j].Name)
			}
			return left > right
		})
	case "memory":
		sort.SliceStable(containers, func(i, j int) bool {
			left := parseContainerMemoryUsage(containers[i].Memory)
			right := parseContainerMemoryUsage(containers[j].Memory)
			if left == right {
				return strings.ToLower(containers[i].Name) < strings.ToLower(containers[j].Name)
			}
			return left > right
		})
	case "age":
		sort.SliceStable(containers, func(i, j int) bool {
			if containers[i].CreatedUnix == containers[j].CreatedUnix {
				return strings.ToLower(containers[i].Name) < strings.ToLower(containers[j].Name)
			}
			return containers[i].CreatedUnix > containers[j].CreatedUnix
		})
	}
}

func containerStateRank(state string) int {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return 0
	case "healthy":
		return 1
	case "unhealthy":
		return 2
	case "paused":
		return 3
	case "restarting":
		return 4
	case "created":
		return 5
	case "exited":
		return 6
	case "dead":
		return 7
	default:
		return 8
	}
}

func parseContainerPercent(value string) float64 {
	value = strings.TrimSpace(strings.TrimSuffix(value, "%"))
	if value == "" || value == "-" {
		return -1
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return -1
	}

	return parsed
}

func parseContainerMemoryUsage(value string) float64 {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" {
		return -1
	}

	parts := strings.Split(value, "/")
	return parseContainerBytes(parts[0])
}

func parseContainerBytes(value string) float64 {
	value = strings.TrimSpace(strings.ReplaceAll(value, " ", ""))
	if value == "" || value == "-" {
		return -1
	}

	var number strings.Builder
	var unit strings.Builder
	for _, r := range value {
		if (r >= '0' && r <= '9') || r == '.' {
			number.WriteRune(r)
			continue
		}
		unit.WriteRune(r)
	}

	base, err := strconv.ParseFloat(number.String(), 64)
	if err != nil {
		return -1
	}

	switch strings.ToLower(unit.String()) {
	case "b", "":
		return base
	case "kib", "kb", "k":
		return base * 1024
	case "mib", "mb", "m":
		return base * 1024 * 1024
	case "gib", "gb", "g":
		return base * 1024 * 1024 * 1024
	case "tib", "tb", "t":
		return base * 1024 * 1024 * 1024 * 1024
	default:
		return -1
	}
}

func ContainerSortActionLabel(mode string) string {
	label := ContainerSortLabel(mode)
	if label == "default" {
		return "default"
	}

	return fmt.Sprintf("%s", label)
}
