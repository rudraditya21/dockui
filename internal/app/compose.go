package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/docker/compose"
	composepage "github.com/rudraditya21/dockui/internal/pages/compose"
	"github.com/rudraditya21/dockui/internal/types"
)

func (m *Model) handleComposeKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Compose.DetailsOpen {
		sections := composepage.DetailsSections(m.Pages.Compose.Details)
		switch msg.String() {
		case "j":
			m.Pages.Compose.DetailsSection = moveSelection(m.Pages.Compose.DetailsSection, len(sections), 1)
			return nil, true
		case "k":
			m.Pages.Compose.DetailsSection = moveSelection(m.Pages.Compose.DetailsSection, len(sections), -1)
			return nil, true
		case "enter", " ":
			key := components.SelectedDetailSectionKey(sections, m.Pages.Compose.DetailsSection)
			m.Pages.Compose.DetailsCollapsed = toggleCollapsedSection(m.Pages.Compose.DetailsCollapsed, key)
			return nil, true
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

	if m.Pages.Compose.Search.Active {
		m.handleComposeSearchInput(msg)
		return nil, true
	}

	switch msg.String() {
	case "/":
		m.Pages.Compose.Search.Active = true
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		return nil, true
	case "j":
		m.moveComposeSelection(1)
		return nil, true
	case "k":
		m.moveComposeSelection(-1)
		return nil, true
	case "f":
		m.Pages.Compose.StatusFilter = composepage.NextStatusFilter(m.Pages.Compose.StatusFilter, m.Snapshot.Projects)
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		m.clampComposeState()
		return nil, true
	case "o":
		m.Pages.Compose.SortMode = composepage.NextSortMode(m.Pages.Compose.SortMode)
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		m.clampComposeState()
		return nil, true
	case "u":
		return m.runComposeAction(compose.UpComposeAction), true
	case "i":
		return m.runComposeInspect(), true
	case "r":
		return m.runComposeAction(compose.RestartComposeAction), true
	case "p":
		return m.runComposeAction(compose.PullComposeAction), true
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
		return m.runComposeAction(compose.DownComposeAction), true
	case "esc":
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		m.Pages.Compose.Search.Query = ""
		m.Pages.Compose.StatusFilter = ""
		m.clampComposeState()
		return nil, true
	}

	return nil, false
}

func (m *Model) handleComposeSearchInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Compose.Search.Active = false
		m.Pages.Compose.Search.Query = ""
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		m.clampComposeState()
	case tea.KeyEnter:
		m.Pages.Compose.Search.Active = false
		m.clampComposeState()
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Compose.Search.Query)
		if len(query) > 0 {
			m.Pages.Compose.Search.Query = string(query[:len(query)-1])
		}
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		m.clampComposeState()
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Compose.Search.Query += searchInputText(msg)
		m.clearComposeFeedback()
		m.clearComposeLogs()
		m.clearComposeDetails()
		m.clampComposeState()
	}
}

func (m *Model) moveComposeSelection(delta int) {
	count := len(composepage.FilteredProjects(m.Snapshot.Projects, m.Pages.Compose))
	m.Pages.Compose.Selected = moveSelection(m.Pages.Compose.Selected, count, delta)
	m.Pages.Compose.PendingDown = false
	m.clearComposeLogs()
	m.clearComposeDetails()
}

func (m *Model) runComposeAction(action compose.ComposeAction) tea.Cmd {
	if m.Pages.Compose.Busy {
		return nil
	}

	selected := m.selectedProject()
	if selected == nil {
		m.setComposeActionError("no compose project selected")
		return nil
	}

	m.Pages.Compose.Busy = true
	m.Pages.Compose.PendingDown = false
	m.Pages.Compose.LastAction = ""
	m.Pages.Compose.LastError = ""
	m.clearComposeLogs()
	m.clearComposeDetails()

	return compose.RunComposeAction(m.Docker.Compose(), *selected, action)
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

	return compose.RunComposeLogs(m.Docker.Compose(), *project, types.ComposeLogsOptions{Tail: 200})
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

	return compose.RunComposeInspect(m.Docker.Compose(), *project)
}

func (m *Model) selectedProject() *types.Project {
	projects := composepage.FilteredProjects(m.Snapshot.Projects, m.Pages.Compose)
	if len(projects) == 0 {
		return nil
	}

	m.clampComposeState()
	return &projects[m.Pages.Compose.Selected]
}

func (m *Model) clampComposeState() {
	projects := composepage.FilteredProjects(m.Snapshot.Projects, m.Pages.Compose)
	count := len(projects)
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
		for _, project := range projects {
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
		for _, project := range projects {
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

func (m *Model) applyComposeAction(msg compose.ComposeActionMsg) tea.Cmd {
	m.Pages.Compose.Busy = false

	if msg.Err != "" {
		m.setComposeActionError(msg.Err)
		if msg.Action != compose.LogsComposeAction && msg.Action != compose.InspectComposeAction {
			return docker.Fetch(m.Docker)
		}
		return nil
	}

	m.applyComposeActionSuccess(msg)
	if msg.Action != compose.LogsComposeAction && msg.Action != compose.InspectComposeAction {
		return docker.Fetch(m.Docker)
	}

	return nil
}
