package container

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	appshared "github.com/rudraditya21/dockui/internal/app/shared"
	"github.com/rudraditya21/dockui/internal/docker"
	dockercontainer "github.com/rudraditya21/dockui/internal/docker/container"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
	"github.com/rudraditya21/dockui/internal/types"
)

func HandleKey(state *containerpage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) (tea.Cmd, bool) {
	if state.DetailsOpen {
		switch msg.String() {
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

	if state.ExecOpen {
		if state.ExecPrompt.Active {
			return handleExecPromptInput(state, snapshot, service, msg), true
		}

		switch msg.String() {
		case "w":
			if state.ExecScroll > 0 {
				state.ExecScroll--
			}
			return nil, true
		case "s":
			state.ExecScroll++
			return nil, true
		case "e", "enter":
			state.ExecPrompt = containerpage.PromptState{
				Active: true,
				Value:  state.ExecCommand,
			}
			return nil, true
		case "r":
			if strings.TrimSpace(state.ExecCommand) == "" {
				state.ExecPrompt = containerpage.PromptState{Active: true}
				return nil, true
			}
			return runExec(state, snapshot, service, state.ExecCommand), true
		case "c":
			state.ExecOutput = ""
			state.ExecScroll = 0
			return nil, true
		case "esc":
			state.ExecPrompt = containerpage.PromptState{}
			clearExec(state)
			return nil, true
		}

		return nil, false
	}

	if state.LogsOpen {
		if state.LogSearch.Active {
			handleLogSearchInput(state, msg)
			return nil, true
		}

		switch msg.String() {
		case "w":
			if state.LogScroll > 0 {
				state.LogScroll--
			}
			return nil, true
		case "s":
			state.LogScroll++
			return nil, true
		case "/":
			state.LogSearch.Active = true
			return nil, true
		case "f":
			state.LogFollow = !state.LogFollow
			if state.LogFollow {
				return runLogs(state, snapshot, service), true
			}
			return nil, true
		case "t":
			state.LogTailIndex = containerpage.NextLogTailIndex(state.LogTailIndex)
			return runLogs(state, snapshot, service), true
		case "T":
			state.LogTimestamps = !state.LogTimestamps
			return runLogs(state, snapshot, service), true
		case "l":
			return runLogs(state, snapshot, service), true
		case "esc":
			if state.LogSearch.Query != "" {
				state.LogSearch.Query = ""
				state.LogScroll = 0
				return nil, true
			}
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
		state.PendingRemove = false
		state.PendingBulkRemove = false
		clearLogs(state)
		clearExec(state)
		return nil, true
	case "j":
		moveSelection(state, snapshot, 1)
		return nil, true
	case "k":
		moveSelection(state, snapshot, -1)
		return nil, true
	case " ":
		toggleMark(state, snapshot)
		return nil, true
	case "c":
		state.Marked = nil
		state.PendingBulkRemove = false
		return nil, true
	case "f":
		state.StatusFilter = containerpage.NextStatusFilter(state.StatusFilter, snapshot.Containers)
		state.PendingRemove = false
		state.PendingBulkRemove = false
		clearLogs(state)
		clearExec(state)
		ClampState(state, snapshot)
		return nil, true
	case "o":
		state.SortMode = containerpage.NextSortMode(state.SortMode)
		state.PendingRemove = false
		state.PendingBulkRemove = false
		clearLogs(state)
		clearExec(state)
		ClampState(state, snapshot)
		return nil, true
	case "e":
		return openExec(state, snapshot), true
	case "s":
		return runAction(state, snapshot, service, dockercontainer.StartContainerAction), true
	case "x":
		return runAction(state, snapshot, service, dockercontainer.StopContainerAction), true
	case "X":
		return runMarkedAction(state, snapshot, service, dockercontainer.StopContainerAction), true
	case "r":
		return runAction(state, snapshot, service, dockercontainer.RestartContainerAction), true
	case "d":
		if Selected(snapshot, state) == nil {
			return nil, true
		}
		state.PendingBulkRemove = false
		state.PendingRemove = true
		appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
		return nil, true
	case "D":
		if len(markedNames(snapshot, state)) == 0 {
			setActionError(state, "no marked containers")
			return nil, true
		}
		state.PendingRemove = false
		state.PendingBulkRemove = true
		appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
		return nil, true
	case "y":
		switch {
		case state.PendingBulkRemove:
			state.PendingBulkRemove = false
			return runMarkedAction(state, snapshot, service, dockercontainer.RemoveContainerAction), true
		case state.PendingRemove:
			state.PendingRemove = false
			return runAction(state, snapshot, service, dockercontainer.RemoveContainerAction), true
		default:
			return nil, true
		}
	case "l":
		if state.LogsOpen {
			clearLogs(state)
			return nil, true
		}
		return runLogs(state, snapshot, service), true
	case "i":
		return runInspect(state, snapshot, service), true
	case "esc":
		clearFeedback(state)
		clearLogs(state)
		clearDetails(state)
		clearExec(state)
		state.Search.Query = ""
		state.StatusFilter = ""
		ClampState(state, snapshot)
		return nil, true
	}

	return nil, false
}

func ClampState(state *containerpage.State, snapshot types.Snapshot) {
	state.Marked = appshared.PruneMarked(state.Marked, snapshot.Containers, func(item types.Container) string {
		return item.Name
	})

	containers := containerpage.FilteredContainers(snapshot.Containers, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		state.Selected,
		state.SelectedIdentity,
		containers,
		containerSelectionIdentity,
	)
	count := len(containers)
	if count == 0 {
		state.PendingRemove = false
		if len(state.Marked) == 0 {
			state.PendingBulkRemove = false
		}
		if state.LogsOpen {
			clearLogs(state)
		}
		if state.DetailsOpen {
			clearDetails(state)
		}
		if state.ExecOpen {
			clearExec(state)
		}
		return
	}

	if state.LogsOpen && state.LogsContainer != "" && !containsContainer(containers, state.LogsContainer) {
		clearLogs(state)
	}
	if state.DetailsOpen && state.DetailsContainer != "" && !containsContainer(containers, state.DetailsContainer) {
		clearDetails(state)
	}
	if state.ExecOpen && state.ExecContainer != "" && !containsContainer(containers, state.ExecContainer) {
		clearExec(state)
	}
}

func ApplyAction(state *containerpage.State, service *docker.Service, msg dockercontainer.ContainerActionMsg) tea.Cmd {
	state.Busy = false

	if msg.Err != "" {
		setActionError(state, msg.Err)
		if msg.Output != "" {
			state.LastAction = msg.Output
		}
		if msg.Action != dockercontainer.LogsContainerAction &&
			msg.Action != dockercontainer.InspectContainerAction &&
			msg.Action != dockercontainer.ExecContainerAction {
			return docker.Fetch(service)
		}
		return nil
	}

	applyActionSuccess(state, msg)
	if msg.Action != dockercontainer.LogsContainerAction &&
		msg.Action != dockercontainer.InspectContainerAction &&
		msg.Action != dockercontainer.ExecContainerAction {
		return docker.Fetch(service)
	}

	return nil
}

func FollowLogsCmd(state *containerpage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if !state.LogsOpen || !state.LogFollow || state.Busy {
		return nil
	}
	if Selected(snapshot, state) == nil {
		return nil
	}

	return runLogs(state, snapshot, service)
}

func ApplyLiveStats(snapshot *types.Snapshot, stats []types.ContainerLiveStats) {
	if len(snapshot.Containers) == 0 {
		return
	}

	statsByID := make(map[string]types.ContainerLiveStats, len(stats))
	for _, stat := range stats {
		statsByID[stat.ID] = stat
	}

	for i := range snapshot.Containers {
		item := &snapshot.Containers[i]
		if strings.TrimSpace(item.State) != "running" {
			item.CPU = "-"
			item.Memory = "-"
			item.MemoryPercent = "-"
			item.DiskIO = "-"
			item.NetworkIO = "-"
			continue
		}

		if stat, ok := statsByID[item.ID]; ok {
			item.CPU = stat.CPU
			item.Memory = stat.Memory
			item.MemoryPercent = stat.MemoryPercent
			item.DiskIO = stat.DiskIO
			item.NetworkIO = stat.NetworkIO
			continue
		}

	}
}

func PreserveLiveStats(snapshot *types.Snapshot, containers []types.Container) {
	stats := make([]types.ContainerLiveStats, 0, len(containers))
	for _, item := range containers {
		stats = append(stats, types.ContainerLiveStats{
			ID:            item.ID,
			CPU:           item.CPU,
			Memory:        item.Memory,
			MemoryPercent: item.MemoryPercent,
			DiskIO:        item.DiskIO,
			NetworkIO:     item.NetworkIO,
		})
	}
	ApplyLiveStats(snapshot, stats)
}

func Selected(snapshot types.Snapshot, state *containerpage.State) *types.Container {
	containers := containerpage.FilteredContainers(snapshot.Containers, *state)
	if len(containers) == 0 {
		return nil
	}

	ClampState(state, snapshot)
	selected := containers[state.Selected]
	return &selected
}

func SelectedName(snapshot types.Snapshot, state *containerpage.State) string {
	selected := Selected(snapshot, state)
	if selected == nil {
		return ""
	}

	return selected.Name
}

func StatusTarget(snapshot types.Snapshot, state *containerpage.State) string {
	if count := len(markedNames(snapshot, state)); count > 0 {
		return appshared.PluralTarget(count, "container")
	}

	return SelectedName(snapshot, state)
}

func handleExecPromptInput(state *containerpage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) tea.Cmd {
	switch msg.Type {
	case tea.KeyEsc:
		state.ExecPrompt = containerpage.PromptState{}
		if strings.TrimSpace(state.ExecCommand) == "" && strings.TrimSpace(state.ExecOutput) == "" {
			clearExec(state)
		}
		return nil
	case tea.KeyEnter:
		command := strings.TrimSpace(state.ExecPrompt.Value)
		if command == "" {
			setActionError(state, "exec command cannot be empty")
			return nil
		}
		state.ExecPrompt = containerpage.PromptState{}
		return runExec(state, snapshot, service, command)
	case tea.KeyBackspace, tea.KeyDelete:
		value := []rune(state.ExecPrompt.Value)
		if len(value) > 0 {
			state.ExecPrompt.Value = string(value[:len(value)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		state.ExecPrompt.Value += appshared.SearchInputText(msg)
	}

	return nil
}

func handleLogSearchInput(state *containerpage.State, msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		state.LogSearch.Active = false
		state.LogSearch.Query = ""
		state.LogScroll = 0
	case tea.KeyEnter:
		state.LogSearch.Active = false
		state.LogScroll = 0
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(state.LogSearch.Query)
		if len(query) > 0 {
			state.LogSearch.Query = string(query[:len(query)-1])
		}
		state.LogScroll = 0
	case tea.KeyRunes, tea.KeySpace:
		state.LogSearch.Query += appshared.SearchInputText(msg)
		state.LogScroll = 0
	}
}

func handleSearchInput(state *containerpage.State, snapshot types.Snapshot, msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		state.Search.Active = false
		state.Search.Query = ""
		state.PendingRemove = false
		state.PendingBulkRemove = false
		clearLogs(state)
		clearExec(state)
		ClampState(state, snapshot)
	case tea.KeyEnter:
		state.Search.Active = false
		ClampState(state, snapshot)
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(state.Search.Query)
		if len(query) > 0 {
			state.Search.Query = string(query[:len(query)-1])
		}
		state.PendingRemove = false
		state.PendingBulkRemove = false
		clearLogs(state)
		clearExec(state)
		ClampState(state, snapshot)
	case tea.KeyRunes, tea.KeySpace:
		state.Search.Query += appshared.SearchInputText(msg)
		state.PendingRemove = false
		state.PendingBulkRemove = false
		clearLogs(state)
		clearExec(state)
		ClampState(state, snapshot)
	}
}

func moveSelection(state *containerpage.State, snapshot types.Snapshot, delta int) {
	containers := containerpage.FilteredContainers(snapshot.Containers, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		appshared.MoveSelection(state.Selected, len(containers), delta),
		"",
		containers,
		containerSelectionIdentity,
	)
	state.PendingRemove = false
	state.PendingBulkRemove = false
	clearLogs(state)
	clearDetails(state)
	clearExec(state)
	state.ExecPrompt = containerpage.PromptState{}
}

func containerSelectionIdentity(item types.Container) string {
	if item.ID != "" {
		return item.ID
	}
	return item.Name
}

func runAction(state *containerpage.State, snapshot types.Snapshot, service *docker.Service, action dockercontainer.ContainerAction) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no container selected")
		return nil
	}

	state.PendingRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	state.ExecPrompt = containerpage.PromptState{}
	clearExec(state)

	return dockercontainer.RunContainerAction(service.Containers(), selected.Name, action)
}

func runLogs(state *containerpage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no container selected")
		return nil
	}
	if selected.State != "running" {
		setActionError(state, "logs require a running container")
		return nil
	}

	state.PendingRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearDetails(state)
	clearExec(state)
	state.ExecPrompt = containerpage.PromptState{}

	return dockercontainer.RunContainerLogs(service.Containers(), selected.Name, containerpage.LogsOptions(*state))
}

func runInspect(state *containerpage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no container selected")
		return nil
	}

	state.PendingRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearLogs(state)
	clearExec(state)
	state.ExecPrompt = containerpage.PromptState{}

	return dockercontainer.RunContainerInspect(service.Containers(), selected.Name)
}

