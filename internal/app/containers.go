package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/docker/container"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
	"github.com/rudraditya21/dockui/internal/types"
)

func (m *Model) handleContainersKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Containers.DetailsOpen {
		switch msg.String() {
		case "w":
			if m.Pages.Containers.DetailsScroll > 0 {
				m.Pages.Containers.DetailsScroll--
			}
			return nil, true
		case "s":
			m.Pages.Containers.DetailsScroll++
			return nil, true
		case "i":
			return m.runContainerInspect(), true
		case "esc":
			m.clearContainerDetails()
			return nil, true
		}

		return nil, false
	}

	if m.Pages.Containers.ExecOpen {
		if m.Pages.Containers.ExecPrompt.Active {
			return m.handleContainerExecPromptInput(msg), true
		}

		switch msg.String() {
		case "w":
			if m.Pages.Containers.ExecScroll > 0 {
				m.Pages.Containers.ExecScroll--
			}
			return nil, true
		case "s":
			m.Pages.Containers.ExecScroll++
			return nil, true
		case "e":
			m.Pages.Containers.ExecPrompt = containerpage.PromptState{
				Active: true,
				Value:  m.Pages.Containers.ExecCommand,
			}
			return nil, true
		case "enter":
			m.Pages.Containers.ExecPrompt = containerpage.PromptState{
				Active: true,
				Value:  m.Pages.Containers.ExecCommand,
			}
			return nil, true
		case "r":
			if strings.TrimSpace(m.Pages.Containers.ExecCommand) == "" {
				m.Pages.Containers.ExecPrompt = containerpage.PromptState{Active: true}
				return nil, true
			}
			return m.runContainerExec(m.Pages.Containers.ExecCommand), true
		case "c":
			m.Pages.Containers.ExecOutput = ""
			m.Pages.Containers.ExecScroll = 0
			return nil, true
		case "esc":
			m.Pages.Containers.ExecPrompt = containerpage.PromptState{}
			m.clearContainerExec()
			return nil, true
		}

		return nil, false
	}

	if m.Pages.Containers.LogsOpen {
		if m.Pages.Containers.LogSearch.Active {
			m.handleContainerLogSearchInput(msg)
			return nil, true
		}

		switch msg.String() {
		case "w":
			if m.Pages.Containers.LogScroll > 0 {
				m.Pages.Containers.LogScroll--
			}
			return nil, true
		case "s":
			m.Pages.Containers.LogScroll++
			return nil, true
		case "/":
			m.Pages.Containers.LogSearch.Active = true
			return nil, true
		case "f":
			m.Pages.Containers.LogFollow = !m.Pages.Containers.LogFollow
			if m.Pages.Containers.LogFollow {
				return m.runContainerLogs(), true
			}
			return nil, true
		case "t":
			m.Pages.Containers.LogTailIndex = containerpage.NextLogTailIndex(m.Pages.Containers.LogTailIndex)
			return m.runContainerLogs(), true
		case "T":
			m.Pages.Containers.LogTimestamps = !m.Pages.Containers.LogTimestamps
			return m.runContainerLogs(), true
		case "l":
			return m.runContainerLogs(), true
		case "esc":
			if m.Pages.Containers.LogSearch.Query != "" {
				m.Pages.Containers.LogSearch.Query = ""
				m.Pages.Containers.LogScroll = 0
				return nil, true
			}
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
		m.Pages.Containers.PendingBulkRemove = false
		m.clearContainerLogs()
		m.clearContainerExec()
		return nil, true
	case "j":
		m.moveContainerSelection(1)
		return nil, true
	case "k":
		m.moveContainerSelection(-1)
		return nil, true
	case " ":
		m.toggleContainerMark()
		return nil, true
	case "c":
		m.Pages.Containers.Marked = nil
		m.Pages.Containers.PendingBulkRemove = false
		return nil, true
	case "f":
		m.Pages.Containers.StatusFilter = containerpage.NextStatusFilter(m.Pages.Containers.StatusFilter, m.Snapshot.Containers)
		m.Pages.Containers.PendingRemove = false
		m.Pages.Containers.PendingBulkRemove = false
		m.clearContainerLogs()
		m.clearContainerExec()
		m.clampContainerState()
		return nil, true
	case "o":
		m.Pages.Containers.SortMode = containerpage.NextSortMode(m.Pages.Containers.SortMode)
		m.Pages.Containers.PendingRemove = false
		m.Pages.Containers.PendingBulkRemove = false
		m.clearContainerLogs()
		m.clearContainerExec()
		m.clampContainerState()
		return nil, true
	case "e":
		return m.openContainerExec(), true
	case "s":
		return m.runContainerAction(container.StartContainerAction), true
	case "x":
		return m.runContainerAction(container.StopContainerAction), true
	case "X":
		return m.runMarkedContainerAction(container.StopContainerAction), true
	case "r":
		return m.runContainerAction(container.RestartContainerAction), true
	case "d":
		if m.selectedContainer() == nil {
			return nil, true
		}
		m.Pages.Containers.PendingBulkRemove = false
		m.Pages.Containers.PendingRemove = true
		m.Pages.Containers.LastAction = ""
		m.Pages.Containers.LastError = ""
		return nil, true
	case "D":
		if len(m.markedContainerNames()) == 0 {
			m.setContainerActionError("no marked containers")
			return nil, true
		}
		m.Pages.Containers.PendingRemove = false
		m.Pages.Containers.PendingBulkRemove = true
		m.Pages.Containers.LastAction = ""
		m.Pages.Containers.LastError = ""
		return nil, true
	case "y":
		switch {
		case m.Pages.Containers.PendingBulkRemove:
			m.Pages.Containers.PendingBulkRemove = false
			return m.runMarkedContainerAction(container.RemoveContainerAction), true
		case m.Pages.Containers.PendingRemove:
			m.Pages.Containers.PendingRemove = false
			return m.runContainerAction(container.RemoveContainerAction), true
		default:
			return nil, true
		}
	case "l":
		if m.Pages.Containers.LogsOpen {
			m.clearContainerLogs()
			return nil, true
		}
		return m.runContainerLogs(), true
	case "i":
		return m.runContainerInspect(), true
	case "esc":
		m.clearContainerFeedback()
		m.clearContainerLogs()
		m.clearContainerDetails()
		m.clearContainerExec()
		m.Pages.Containers.Search.Query = ""
		m.Pages.Containers.StatusFilter = ""
		m.clampContainerState()
		return nil, true
	}

	return nil, false
}

