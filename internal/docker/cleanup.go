package docker

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker/shared"
)

type CleanupAction string

const (
	PruneStoppedContainersAction CleanupAction = "prune-stopped-containers"
	PruneUnusedVolumesAction     CleanupAction = "prune-unused-volumes"
	PruneUnusedNetworksAction    CleanupAction = "prune-unused-networks"
	PruneBuildCacheAction        CleanupAction = "prune-build-cache"
)

type CleanupActionMsg struct {
	Action CleanupAction
	Output string
	Err    string
}

func (s *Service) RunCleanupAction(action CleanupAction) (string, string) {
	switch action {
	case PruneStoppedContainersAction:
		return runCleanupCommand("pruned stopped containers", "container", "prune", "-f")
	case PruneUnusedVolumesAction:
		return runCleanupCommand("pruned unused volumes", "volume", "prune", "-f")
	case PruneUnusedNetworksAction:
		return runCleanupCommand("pruned unused networks", "network", "prune", "-f")
	case PruneBuildCacheAction:
		return runCleanupCommand("pruned dangling build cache", "builder", "prune", "-f")
	default:
		return "", fmt.Sprintf("unsupported cleanup action: %s", action)
	}
}

func runCleanupCommand(summary string, args ...string) (string, string) {
	stdout, stderr, err := shared.RunDocker(args...)
	if err != nil {
		return "", shared.FormatCommandError("docker "+strings.Join(args, " "), stderr, err)
	}

	return cleanupSummary(stdout, summary), ""
}

func cleanupSummary(stdout, fallback string) string {
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if strings.Contains(strings.ToLower(line), "reclaimed") {
			return fallback + " | " + line
		}
	}

	return fallback
}

func RunCleanupAction(service *Service, action CleanupAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunCleanupAction(action)

		return CleanupActionMsg{
			Action: action,
			Output: output,
			Err:    err,
		}
	}
}
