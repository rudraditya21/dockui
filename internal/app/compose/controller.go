package compose

import (
	tea "github.com/charmbracelet/bubbletea"

	appshared "github.com/rudraditya21/dockui/internal/app/shared"
	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	dockercompose "github.com/rudraditya21/dockui/internal/docker/compose"
	composepage "github.com/rudraditya21/dockui/internal/pages/compose"
	"github.com/rudraditya21/dockui/internal/types"
)

func HandleKey(state *composepage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) (tea.Cmd, bool) {
	if state.DetailsOpen {
		sections := composepage.DetailsSections(state.Details)
		switch msg.String() {
		case "j":
			state.DetailsSection = appshared.MoveSelection(state.DetailsSection, len(sections), 1)
			return nil, true
		case "k":
			state.DetailsSection = appshared.MoveSelection(state.DetailsSection, len(sections), -1)
			return nil, true
		case "enter", " ":
			key := components.SelectedDetailSectionKey(sections, state.DetailsSection)
			state.DetailsCollapsed = appshared.ToggleCollapsedSection(state.DetailsCollapsed, key)
			return nil, true
		case "w":
			if state.DetailsScroll > 0 {
				state.DetailsScroll--
			}
			return nil, true
		case "s":
			state.DetailsScroll++
			return nil, true
		case "i":
			return runInspect(state, snapshot, service), true
		case "esc":
			clearDetails(state)
			return nil, true
		}

		return nil, false
	}

	if state.LogsOpen {
		switch msg.String() {
		case "w":
			if state.LogScroll > 0 {
				state.LogScroll--
			}
			return nil, true
		case "s":
			state.LogScroll++
			return nil, true
		case "l":
			return runLogs(state, snapshot, service), true
		case "esc":
			clearLogs(state)
			return nil, true
		}

		return nil, false
	}

	if state.Search.Active {
		handleSearchInput(state, snapshot, msg)
		return nil, true
	}

	switch msg.String() {
	case "/":
		state.Search.Active = true
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		return nil, true
	case "j":
		moveSelection(state, snapshot, 1)
		return nil, true
	case "k":
		moveSelection(state, snapshot, -1)
		return nil, true
	case "f":
		state.StatusFilter = composepage.NextStatusFilter(state.StatusFilter, snapshot.Projects)
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		ClampState(state, snapshot)
		return nil, true
	case "o":
		state.SortMode = composepage.NextSortMode(state.SortMode)
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		ClampState(state, snapshot)
		return nil, true
	case "u":
		return runAction(state, snapshot, service, dockercompose.UpComposeAction), true
	case "i":
		return runInspect(state, snapshot, service), true
	case "r":
		return runAction(state, snapshot, service, dockercompose.RestartComposeAction), true
	case "p":
		return runAction(state, snapshot, service, dockercompose.PullComposeAction), true
	case "l":
		return runLogs(state, snapshot, service), true
	case "d":
		if Selected(snapshot, state) == nil {
			return nil, true
		}
		clearFeedback(state)
		state.PendingDown = true
		return nil, true
	case "y":
		if !state.PendingDown {
			return nil, true
		}
		state.PendingDown = false
		return runAction(state, snapshot, service, dockercompose.DownComposeAction), true
	case "esc":
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		state.Search.Query = ""
		state.StatusFilter = ""
		ClampState(state, snapshot)
		return nil, true
	}

	return nil, false
}

func ClampState(state *composepage.State, snapshot types.Snapshot) {
	projects := composepage.FilteredProjects(snapshot.Projects, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		state.Selected,
		state.SelectedIdentity,
		projects,
		func(item types.Project) string { return item.Name },
	)
	count := len(projects)
	if count == 0 {
		state.PendingDown = false
		if state.LogsOpen {
			clearLogs(state)
		}
		return
	}

	if state.LogsOpen && state.LogsProject != "" && !containsProject(projects, state.LogsProject) {
		clearLogs(state)
	}
	if state.DetailsOpen && state.DetailsProject != "" && !containsProject(projects, state.DetailsProject) {
		clearDetails(state)
	}
}

