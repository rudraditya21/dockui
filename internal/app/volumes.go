package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
)

func (m *Model) handleVolumesKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Volumes.InspectOpen {
		switch msg.String() {
		case "w":
			if m.Pages.Volumes.InspectScroll > 0 {
				m.Pages.Volumes.InspectScroll--
			}
			return nil, true
		case "s":
			m.Pages.Volumes.InspectScroll++
			return nil, true
		case "i":
			return m.runVolumeInspect(), true
		case "esc":
			m.clearVolumeInspect()
			return nil, true
		}

		return nil, false
	}

	switch msg.String() {
	case "j":
		m.moveVolumeSelection(1)
		return nil, true
	case "k":
		m.moveVolumeSelection(-1)
		return nil, true
	case "i":
		return m.runVolumeInspect(), true
	case " ":
		m.toggleVolumeMark()
		return nil, true
	case "c":
		m.Pages.Volumes.Marked = nil
		m.Pages.Volumes.PendingBulkRemove = false
		return nil, true
	case "d":
		if m.selectedVolume() == nil {
			return nil, true
		}
		m.Pages.Volumes.PendingBulkRemove = false
		m.Pages.Volumes.PendingRemove = true
		m.clearVolumeFeedback()
		m.Pages.Volumes.PendingRemove = true
		return nil, true
	case "D":
		if len(m.markedVolumeNames()) == 0 {
			m.setVolumeActionError("no marked volumes")
			return nil, true
		}
		m.clearVolumeFeedback()
		m.Pages.Volumes.PendingBulkRemove = true
		return nil, true
	case "y":
		switch {
		case m.Pages.Volumes.PendingBulkRemove:
			m.Pages.Volumes.PendingBulkRemove = false
			return m.runMarkedVolumeAction(docker.RemoveVolumeAction), true
		case m.Pages.Volumes.PendingRemove:
			m.Pages.Volumes.PendingRemove = false
			return m.runVolumeAction(docker.RemoveVolumeAction), true
		default:
			return nil, true
		}
	case "esc":
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		return nil, true
	}

	return nil, false
}

func (m *Model) moveVolumeSelection(delta int) {
	count := len(m.Snapshot.Volumes)
	m.Pages.Volumes.Selected = moveSelection(m.Pages.Volumes.Selected, count, delta)
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.PendingBulkRemove = false
	m.clearVolumeInspect()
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
	m.clearVolumeInspect()

	return docker.RunVolumeAction(m.Docker, volume.Name, action)
}

func (m *Model) runVolumeInspect() tea.Cmd {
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

	return docker.RunVolumeInspect(m.Docker, volume.Name)
}

func (m *Model) runMarkedVolumeAction(action docker.VolumeAction) tea.Cmd {
	if m.Pages.Volumes.Busy {
		return nil
	}

	targets := m.markedVolumeNames()
	if len(targets) == 0 {
		m.setVolumeActionError("no marked volumes")
		return nil
	}

	m.Pages.Volumes.Busy = true
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.PendingBulkRemove = false
	m.Pages.Volumes.LastAction = ""
	m.Pages.Volumes.LastError = ""
	m.clearVolumeInspect()

	return docker.RunBulkVolumeAction(m.Docker, targets, action)
}

func (m *Model) selectedVolume() *docker.Volume {
	if len(m.Snapshot.Volumes) == 0 {
		return nil
	}

	m.clampVolumeState()

	return &m.Snapshot.Volumes[m.Pages.Volumes.Selected]
}

func (m *Model) clampVolumeState() {
	m.Pages.Volumes.Marked = pruneMarked(m.Pages.Volumes.Marked, m.Snapshot.Volumes, func(volume docker.Volume) string {
		return volume.Name
	})

	count := len(m.Snapshot.Volumes)
	m.Pages.Volumes.Selected = clampSelection(m.Pages.Volumes.Selected, count)
	if count == 0 {
		m.Pages.Volumes.PendingRemove = false
		m.clearVolumeInspect()
		return
	}
	if len(m.Pages.Volumes.Marked) == 0 {
		m.Pages.Volumes.PendingBulkRemove = false
	}

	if m.Pages.Volumes.InspectOpen && m.Pages.Volumes.InspectVolume != "" {
		found := false
		for _, volume := range m.Snapshot.Volumes {
			if volume.Name == m.Pages.Volumes.InspectVolume {
				found = true
				break
			}
		}
		if !found {
			m.clearVolumeInspect()
		}
	}
}

func (m *Model) applyVolumeAction(msg docker.VolumeActionMsg) tea.Cmd {
	m.Pages.Volumes.Busy = false

	if msg.Err != "" {
		m.setVolumeActionError(msg.Err)
		if msg.Output != "" {
			m.Pages.Volumes.LastAction = msg.Output
		}
		if msg.Action != docker.InspectVolumeAction {
			return docker.Fetch(m.Docker)
		}
		return nil
	}

	m.applyVolumeActionSuccess(msg)
	if msg.Action != docker.InspectVolumeAction {
		return docker.Fetch(m.Docker)
	}

	return nil
}
