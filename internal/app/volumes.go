package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
)

func (m *Model) handleVolumesKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch msg.String() {
	case "j":
		m.moveVolumeSelection(1)
		return nil, true
	case "k":
		m.moveVolumeSelection(-1)
		return nil, true
	case "d":
		if m.selectedVolume() == nil {
			return nil, true
		}
		m.Pages.Volumes.PendingRemove = true
		m.clearVolumeFeedback()
		m.Pages.Volumes.PendingRemove = true
		return nil, true
	case "y":
		if !m.Pages.Volumes.PendingRemove {
			return nil, true
		}
		m.Pages.Volumes.PendingRemove = false
		return m.runVolumeAction(docker.RemoveVolumeAction), true
	case "esc":
		m.clearVolumeFeedback()
		return nil, true
	}

	return nil, false
}

func (m *Model) moveVolumeSelection(delta int) {
	count := len(m.Snapshot.Volumes)
	m.Pages.Volumes.Selected = moveSelection(m.Pages.Volumes.Selected, count, delta)
	m.Pages.Volumes.PendingRemove = false
}

func (m *Model) runVolumeAction(action docker.VolumeAction) tea.Cmd {
	if m.Pages.Volumes.Busy {
		return nil
	}

	volume := m.selectedVolume()
	if volume == nil {
		m.setVolumeActionError("no volume selected")
		return nil
	}

	m.Pages.Volumes.Busy = true
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.LastAction = ""
	m.Pages.Volumes.LastError = ""

	return docker.RunVolumeAction(m.Docker, volume.Name, action)
}

func (m *Model) selectedVolume() *docker.Volume {
	if len(m.Snapshot.Volumes) == 0 {
		return nil
	}

	m.clampVolumeState()

	return &m.Snapshot.Volumes[m.Pages.Volumes.Selected]
}

func (m *Model) clampVolumeState() {
	count := len(m.Snapshot.Volumes)
	m.Pages.Volumes.Selected = clampSelection(m.Pages.Volumes.Selected, count)
	if count == 0 {
		m.Pages.Volumes.PendingRemove = false
		return
	}
}

func (m *Model) applyVolumeAction(msg docker.VolumeActionMsg) tea.Cmd {
	m.Pages.Volumes.Busy = false

	if msg.Err != "" {
		m.setVolumeActionError(msg.Err)
		return nil
	}

	m.Pages.Volumes.LastError = ""
	m.Pages.Volumes.LastAction = string(msg.Action) + " " + msg.Volume
	return docker.Fetch(m.Docker)
}