func runExec(state *containerpage.State, snapshot types.Snapshot, service *docker.Service, command string) tea.Cmd {
	if state.Busy {
		return nil
	}

	containerName := ""
	containerState := ""
	if state.ExecOpen && state.ExecContainer != "" {
		containerName = state.ExecContainer
		for _, item := range snapshot.Containers {
			if item.Name == containerName {
				containerState = item.State
				break
			}
		}
		if containerState == "" {
			setActionError(state, "selected container is no longer available")
			return nil
		}
	} else {
		selected := Selected(snapshot, state)
		if selected == nil {
			setActionError(state, "no container selected")
			return nil
		}
		containerName = selected.Name
		containerState = selected.State
	}
	if containerState != "running" {
		setActionError(state, "exec requires a running container")
		return nil
	}

	state.PendingRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearLogs(state)
	clearDetails(state)
	state.ExecOpen = true
	state.ExecContainer = containerName
	state.ExecCommand = command
	state.ExecOutput = ""
	state.ExecScroll = 0

	return dockercontainer.RunContainerExec(service.Containers(), containerName, command)
}

func runMarkedAction(state *containerpage.State, snapshot types.Snapshot, service *docker.Service, action dockercontainer.ContainerAction) tea.Cmd {
	if state.Busy {
		return nil
	}

	targets := markedNames(snapshot, state)
	if len(targets) == 0 {
		setActionError(state, "no marked containers")
		return nil
	}

	state.PendingRemove = false
	state.PendingBulkRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)

	return dockercontainer.RunBulkContainerAction(service.Containers(), targets, action)
}

