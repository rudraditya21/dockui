package app

import (
	tea "github.com/charmbracelet/bubbletea"

	appvolume "github.com/rudraditya21/dockui/internal/app/volume"
	dockervolume "github.com/rudraditya21/dockui/internal/docker/volume"
)

func (m *Model) handleVolumesKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	return appvolume.HandleKey(&m.Pages.Volumes, m.Snapshot, m.Docker, msg)
}

func (m *Model) clampVolumeState() {
	appvolume.ClampState(&m.Pages.Volumes, m.Snapshot)
}

func (m *Model) applyVolumeAction(msg dockervolume.VolumeActionMsg) tea.Cmd {
	return appvolume.ApplyAction(&m.Pages.Volumes, m.Docker, msg)
}
