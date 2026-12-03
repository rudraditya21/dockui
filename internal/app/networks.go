package app

import (
	tea "github.com/charmbracelet/bubbletea"

	appnetwork "github.com/rudraditya21/dockui/internal/app/network"
	dockernetwork "github.com/rudraditya21/dockui/internal/docker/network"
)

func (m *Model) handleNetworksKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	return appnetwork.HandleKey(&m.Pages.Networks, m.Snapshot, m.Docker, msg)
}

func (m *Model) clampNetworkState() {
	appnetwork.ClampState(&m.Pages.Networks, m.Snapshot)
}

func (m *Model) applyNetworkAction(msg dockernetwork.NetworkActionMsg) tea.Cmd {
	if msg.Action == dockernetwork.InspectNetworkAction && msg.Network != appnetwork.SelectedName(m.Snapshot, &m.Pages.Networks) {
		m.Pages.Networks.Busy = false
		return nil
	}

	return appnetwork.ApplyAction(&m.Pages.Networks, m.Docker, msg)
}
