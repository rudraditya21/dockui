package app

import (
	"fmt"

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
		m.Pages.Volumes.LastAction = ""
		m.Pages.Volumes.LastError = ""
	case "y":
		if !m.Pages.Volumes.PendingRemove {
			return nil
		}
		m.Pages.Volumes.PendingRemove = false
		return m.runVolumeAction(docker.RemoveVolumeAction)
	case "esc":
		m.Pages.Volumes.PendingRemove = false
		m.Pages.Volumes.LastAction = ""
		m.Pages.Volumes.LastError = ""
	}

	return nil
}

func (m *Model) moveVolumeSelection(delta int) {
	count := len(m.Snapshot.Volumes)
	if count == 0 {
		m.Pages.Volumes.Selected = 0
		return
	}

	next := m.Pages.Volumes.Selected + delta
	if next < 0 {
		next = 0
	}
	if next >= count {
		next = count - 1
	}

	m.Pages.Volumes.Selected = next
	m.Pages.Volumes.PendingRemove = false
}

func (m *Model) runVolumeAction(action docker.VolumeAction) tea.Cmd {
	if m.Pages.Volumes.Busy {
		return nil
	}

	volume := m.selectedVolume()
	if volume == nil {
		m.Pages.Volumes.LastError = "no volume selected"
		m.Pages.Volumes.LastAction = ""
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
	if count == 0 {
		m.Pages.Volumes.Selected = 0
		m.Pages.Volumes.PendingRemove = false
		return
	}

	if m.Pages.Volumes.Selected >= count {
		m.Pages.Volumes.Selected = count - 1
	}
	if m.Pages.Volumes.Selected < 0 {
		m.Pages.Volumes.Selected = 0
	}
}

func (m *Model) applyVolumeAction(msg docker.VolumeActionMsg) tea.Cmd {
	m.Pages.Volumes.Busy = false

	if msg.Err != "" {
		m.Pages.Volumes.LastError = msg.Err
		m.Pages.Volumes.LastAction = ""
		return nil
	}

	m.Pages.Volumes.LastError = ""
	m.Pages.Volumes.LastAction = fmt.Sprintf("%s %s", msg.Action, msg.Volume)
	return docker.Fetch(m.Docker)
}
