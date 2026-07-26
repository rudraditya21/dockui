package container

import (
	"sort"
	"strconv"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

var sortModes = []string{
	"",
	"name",
	"state",
	"cpu",
	"memory",
	"age",
}

func NextSortMode(current string) string {
	current = strings.ToLower(strings.TrimSpace(current))
	for i, value := range sortModes {
		if value == current {
			return sortModes[(i+1)%len(sortModes)]
		}
	}

	return sortModes[0]
}

func SortLabel(mode string) string {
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

func applySort(containers []docker.Container, mode string) {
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
			leftState := stateRank(StateLabel(containers[i]))
			rightState := stateRank(StateLabel(containers[j]))
			if leftState == rightState {
				return strings.ToLower(containers[i].Name) < strings.ToLower(containers[j].Name)
			}
			return leftState < rightState
		})
	case "cpu":
		sort.SliceStable(containers, func(i, j int) bool {
			left := parsePercent(containers[i].CPU)
			right := parsePercent(containers[j].CPU)
			if left == right {
				return strings.ToLower(containers[i].Name) < strings.ToLower(containers[j].Name)
			}
			return left > right
		})
	case "memory":
		sort.SliceStable(containers, func(i, j int) bool {
			left := parseMemoryUsage(containers[i].Memory)
			right := parseMemoryUsage(containers[j].Memory)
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

func stateRank(state string) int {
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

func parsePercent(value string) float64 {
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

func parseMemoryUsage(value string) float64 {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" {
		return -1
	}

	parts := strings.Split(value, "/")
	return parseBytes(parts[0])
}

func parseBytes(value string) float64 {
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
