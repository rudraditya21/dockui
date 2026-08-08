package app

import (
	tea "github.com/charmbracelet/bubbletea"

	appcontainer "github.com/rudraditya21/dockui/internal/app/container"
	dockercontainer "github.com/rudraditya21/dockui/internal/docker/container"
)

func (m *Model) handleContainersKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	return appcontainer.HandleKey(&m.Pages.Containers, m.Snapshot, m.Docker, msg)
}

func (m *Model) clampContainerState() {
	appcontainer.ClampState(&m.Pages.Containers, m.Snapshot)
}

func (m *Model) applyContainerAction(msg dockercontainer.ContainerActionMsg) tea.Cmd {
	return appcontainer.ApplyAction(&m.Pages.Containers, m.Docker, msg)
}

func (m *Model) followContainerLogsCmd() tea.Cmd {
	return appcontainer.FollowLogsCmd(&m.Pages.Containers, m.Snapshot, m.Docker)
}
