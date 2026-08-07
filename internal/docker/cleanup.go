package docker

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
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
