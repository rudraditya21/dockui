package system

import (
	tea "github.com/charmbracelet/bubbletea"

	appshared "github.com/rudraditya21/dockui/internal/app/shared"
	"github.com/rudraditya21/dockui/internal/docker"
	settingspage "github.com/rudraditya21/dockui/internal/pages/settings"
	"github.com/rudraditya21/dockui/internal/types"
)

func HandleKey(state *settingspage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) (tea.Cmd, bool) {
	if !state.DockerLoaded || !snapshot.Info.Connected {
		switch msg.String() {
		case "esc":
			clearFeedback(state)
			return nil, true
		}
		return nil, false
	}

	if state.PendingAction != "" {
		switch msg.String() {
		case "y":
			action := state.PendingAction
			state.PendingAction = ""
			return runCleanup(state, snapshot, service, action), true
		case "esc":
			state.PendingAction = ""
			return nil, true
		}
		return nil, true
	}

	switch msg.String() {
	case "j":
		moveSelection(state, snapshot, 1)
		return nil, true
	case "k":
		moveSelection(state, snapshot, -1)
		return nil, true
	case "p", "enter":
		item := SelectedCleanup(snapshot, state)
		if item == nil {
			return nil, true
		}
		clearFeedback(state)
		state.PendingAction = item.Action
		return nil, true
	case "esc":
		clearFeedback(state)
		return nil, true
	}

	return nil, false
}

func ClampState(state *settingspage.State, snapshot types.Snapshot) {
	items := settingspage.CleanupItems(snapshot)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		state.Selected,
		state.SelectedIdentity,
		items,
		func(item settingspage.CleanupItem) string { return string(item.Action) },
	)
	count := len(items)
	if count == 0 || !snapshot.Info.Connected {
		state.PendingAction = ""
	}
}

func SelectedCleanup(snapshot types.Snapshot, state *settingspage.State) *settingspage.CleanupItem {
	items := settingspage.CleanupItems(snapshot)
	if len(items) == 0 {
		return nil
	}

	ClampState(state, snapshot)
	return &items[state.Selected]
}

func SelectedCleanupName(snapshot types.Snapshot, state *settingspage.State) string {
	item := SelectedCleanup(snapshot, state)
	if item == nil {
		return ""
	}

	return item.Title
}

func ApplyCleanup(state *settingspage.State, service *docker.Service, msg docker.CleanupActionMsg) tea.Cmd {
	state.Busy = false

	if msg.Err != "" {
		setActionError(state, msg.Err)
		if msg.Output != "" {
			state.LastAction = msg.Output
		}
		return nil
	}

	state.LastError = ""
	state.LastAction = appshared.ActionSummary(msg.Output, settingspage.CleanupTitle(msg.Action))
	return docker.Fetch(service)
}

func clearFeedback(state *settingspage.State) {
	state.PendingAction = ""
	appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
}

func setActionError(state *settingspage.State, message string) {
	appshared.SetActionError(&state.LastAction, &state.LastError, message)
}

func moveSelection(state *settingspage.State, snapshot types.Snapshot, delta int) {
	items := settingspage.CleanupItems(snapshot)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		appshared.MoveSelection(state.Selected, len(items), delta),
		"",
		items,
		func(item settingspage.CleanupItem) string { return string(item.Action) },
	)
	state.PendingAction = ""
}

func runCleanup(state *settingspage.State, snapshot types.Snapshot, service *docker.Service, action docker.CleanupAction) tea.Cmd {
	if state.Busy {
		return nil
	}
	if !snapshot.Info.Connected {
		setActionError(state, "docker daemon unavailable")
		return nil
	}

	state.PendingAction = ""
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)

	return docker.RunCleanupAction(service, action)
}
