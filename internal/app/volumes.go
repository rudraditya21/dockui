package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
)

func (m *Model) handleVolumesKey(key string) tea.Cmd {
	switch key {
	case "j":
		m.moveVolumeSelection(1)
	case "k":
		m.moveVolumeSelection(-1)
	case "d":
		if m.selectedVolume() == nil {
			return nil
		}
		m.Pages.Volumes.PendingRemove = true
		m.clearVolumeFeedback()
		m.Pages.Volumes.PendingRemove = true
	case "y":
		if !m.Pages.Volumes.PendingRemove {
			return nil
		}
		m.Pages.Volumes.PendingRemove = false
		return m.runVolumeAction(docker.RemoveVolumeAction)
	case "esc":
		m.clearVolumeFeedback()
	}

	return nil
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
