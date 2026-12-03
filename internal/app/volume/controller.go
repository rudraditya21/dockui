package volume

import (
	tea "github.com/charmbracelet/bubbletea"

	appshared "github.com/rudraditya21/dockui/internal/app/shared"
	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	dockervolume "github.com/rudraditya21/dockui/internal/docker/volume"
	volumepage "github.com/rudraditya21/dockui/internal/pages/volume"
	"github.com/rudraditya21/dockui/internal/types"
)

func HandleKey(state *volumepage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) (tea.Cmd, bool) {
	if state.InspectOpen {
		sections := volumepage.InspectSections(state.Details)
		switch msg.String() {
		case "j":
			state.InspectSection = appshared.MoveSelection(state.InspectSection, len(sections), 1)
			return nil, true
		case "k":
			state.InspectSection = appshared.MoveSelection(state.InspectSection, len(sections), -1)
			return nil, true
		case "enter", " ":
			key := components.SelectedDetailSectionKey(sections, state.InspectSection)
			state.InspectCollapsed = appshared.ToggleCollapsedSection(state.InspectCollapsed, key)
			return nil, true
		case "w":
			if state.InspectScroll > 0 {
				state.InspectScroll--
			}
			return nil, true
		case "s":
			state.InspectScroll++
			return nil, true
		case "i":
			return runInspect(state, snapshot, service), true
		case "esc":
			clearInspect(state)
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
		clearInspect(state)
		return nil, true
	case "j":
		moveSelection(state, snapshot, 1)
		return nil, true
	case "k":
		moveSelection(state, snapshot, -1)
		return nil, true
	case "i":
		return runInspect(state, snapshot, service), true
	case " ":
		toggleMark(state, snapshot)
		return nil, true
	case "c":
		state.Marked = nil
		state.PendingBulkRemove = false
		return nil, true
	case "f":
		state.ScopeFilter = volumepage.NextScopeFilter(state.ScopeFilter, snapshot.Volumes)
		clearFeedback(state)
		clearInspect(state)
		ClampState(state, snapshot)
		return nil, true
	case "o":
		state.SortMode = volumepage.NextSortMode(state.SortMode)
		clearFeedback(state)
		clearInspect(state)
		ClampState(state, snapshot)
		return nil, true
	case "d":
		if Selected(snapshot, state) == nil {
			return nil, true
		}
		state.PendingBulkRemove = false
		state.PendingRemove = true
		clearFeedback(state)
		state.PendingRemove = true
		return nil, true
	case "D":
		if len(markedNames(snapshot, state)) == 0 {
			setActionError(state, "no marked volumes")
			return nil, true
		}
		clearFeedback(state)
		state.PendingBulkRemove = true
		return nil, true
	case "y":
		switch {
		case state.PendingBulkRemove:
			state.PendingBulkRemove = false
			return runMarkedAction(state, snapshot, service, dockervolume.RemoveVolumeAction), true
		case state.PendingRemove:
			state.PendingRemove = false
			return runAction(state, snapshot, service, dockervolume.RemoveVolumeAction), true
		default:
			return nil, true
		}
	case "esc":
		clearFeedback(state)
		clearInspect(state)
		state.Search.Query = ""
		state.ScopeFilter = ""
		ClampState(state, snapshot)
		return nil, true
	}

	return nil, false
}

func ClampState(state *volumepage.State, snapshot types.Snapshot) {
	state.Marked = appshared.PruneMarked(state.Marked, snapshot.Volumes, func(item types.Volume) string {
		return item.Name
	})

	volumes := volumepage.FilteredVolumes(snapshot.Volumes, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		state.Selected,
		state.SelectedIdentity,
		volumes,
		func(item types.Volume) string { return item.Name },
	)
	count := len(volumes)
	if count == 0 {
		state.PendingRemove = false
		clearInspect(state)
		return
	}
	if len(state.Marked) == 0 {
		state.PendingBulkRemove = false
	}

	if state.InspectOpen && state.InspectVolume != "" && !containsVolume(volumes, state.InspectVolume) {
		clearInspect(state)
	}
}

func ApplyAction(state *volumepage.State, service *docker.Service, msg dockervolume.VolumeActionMsg) tea.Cmd {
	state.Busy = false

	if msg.Err != "" {
		setActionError(state, msg.Err)
		if msg.Output != "" {
			state.LastAction = msg.Output
		}
		if msg.Action != dockervolume.InspectVolumeAction {
			return docker.Fetch(service)
		}
		return nil
	}

	applyActionSuccess(state, msg)
	if msg.Action != dockervolume.InspectVolumeAction {
		return docker.Fetch(service)
	}

	return nil
}

func Selected(snapshot types.Snapshot, state *volumepage.State) *types.Volume {
	volumes := volumepage.FilteredVolumes(snapshot.Volumes, *state)
	if len(volumes) == 0 {
		return nil
	}

	ClampState(state, snapshot)
	selected := volumes[state.Selected]
	return &selected
}

func SelectedName(snapshot types.Snapshot, state *volumepage.State) string {
	selected := Selected(snapshot, state)
	if selected == nil {
		return ""
	}

	return selected.Name
}

func StatusTarget(snapshot types.Snapshot, state *volumepage.State) string {
	if count := len(markedNames(snapshot, state)); count > 0 {
		return appshared.PluralTarget(count, "volume")
	}

	return SelectedName(snapshot, state)
}

func handleSearchInput(state *volumepage.State, snapshot types.Snapshot, msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		state.Search.Active = false
		state.Search.Query = ""
		clearFeedback(state)
		clearInspect(state)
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
		clearInspect(state)
		ClampState(state, snapshot)
	case tea.KeyRunes, tea.KeySpace:
		state.Search.Query += appshared.SearchInputText(msg)
		clearFeedback(state)
		clearInspect(state)
		ClampState(state, snapshot)
	}
}

