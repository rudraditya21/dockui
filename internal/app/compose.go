package app

import (
	tea "github.com/charmbracelet/bubbletea"

	appcompose "github.com/rudraditya21/dockui/internal/app/compose"
	dockercompose "github.com/rudraditya21/dockui/internal/docker/compose"
)

func (m *Model) handleComposeKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	return appcompose.HandleKey(&m.Pages.Compose, m.Snapshot, m.Docker, msg)
}

func (m *Model) clampComposeState() {
	appcompose.ClampState(&m.Pages.Compose, m.Snapshot)
}

func (m *Model) applyComposeAction(msg dockercompose.ComposeActionMsg) tea.Cmd {
	if msg.Action == dockercompose.InspectComposeAction || msg.Action == dockercompose.LogsComposeAction {
		if msg.Project.Name != appcompose.SelectedName(m.Snapshot, &m.Pages.Compose) {
			m.Pages.Compose.Busy = false
			return nil
		}
	}

	return appcompose.ApplyAction(&m.Pages.Compose, m.Docker, msg)
}