func (m *Model) handleContainerExecPromptInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Containers.ExecPrompt = containerpage.PromptState{}
		if strings.TrimSpace(m.Pages.Containers.ExecCommand) == "" && strings.TrimSpace(m.Pages.Containers.ExecOutput) == "" {
			m.clearContainerExec()
		}
		return nil
	case tea.KeyEnter:
		command := strings.TrimSpace(m.Pages.Containers.ExecPrompt.Value)
		if command == "" {
			m.setContainerActionError("exec command cannot be empty")
			return nil
		}
		m.Pages.Containers.ExecPrompt = containerpage.PromptState{}
		return m.runContainerExec(command)
	case tea.KeyBackspace, tea.KeyDelete:
		value := []rune(m.Pages.Containers.ExecPrompt.Value)
		if len(value) > 0 {
			m.Pages.Containers.ExecPrompt.Value = string(value[:len(value)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Containers.ExecPrompt.Value += searchInputText(msg)
	}

	return nil
}

func (m *Model) handleContainerLogSearchInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Containers.LogSearch.Active = false
		m.Pages.Containers.LogSearch.Query = ""
		m.Pages.Containers.LogScroll = 0
	case tea.KeyEnter:
		m.Pages.Containers.LogSearch.Active = false
		m.Pages.Containers.LogScroll = 0
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Containers.LogSearch.Query)
		if len(query) > 0 {
			m.Pages.Containers.LogSearch.Query = string(query[:len(query)-1])
		}
		m.Pages.Containers.LogScroll = 0
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Containers.LogSearch.Query += searchInputText(msg)
		m.Pages.Containers.LogScroll = 0
	}
}