func moveSelection(state *volumepage.State, snapshot types.Snapshot, delta int) {
	volumes := volumepage.FilteredVolumes(snapshot.Volumes, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		appshared.MoveSelection(state.Selected, len(volumes), delta),
		"",
		volumes,
		func(item types.Volume) string { return item.Name },
	)
	state.PendingRemove = false
	state.PendingBulkRemove = false
	clearInspect(state)
}

func runAction(state *volumepage.State, snapshot types.Snapshot, service *docker.Service, action dockervolume.VolumeAction) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no volume selected")
		return nil
	}

	state.PendingRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearInspect(state)

	return dockervolume.RunVolumeAction(service.Volumes(), selected.Name, action)
}

func runInspect(state *volumepage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no volume selected")
		return nil
	}

	state.PendingRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)

	return dockervolume.RunVolumeInspect(service.Volumes(), selected.Name)
}

func runMarkedAction(state *volumepage.State, snapshot types.Snapshot, service *docker.Service, action dockervolume.VolumeAction) tea.Cmd {
	if state.Busy {
		return nil
	}

	targets := markedNames(snapshot, state)
	if len(targets) == 0 {
		setActionError(state, "no marked volumes")
		return nil
	}

	state.PendingRemove = false
	state.PendingBulkRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearInspect(state)

	return dockervolume.RunBulkVolumeAction(service.Volumes(), targets, action)
}

func applyActionSuccess(state *volumepage.State, msg dockervolume.VolumeActionMsg) {
	state.LastError = ""
	state.PendingBulkRemove = false

	if msg.Action == dockervolume.InspectVolumeAction {
		state.InspectOpen = true
		state.InspectVolume = msg.Volume
		state.InspectScroll = 0
		if msg.Details != nil {
			state.Details = *msg.Details
		}
		state.LastAction = "loaded details for " + msg.Volume
		return
	}

	clearInspect(state)
	if len(msg.Targets) > 0 {
		state.Marked = nil
	}

	state.LastAction = appshared.ActionSummary(msg.Output, string(msg.Action)+" "+msg.Volume)
}

func clearFeedback(state *volumepage.State) {
	state.PendingRemove = false
	state.PendingBulkRemove = false
	appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
}

func clearInspect(state *volumepage.State) {
	state.InspectOpen = false
	state.InspectVolume = ""
	state.InspectScroll = 0
	state.InspectSection = 0
	state.InspectCollapsed = nil
	state.Details = types.VolumeDetails{}
}

func setActionError(state *volumepage.State, message string) {
	appshared.SetActionError(&state.LastAction, &state.LastError, message)
}

func toggleMark(state *volumepage.State, snapshot types.Snapshot) {
	selected := Selected(snapshot, state)
	if selected == nil {
		return
	}

	state.Marked = appshared.ToggleMarked(state.Marked, selected.Name)
	state.PendingRemove = false
	state.PendingBulkRemove = false
}

func markedNames(snapshot types.Snapshot, state *volumepage.State) []string {
	return appshared.OrderedMarkedKeys(snapshot.Volumes, state.Marked, func(item types.Volume) string {
		return item.Name
	})
}

func containsVolume(items []types.Volume, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}

	return false
}