func openExec(state *containerpage.State, snapshot types.Snapshot) tea.Cmd {
	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no container selected")
		return nil
	}
	if selected.State != "running" {
		setActionError(state, "exec requires a running container")
		return nil
	}

	lastCommand := ""
	if state.ExecContainer == selected.Name {
		lastCommand = state.ExecCommand
	}

	clearFeedback(state)
	clearLogs(state)
	clearDetails(state)
	clearExec(state)
	state.ExecOpen = true
	state.ExecContainer = selected.Name
	state.ExecCommand = lastCommand
	state.ExecPrompt = containerpage.PromptState{
		Active: true,
		Value:  lastCommand,
	}

	return nil
}

func applyActionSuccess(state *containerpage.State, msg dockercontainer.ContainerActionMsg) {
	state.LastError = ""
	state.PendingBulkRemove = false

	switch msg.Action {
	case dockercontainer.InspectContainerAction:
		clearExec(state)
		clearLogs(state)
		state.DetailsOpen = true
		state.DetailsContainer = msg.Container
		state.DetailsScroll = 0
		if msg.Details != nil {
			state.Details = *msg.Details
		}
		state.LastAction = "loaded details for " + msg.Container
	case dockercontainer.LogsContainerAction:
		clearExec(state)
		clearDetails(state)
		state.LogsOpen = true
		state.LogsContainer = msg.Container
		state.LogsOutput = msg.Output
		if msg.Logs.Tail > 0 {
			state.LogTailIndex = containerpage.LogTailIndexForSize(msg.Logs.Tail)
		}
		state.LogTimestamps = msg.Logs.Timestamps
		state.LastAction = "loaded logs for " + msg.Container
	case dockercontainer.ExecContainerAction:
		clearDetails(state)
		clearLogs(state)
		state.ExecOpen = true
		state.ExecContainer = msg.Container
		state.ExecCommand = msg.Command
		state.ExecOutput = msg.Output
		state.ExecScroll = 0
		state.LastAction = "ran exec command in " + msg.Container
	default:
		clearExec(state)
		clearLogs(state)
		clearDetails(state)
		if len(msg.Targets) > 0 {
			state.Marked = nil
		}
		state.LastAction = appshared.ActionSummary(msg.Output, string(msg.Action)+" "+msg.Container)
	}
}