func (m *Model) handleContainerSearchInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Containers.Search.Active = false
		m.Pages.Containers.Search.Query = ""
		m.Pages.Containers.PendingRemove = false
		m.Pages.Containers.PendingBulkRemove = false
		m.clearContainerLogs()
		m.clearContainerExec()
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
		m.Pages.Containers.PendingBulkRemove = false
		m.clearContainerLogs()
		m.clearContainerExec()
		m.clampContainerState()
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Containers.Search.Query += searchInputText(msg)
		m.Pages.Containers.PendingRemove = false
		m.Pages.Containers.PendingBulkRemove = false
		m.clearContainerLogs()
		m.clearContainerExec()
		m.clampContainerState()
	}
}

func (m *Model) moveContainerSelection(delta int) {
	count := len(containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers))
	m.Pages.Containers.Selected = moveSelection(m.Pages.Containers.Selected, count, delta)
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.PendingBulkRemove = false
	m.clearContainerLogs()
	m.clearContainerDetails()
	m.clearContainerExec()
	m.Pages.Containers.ExecPrompt = containerpage.PromptState{}
}

func (m *Model) runContainerAction(action container.ContainerAction) tea.Cmd {
	if m.Pages.Containers.Busy {
		return nil
	}

	selected := m.selectedContainer()
	if selected == nil {
		m.setContainerActionError("no container selected")
		return nil
	}

	m.Pages.Containers.Busy = true
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""
	m.Pages.Containers.ExecPrompt = containerpage.PromptState{}
	m.clearContainerExec()

	return container.RunContainerAction(m.Docker.Containers(), selected.Name, action)
}

func (m *Model) runContainerLogs() tea.Cmd {
	if m.Pages.Containers.Busy {
		return nil
	}

	selected := m.selectedContainer()
	if selected == nil {
		m.setContainerActionError("no container selected")
		return nil
	}
	if selected.State != "running" {
		m.setContainerActionError("logs require a running container")
		return nil
	}

	m.Pages.Containers.Busy = true
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""
	m.clearContainerDetails()
	m.clearContainerExec()
	m.Pages.Containers.ExecPrompt = containerpage.PromptState{}

	return container.RunContainerLogs(m.Docker.Containers(), selected.Name, containerpage.LogsOptions(m.Pages.Containers))
}

func (m *Model) runContainerInspect() tea.Cmd {
	if m.Pages.Containers.Busy {
		return nil
	}

	selected := m.selectedContainer()
	if selected == nil {
		m.setContainerActionError("no container selected")
		return nil
	}

	m.Pages.Containers.Busy = true
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""
	m.clearContainerLogs()
	m.clearContainerExec()
	m.Pages.Containers.ExecPrompt = containerpage.PromptState{}

	return container.RunContainerInspect(m.Docker.Containers(), selected.Name)
}

func (m *Model) runContainerExec(command string) tea.Cmd {
	if m.Pages.Containers.Busy {
		return nil
	}

	containerName := ""
	containerState := ""
	if m.Pages.Containers.ExecOpen && m.Pages.Containers.ExecContainer != "" {
		containerName = m.Pages.Containers.ExecContainer
		for _, container := range m.Snapshot.Containers {
			if container.Name == containerName {
				containerState = container.State
				break
			}
		}
		if containerState == "" {
			m.setContainerActionError("selected container is no longer available")
			return nil
		}
	} else {
		container := m.selectedContainer()
		if container == nil {
			m.setContainerActionError("no container selected")
			return nil
		}
		containerName = container.Name
		containerState = container.State
	}
	if containerState != "running" {
		m.setContainerActionError("exec requires a running container")
		return nil
	}

	m.Pages.Containers.Busy = true
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""
	m.clearContainerLogs()
	m.clearContainerDetails()
	m.Pages.Containers.ExecOpen = true
	m.Pages.Containers.ExecContainer = containerName
	m.Pages.Containers.ExecCommand = command
	m.Pages.Containers.ExecOutput = ""
	m.Pages.Containers.ExecScroll = 0

	return container.RunContainerExec(m.Docker.Containers(), containerName, command)
}

