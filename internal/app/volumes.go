package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/docker/volume"
	volumepage "github.com/rudraditya21/dockui/internal/pages/volume"
	"github.com/rudraditya21/dockui/internal/types"
)

func (m *Model) handleVolumesKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Volumes.InspectOpen {
		sections := volumepage.InspectSections(m.Pages.Volumes.Details)
		switch msg.String() {
		case "j":
			m.Pages.Volumes.InspectSection = moveSelection(m.Pages.Volumes.InspectSection, len(sections), 1)
			return nil, true
		case "k":
			m.Pages.Volumes.InspectSection = moveSelection(m.Pages.Volumes.InspectSection, len(sections), -1)
			return nil, true
		case "enter", " ":
			key := components.SelectedDetailSectionKey(sections, m.Pages.Volumes.InspectSection)
			m.Pages.Volumes.InspectCollapsed = toggleCollapsedSection(m.Pages.Volumes.InspectCollapsed, key)
			return nil, true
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

	if m.Pages.Volumes.Search.Active {
		m.handleVolumeSearchInput(msg)
		return nil, true
	}

	switch msg.String() {
	case "/":
		m.Pages.Volumes.Search.Active = true
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		return nil, true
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
	case "f":
		m.Pages.Volumes.ScopeFilter = volumepage.NextScopeFilter(m.Pages.Volumes.ScopeFilter, m.Snapshot.Volumes)
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		m.clampVolumeState()
		return nil, true
	case "o":
		m.Pages.Volumes.SortMode = volumepage.NextSortMode(m.Pages.Volumes.SortMode)
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		m.clampVolumeState()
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
			return m.runMarkedVolumeAction(volume.RemoveVolumeAction), true
		case m.Pages.Volumes.PendingRemove:
			m.Pages.Volumes.PendingRemove = false
			return m.runVolumeAction(volume.RemoveVolumeAction), true
		default:
			return nil, true
		}
	case "esc":
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		m.Pages.Volumes.Search.Query = ""
		m.Pages.Volumes.ScopeFilter = ""
		m.clampVolumeState()
		return nil, true
	}

	return nil, false
}

func (m *Model) handleVolumeSearchInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Volumes.Search.Active = false
		m.Pages.Volumes.Search.Query = ""
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		m.clampVolumeState()
	case tea.KeyEnter:
		m.Pages.Volumes.Search.Active = false
		m.clampVolumeState()
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Volumes.Search.Query)
		if len(query) > 0 {
			m.Pages.Volumes.Search.Query = string(query[:len(query)-1])
		}
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		m.clampVolumeState()
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Volumes.Search.Query += searchInputText(msg)
		m.clearVolumeFeedback()
		m.clearVolumeInspect()
		m.clampVolumeState()
	}
}

func (m *Model) moveVolumeSelection(delta int) {
	count := len(volumepage.FilteredVolumes(m.Snapshot.Volumes, m.Pages.Volumes))
	m.Pages.Volumes.Selected = moveSelection(m.Pages.Volumes.Selected, count, delta)
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.PendingBulkRemove = false
	m.clearVolumeInspect()
}

func (m *Model) runVolumeAction(action volume.VolumeAction) tea.Cmd {
	if m.Pages.Volumes.Busy {
		return nil
	}

	selected := m.selectedVolume()
	if selected == nil {
		m.setVolumeActionError("no volume selected")
		return nil
	}

	m.Pages.Volumes.Busy = true
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.LastAction = ""
	m.Pages.Volumes.LastError = ""
	m.clearVolumeInspect()

	return volume.RunVolumeAction(m.Docker.Volumes(), selected.Name, action)
}

func (m *Model) runVolumeInspect() tea.Cmd {
	if m.Pages.Volumes.Busy {
		return nil
	}

	selected := m.selectedVolume()
	if selected == nil {
		m.setVolumeActionError("no volume selected")
		return nil
	}

	m.Pages.Volumes.Busy = true
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.LastAction = ""
	m.Pages.Volumes.LastError = ""

	return volume.RunVolumeInspect(m.Docker.Volumes(), selected.Name)
}

func (m *Model) runMarkedVolumeAction(action volume.VolumeAction) tea.Cmd {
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

	return volume.RunBulkVolumeAction(m.Docker.Volumes(), targets, action)
}

func (m *Model) selectedVolume() *types.Volume {
	volumes := volumepage.FilteredVolumes(m.Snapshot.Volumes, m.Pages.Volumes)
	if len(volumes) == 0 {
		return nil
	}

	m.clampVolumeState()

	return &volumes[m.Pages.Volumes.Selected]
}

func (m *Model) clampVolumeState() {
	m.Pages.Volumes.Marked = pruneMarked(m.Pages.Volumes.Marked, m.Snapshot.Volumes, func(volume types.Volume) string {
		return volume.Name
	})

	volumes := volumepage.FilteredVolumes(m.Snapshot.Volumes, m.Pages.Volumes)
	count := len(volumes)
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
		for _, volume := range volumes {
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

func (m *Model) applyVolumeAction(msg volume.VolumeActionMsg) tea.Cmd {
	m.Pages.Volumes.Busy = false

	if msg.Err != "" {
		m.setVolumeActionError(msg.Err)
		if msg.Output != "" {
			m.Pages.Volumes.LastAction = msg.Output
		}
		if msg.Action != volume.InspectVolumeAction {
			return docker.Fetch(m.Docker)
		}
		return nil
	}

	m.applyVolumeActionSuccess(msg)
	if msg.Action != volume.InspectVolumeAction {
		return docker.Fetch(m.Docker)
	}

	return nil
}
