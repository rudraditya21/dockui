package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
)

func (m *Model) handleContainersKey(key string) tea.Cmd {
	if m.Pages.Containers.LogsOpen {
		switch key {
		case "w":
			if m.Pages.Containers.LogScroll > 0 {
				m.Pages.Containers.LogScroll--
			}
		case "s":
			m.Pages.Containers.LogScroll++
		case "l":
			return m.runContainerAction(docker.LogsContainerAction)
		case "esc":
			m.clearContainerLogs()
		}

		return nil
	}

	switch key {
	case "j":
		m.moveContainerSelection(1)
	case "k":
		m.moveContainerSelection(-1)
	case "s":
		return m.runContainerAction(docker.StartContainerAction)
	case "x":
		return m.runContainerAction(docker.StopContainerAction)
	case "r":
		return m.runContainerAction(docker.RestartContainerAction)
	case "d":
		if m.selectedContainer() == nil {
			return nil
		}
		m.Pages.Containers.PendingRemove = true
		m.Pages.Containers.LastAction = ""
		m.Pages.Containers.LastError = ""
	case "y":
		if !m.Pages.Containers.PendingRemove {
			return nil
		}
		m.Pages.Containers.PendingRemove = false
		return m.runContainerAction(docker.RemoveContainerAction)
	case "l":
		if m.Pages.Containers.LogsOpen {
			m.clearContainerLogs()
			return nil
		}
		return m.runContainerAction(docker.LogsContainerAction)
	case "esc":
		m.clearContainerFeedback()
		m.clearContainerLogs()
	}

	return nil
}

func (m *Model) moveContainerSelection(delta int) {
	count := len(m.Snapshot.Containers)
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
	if len(m.Snapshot.Containers) == 0 {
		return nil
	}

	m.clampContainerState()

	return &m.Snapshot.Containers[m.Pages.Containers.Selected]
}

func (m *Model) clampContainerState() {
	count := len(m.Snapshot.Containers)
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
		for _, container := range m.Snapshot.Containers {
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