func (m *Model) runMarkedContainerAction(action container.ContainerAction) tea.Cmd {
	if m.Pages.Containers.Busy {
		return nil
	}

	targets := m.markedContainerNames()
	if len(targets) == 0 {
		m.setContainerActionError("no marked containers")
		return nil
	}

	m.Pages.Containers.Busy = true
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.PendingBulkRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""

	return container.RunBulkContainerAction(m.Docker.Containers(), targets, action)
}

func (m *Model) selectedContainer() *types.Container {
	containers := containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers)
	if len(containers) == 0 {
		return nil
	}

	m.clampContainerState()

	return &containers[m.Pages.Containers.Selected]
}

func (m *Model) clampContainerState() {
	m.Pages.Containers.Marked = pruneMarked(m.Pages.Containers.Marked, m.Snapshot.Containers, func(container types.Container) string {
		return container.Name
	})

	count := len(containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers))
	if count == 0 {
		m.Pages.Containers.Selected = clampSelection(m.Pages.Containers.Selected, count)
		m.Pages.Containers.PendingRemove = false
		if len(m.Pages.Containers.Marked) == 0 {
			m.Pages.Containers.PendingBulkRemove = false
		}
		if m.Pages.Containers.LogsOpen {
			m.clearContainerLogs()
		}
		if m.Pages.Containers.DetailsOpen {
			m.clearContainerDetails()
		}
		if m.Pages.Containers.ExecOpen {
			m.clearContainerExec()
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

	if m.Pages.Containers.DetailsOpen && m.Pages.Containers.DetailsContainer != "" {
		found := false
		for _, container := range containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers) {
			if container.Name == m.Pages.Containers.DetailsContainer {
				found = true
				break
			}
		}
		if !found {
			m.clearContainerDetails()
		}
	}

	if m.Pages.Containers.ExecOpen && m.Pages.Containers.ExecContainer != "" {
		found := false
		for _, container := range containerpage.FilteredContainers(m.Snapshot.Containers, m.Pages.Containers) {
			if container.Name == m.Pages.Containers.ExecContainer {
				found = true
				break
			}
		}
		if !found {
			m.clearContainerExec()
		}
	}
}

func (m *Model) applyContainerAction(msg container.ContainerActionMsg) tea.Cmd {
	m.Pages.Containers.Busy = false

	if msg.Err != "" {
		m.setContainerActionError(msg.Err)
		if msg.Output != "" {
			m.Pages.Containers.LastAction = msg.Output
		}
		if msg.Action != container.LogsContainerAction && msg.Action != container.InspectContainerAction && msg.Action != container.ExecContainerAction {
			return docker.Fetch(m.Docker)
		}
		return nil
	}

	m.applyContainerActionSuccess(msg)
	if msg.Action != container.LogsContainerAction && msg.Action != container.InspectContainerAction && msg.Action != container.ExecContainerAction {
		return docker.Fetch(m.Docker)
	}

	return nil
}

func (m *Model) followContainerLogsCmd() tea.Cmd {
	if !m.Pages.Containers.LogsOpen || !m.Pages.Containers.LogFollow || m.Pages.Containers.Busy {
		return nil
	}

	if m.selectedContainer() == nil {
		return nil
	}

	return m.runContainerLogs()
}

func containerLogTailIndex(tail int) int {
	return containerpage.LogTailIndexForSize(tail)
}

func (m *Model) openContainerExec() tea.Cmd {
	container := m.selectedContainer()
	if container == nil {
		m.setContainerActionError("no container selected")
		return nil
	}
	if container.State != "running" {
		m.setContainerActionError("exec requires a running container")
		return nil
	}

	lastCommand := ""
	if m.Pages.Containers.ExecContainer == container.Name {
		lastCommand = m.Pages.Containers.ExecCommand
	}

	m.clearContainerFeedback()
	m.clearContainerLogs()
	m.clearContainerDetails()
	m.clearContainerExec()
	m.Pages.Containers.ExecOpen = true
	m.Pages.Containers.ExecContainer = container.Name
	m.Pages.Containers.ExecCommand = lastCommand
	m.Pages.Containers.ExecPrompt = containerpage.PromptState{
		Active: true,
		Value:  lastCommand,
	}

	return nil
}
