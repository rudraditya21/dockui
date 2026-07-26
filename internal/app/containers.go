package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
)

func (m *Model) handleContainersKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Containers.LogsOpen {
		switch msg.String() {
		case "w":
			if m.Pages.Containers.LogScroll > 0 {
				m.Pages.Containers.LogScroll--
			}
			return nil, true
		case "s":
			m.Pages.Containers.LogScroll++
			return nil, true
		case "l":
			return m.runContainerAction(docker.LogsContainerAction), true
		case "esc":
			m.clearContainerLogs()
			return nil, true
		}

		return nil, false
	}

	if m.Pages.Containers.Search.Active {
		m.handleContainerSearchInput(msg)
		return nil, true
	}

	switch msg.String() {
	case "/":
		m.Pages.Containers.Search.Active = true
		m.Pages.Containers.PendingRemove = false
		m.clearContainerLogs()
		return nil, true
	case "j":
		m.moveContainerSelection(1)
		return nil, true
	case "k":
		m.moveContainerSelection(-1)
		return nil, true
	case "f":
		m.Pages.Containers.StatusFilter = containerpage.NextStatusFilter(m.Pages.Containers.StatusFilter, m.Snapshot.Containers)
		m.Pages.Containers.PendingRemove = false
		m.clearContainerLogs()
		m.clampContainerState()
		return nil, true
	case "o":
		m.Pages.Containers.SortMode = containerpage.NextSortMode(m.Pages.Containers.SortMode)
		m.Pages.Containers.PendingRemove = false
		m.clearContainerLogs()
		m.clampContainerState()
		return nil, true
	case "s":
		return m.runContainerAction(docker.StartContainerAction), true
	case "x":
		return m.runContainerAction(docker.StopContainerAction), true
	case "r":
		return m.runContainerAction(docker.RestartContainerAction), true
	case "d":
		if m.selectedContainer() == nil {
			return nil, true
		}
		m.Pages.Containers.PendingRemove = true
		m.Pages.Containers.LastAction = ""
		m.Pages.Containers.LastError = ""
		return nil, true
	case "y":
		if !m.Pages.Containers.PendingRemove {
			return nil, true
		}
		m.Pages.Containers.PendingRemove = false
		return m.runContainerAction(docker.RemoveContainerAction), true
	case "l":
		if m.Pages.Containers.LogsOpen {
			m.clearContainerLogs()
			return nil, true
		}
		return m.runContainerAction(docker.LogsContainerAction), true
	case "esc":
		m.clearContainerFeedback()
		m.clearContainerLogs()
		m.Pages.Containers.Search.Query = ""
		m.Pages.Containers.StatusFilter = ""
		m.clampContainerState()
		return nil, true
	}

	return nil, false
}

func (m *Model) handleContainerSearchInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Containers.Search.Active = false
		m.Pages.Containers.Search.Query = ""
		m.Pages.Containers.PendingRemove = false
		m.clearContainerLogs()
		m.clampContainerState()
	case tea.KeyEnter:
		m.Pages.Containers.Search.Active = false
		m.clampContainerState()
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Containers.Search.Query)
		if len(query) > 0 {
			m.Pages.Containers.Search.Query = string(query[:len(query)-1])
		}
		m.Pages.Containers.PendingRemove = false
		m.clearContainerLogs()
		m.clampContainerState()
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Containers.Search.Query += searchInputText(msg)
		m.Pages.Containers.PendingRemove = false
		m.clearContainerLogs()
		m.clampContainerState()
	}
}

func (m *Model) moveContainerSelection(delta int) {
	count := len(containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers))
	m.Pages.Containers.Selected = moveSelection(m.Pages.Containers.Selected, count, delta)
	m.Pages.Containers.PendingRemove = false
	m.clearContainerLogs()
}

func (m *Model) runContainerAction(action docker.ContainerAction) tea.Cmd {
	if m.Pages.Containers.Busy {
		return nil
	}

	container := m.selectedContainer()
	if container == nil {
		m.setContainerActionError("no container selected")
		return nil
	}

	m.Pages.Containers.Busy = true
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""

	return docker.RunContainerAction(m.Docker, container.Name, action)
}

func (m *Model) selectedContainer() *docker.Container {
	containers := containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers)
	if len(containers) == 0 {
		return nil
	}

	m.clampContainerState()

	return &containers[m.Pages.Containers.Selected]
}

func (m *Model) clampContainerState() {
	count := len(containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers))
	if count == 0 {
		m.Pages.Containers.Selected = clampSelection(m.Pages.Containers.Selected, count)
		m.Pages.Containers.PendingRemove = false
		if m.Pages.Containers.LogsOpen {
			m.clearContainerLogs()
		}
		return
	}

	m.Pages.Containers.Selected = clampSelection(m.Pages.Containers.Selected, count)

	if m.Pages.Containers.LogsOpen && m.Pages.Containers.LogsContainer != "" {
		found := false
		for _, container := range containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers) {
			if container.Name == m.Pages.Containers.LogsContainer {
				found = true
				break
			}
		}
		if !found {
			m.clearContainerLogs()
		}
	}
}

func (m *Model) applyContainerAction(msg docker.ContainerActionMsg) tea.Cmd {
	m.Pages.Containers.Busy = false

	if msg.Err != "" {
		m.setContainerActionError(msg.Err)
		return nil
	}

	m.applyContainerActionSuccess(msg)
	if msg.Action != docker.LogsContainerAction {
		return docker.Fetch(m.Docker)
	}

	return nil
}