func ApplyAction(state *composepage.State, service *docker.Service, msg dockercompose.ComposeActionMsg) tea.Cmd {
	state.Busy = false

	if msg.Err != "" {
		setActionError(state, msg.Err)
		if msg.Action != dockercompose.LogsComposeAction && msg.Action != dockercompose.InspectComposeAction {
			return docker.Fetch(service)
		}
		return nil
	}

	applyActionSuccess(state, msg)
	if msg.Action != dockercompose.LogsComposeAction && msg.Action != dockercompose.InspectComposeAction {
		return docker.Fetch(service)
	}

	return nil
}

func Selected(snapshot types.Snapshot, state *composepage.State) *types.Project {
	projects := composepage.FilteredProjects(snapshot.Projects, *state)
	if len(projects) == 0 {
		return nil
	}

	ClampState(state, snapshot)
	selected := projects[state.Selected]
	return &selected
}

func SelectedName(snapshot types.Snapshot, state *composepage.State) string {
	selected := Selected(snapshot, state)
	if selected == nil {
		return ""
	}

	return selected.Name
}

func handleSearchInput(state *composepage.State, snapshot types.Snapshot, msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		state.Search.Active = false
		state.Search.Query = ""
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		ClampState(state, snapshot)
	case tea.KeyEnter:
		state.Search.Active = false
		ClampState(state, snapshot)
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(state.Search.Query)
		if len(query) > 0 {
			state.Search.Query = string(query[:len(query)-1])
		}
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		ClampState(state, snapshot)
	case tea.KeyRunes, tea.KeySpace:
		state.Search.Query += appshared.SearchInputText(msg)
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		ClampState(state, snapshot)
	}
}

func moveSelection(state *composepage.State, snapshot types.Snapshot, delta int) {
	projects := composepage.FilteredProjects(snapshot.Projects, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		appshared.MoveSelection(state.Selected, len(projects), delta),
		"",
		projects,
		func(item types.Project) string { return item.Name },
	)
	state.PendingDown = false
	clearLogs(state)
	clearDetails(state)
}

func runAction(state *composepage.State, snapshot types.Snapshot, service *docker.Service, action dockercompose.ComposeAction) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no compose project selected")
		return nil
	}

	state.PendingDown = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearLogs(state)
	clearDetails(state)

	return dockercompose.RunComposeAction(service.Compose(), *selected, action)
}

func runLogs(state *composepage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no compose project selected")
		return nil
	}

	state.PendingDown = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearDetails(state)

	return dockercompose.RunComposeLogs(service.Compose(), *selected, types.ComposeLogsOptions{Tail: 200})
}

func runInspect(state *composepage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no compose project selected")
		return nil
	}

	state.PendingDown = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearLogs(state)

	return dockercompose.RunComposeInspect(service.Compose(), *selected)
}

func applyActionSuccess(state *composepage.State, msg dockercompose.ComposeActionMsg) {
	state.LastError = ""

	if msg.Action == dockercompose.InspectComposeAction {
		clearLogs(state)
		state.DetailsOpen = true
		state.DetailsProject = msg.Project.Name
		state.DetailsScroll = 0
		if msg.Details != nil {
			state.Details = *msg.Details
		}
		state.LastAction = "loaded details for " + msg.Project.Name
		return
	}

	if msg.Action == dockercompose.LogsComposeAction {
		clearDetails(state)
		state.LogsOpen = true
		state.LogsProject = msg.Project.Name
		state.LogsOutput = msg.Output
		state.LogScroll = 0
		state.LogTailLines = msg.Logs.Tail
		state.LastAction = "loaded logs for " + msg.Project.Name
		return
	}

	clearLogs(state)
	clearDetails(state)
	state.LastAction = appshared.ActionSummary(msg.Output, string(msg.Action)+" "+msg.Project.Name)
}

func clearFeedback(state *composepage.State) {
	state.PendingDown = false
	appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
}

func clearLogs(state *composepage.State) {
	state.LogsOpen = false
	state.LogsProject = ""
	state.LogsOutput = ""
	state.LogScroll = 0
	state.LogTailLines = 0
}

func clearDetails(state *composepage.State) {
	state.DetailsOpen = false
	state.DetailsProject = ""
	state.DetailsScroll = 0
	state.DetailsSection = 0
	state.DetailsCollapsed = nil
	state.Details = types.ComposeDetails{}
}

func setActionError(state *composepage.State, message string) {
	appshared.SetActionError(&state.LastAction, &state.LastError, message)
}

func containsProject(items []types.Project, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}

	return false
}
