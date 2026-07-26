package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
)

func (m *Model) handleComposeKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Compose.DetailsOpen {
		switch msg.String() {
		case "w":
			if m.Pages.Compose.DetailsScroll > 0 {
				m.Pages.Compose.DetailsScroll--
			}
			return nil, true
		case "s":
			m.Pages.Compose.DetailsScroll++
			return nil, true
		case "i":
			return m.runComposeInspect(), true
		case "esc":
			m.clearComposeDetails()
			return nil, true
		}

		return nil, false
	}

	if m.Pages.Compose.LogsOpen {
		switch msg.String() {
		case "w":
			if m.Pages.Compose.LogScroll > 0 {
				m.Pages.Compose.LogScroll--
			}
			return nil, true
		case "s":
			m.Pages.Compose.LogScroll++
			return nil, true
		case "l":
			return m.runComposeLogs(), true
		case "esc":
			m.clearComposeLogs()
			return nil, true
		}

		return nil, false
	}

	switch msg.String() {
	case "j":
		m.moveComposeSelection(1)
		return nil, true
	case "k":
		m.moveComposeSelection(-1)
		return nil, true
	case "u":
		return m.runComposeAction(docker.UpComposeAction), true
	case "i":
		return m.runComposeInspect(), true
	case "r":
		return m.runComposeAction(docker.RestartComposeAction), true
	case "p":
		return m.runComposeAction(docker.PullComposeAction), true
	case "l":
		return m.runComposeLogs(), true
	case "d":
		if m.selectedProject() == nil {
			return nil, true
		}
		m.clearComposeFeedback()
		m.Pages.Compose.PendingDown = true
		return nil, true
	case "y":
		if !m.Pages.Compose.PendingDown {
			return nil, true
		}
		m.Pages.Compose.PendingDown = false
		return m.runComposeAction(docker.DownComposeAction), true
	case "esc":
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		return nil, true
	}

	return nil, false
}

func (m *Model) moveComposeSelection(delta int) {
	count := len(m.Snapshot.Projects)
	m.Pages.Compose.Selected = moveSelection(m.Pages.Compose.Selected, count, delta)
	m.Pages.Compose.PendingDown = false
	m.clearComposeLogs()
	m.clearComposeDetails()
}

func (m *Model) runComposeAction(action docker.ComposeAction) tea.Cmd {
	if m.Pages.Compose.Busy {
		return nil
	}

	project := m.selectedProject()
	if project == nil {
		m.setComposeActionError("no compose project selected")
		return nil
	}

	m.Pages.Compose.Busy = true
	m.Pages.Compose.PendingDown = false
	m.Pages.Compose.LastAction = ""
	m.Pages.Compose.LastError = ""
	m.clearComposeLogs()
	m.clearComposeDetails()

	return docker.RunComposeAction(m.Docker, *project, action)
}

func (m *Model) runComposeLogs() tea.Cmd {
	if m.Pages.Compose.Busy {
		return nil
	}

	project := m.selectedProject()
	if project == nil {
		m.setComposeActionError("no compose project selected")
		return nil
	}

	m.Pages.Compose.Busy = true
	m.Pages.Compose.PendingDown = false
	m.Pages.Compose.LastAction = ""
	m.Pages.Compose.LastError = ""
	m.clearComposeDetails()

	return docker.RunComposeLogs(m.Docker, *project, docker.ComposeLogsOptions{Tail: 200})
}

func (m *Model) runComposeInspect() tea.Cmd {
	if m.Pages.Compose.Busy {
		return nil
	}

	project := m.selectedProject()
	if project == nil {
		m.setComposeActionError("no compose project selected")
		return nil
	}

	m.Pages.Compose.Busy = true
	m.Pages.Compose.PendingDown = false
	m.Pages.Compose.LastAction = ""
	m.Pages.Compose.LastError = ""
	m.clearComposeLogs()

	return docker.RunComposeInspect(m.Docker, *project)
}

func (m *Model) selectedProject() *docker.Project {
	if len(m.Snapshot.Projects) == 0 {
		return nil
	}

	m.clampComposeState()
	return &m.Snapshot.Projects[m.Pages.Compose.Selected]
}

func (m *Model) clampComposeState() {
	count := len(m.Snapshot.Projects)
	m.Pages.Compose.Selected = clampSelection(m.Pages.Compose.Selected, count)
	if count == 0 {
		m.Pages.Compose.PendingDown = false
		if m.Pages.Compose.LogsOpen {
			m.clearComposeLogs()
		}
		return
	}

	if m.Pages.Compose.LogsOpen && m.Pages.Compose.LogsProject != "" {
		found := false
		for _, project := range m.Snapshot.Projects {
			if project.Name == m.Pages.Compose.LogsProject {
				found = true
				break
			}
		}
		if !found {
			m.clearComposeLogs()
		}
	}

	if m.Pages.Compose.DetailsOpen && m.Pages.Compose.DetailsProject != "" {
		found := false
		for _, project := range m.Snapshot.Projects {
			if project.Name == m.Pages.Compose.DetailsProject {
				found = true
				break
			}
		}
		if !found {
			m.clearComposeDetails()
		}
	}
}

func (m *Model) applyComposeAction(msg docker.ComposeActionMsg) tea.Cmd {
	m.Pages.Compose.Busy = false

	if msg.Err != "" {
		m.setComposeActionError(msg.Err)
		if msg.Action != docker.LogsComposeAction && msg.Action != docker.InspectComposeAction {
			return docker.Fetch(m.Docker)
		}
		return nil
	}

	m.applyComposeActionSuccess(msg)
	if msg.Action != docker.LogsComposeAction && msg.Action != docker.InspectComposeAction {
		return docker.Fetch(m.Docker)
	}

	return nil
}