func clearLogs(state *containerpage.State) {
	state.LogsOpen = false
	state.LogsOutput = ""
	state.LogsContainer = ""
	state.LogScroll = 0
	state.LogFollow = false
	state.LogSearch = containerpage.SearchState{}
}

func clearDetails(state *containerpage.State) {
	state.DetailsOpen = false
	state.DetailsContainer = ""
	state.DetailsScroll = 0
	state.Details = types.ContainerDetails{}
}

func clearExec(state *containerpage.State) {
	state.ExecOpen = false
	state.ExecContainer = ""
	state.ExecCommand = ""
	state.ExecOutput = ""
	state.ExecScroll = 0
	state.ExecPrompt = containerpage.PromptState{}
}

func clearFeedback(state *containerpage.State) {
	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.ExecPrompt = containerpage.PromptState{}
	appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
}

func setActionError(state *containerpage.State, message string) {
	appshared.SetActionError(&state.LastAction, &state.LastError, message)
}

func toggleMark(state *containerpage.State, snapshot types.Snapshot) {
	selected := Selected(snapshot, state)
	if selected == nil {
		return
	}

	state.Marked = appshared.ToggleMarked(state.Marked, selected.Name)
	state.PendingRemove = false
	state.PendingBulkRemove = false
}

func markedNames(snapshot types.Snapshot, state *containerpage.State) []string {
	return appshared.OrderedMarkedKeys(snapshot.Containers, state.Marked, func(item types.Container) string {
		return item.Name
	})
}

func containsContainer(items []types.Container, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}

	return false
}
