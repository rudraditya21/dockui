package compose

import (
	"slices"
	"sort"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

func FilteredProjects(projects []docker.Project, state State) []docker.Project {
	filtered := make([]docker.Project, 0, len(projects))
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	statusFilter := strings.TrimSpace(state.StatusFilter)

	for _, project := range projects {
		projectStatus := ProjectStatusGroup(project)
		if statusFilter != "" && projectStatus != statusFilter {
			continue
		}
		if query != "" && !matchesProjectQuery(project, query, projectStatus) {
			continue
		}
		filtered = append(filtered, project)
	}

	sortProjects(filtered, state.SortMode)
	return filtered
}

func FilterSummary(state State) string {
	status := state.StatusFilter
	if strings.TrimSpace(status) == "" {
		status = "all"
	}

	return "Status: " + status + " | Sort: " + SortLabel(state.SortMode)
}

func SortLabel(mode string) string {
	switch mode {
	case "status":
		return "status"
	case "config":
		return "config"
	default:
		return "name"
	}
}

func NextSortMode(current string) string {
	order := []string{"name", "status", "config"}
	index := slices.Index(order, strings.TrimSpace(current))
	if index == -1 {
		return order[0]
	}

	return order[(index+1)%len(order)]
}

func NextStatusFilter(current string, projects []docker.Project) string {
	options := []string{""}
	options = append(options, projectStatuses(projects)...)

	index := slices.Index(options, strings.TrimSpace(current))
	if index == -1 {
		return options[0]
	}

	return options[(index+1)%len(options)]
}

func ProjectStatusGroup(project docker.Project) string {
	status := strings.ToLower(strings.TrimSpace(project.Status))
	switch {
	case status == "":
		return "unknown"
	case strings.Contains(status, "running"):
		return "running"
	case strings.Contains(status, "paused"):
		return "paused"
	case strings.Contains(status, "restart"):
		return "restarting"
	case strings.Contains(status, "created"):
		return "created"
	case strings.Contains(status, "exit"), strings.Contains(status, "stop"):
		return "stopped"
	default:
		fields := strings.FieldsFunc(status, func(r rune) bool {
			return r == ' ' || r == ',' || r == '('
		})
		if len(fields) == 0 {
			return "other"
		}
		return fields[0]
	}
}

func matchesProjectQuery(project docker.Project, query, projectStatus string) bool {
	values := []string{
		project.Name,
		project.Status,
		project.ConfigFiles,
		projectStatus,
	}

	for _, value := range values {
		if strings.Contains(strings.ToLower(value), query) {
			return true
		}
	}

	return false
}

func projectStatuses(projects []docker.Project) []string {
	set := make(map[string]struct{})
	for _, project := range projects {
		set[ProjectStatusGroup(project)] = struct{}{}
	}

	statuses := make([]string, 0, len(set))
	for status := range set {
		statuses = append(statuses, status)
	}
	sort.Strings(statuses)
	return statuses
}

func sortProjects(projects []docker.Project, mode string) {
	sort.SliceStable(projects, func(i, j int) bool {
		left := projects[i]
		right := projects[j]

		switch strings.TrimSpace(mode) {
		case "status":
			leftStatus := ProjectStatusGroup(left)
			rightStatus := ProjectStatusGroup(right)
			if leftStatus != rightStatus {
				return leftStatus < rightStatus
			}
		case "config":
			if left.ConfigFiles != right.ConfigFiles {
				return left.ConfigFiles < right.ConfigFiles
			}
		default:
			if !strings.EqualFold(left.Name, right.Name) {
				return strings.ToLower(left.Name) < strings.ToLower(right.Name)
			}
		}

		return strings.ToLower(left.Name) < strings.ToLower(right.Name)
	})
}
