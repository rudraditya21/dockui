package network

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	appshared "github.com/rudraditya21/dockui/internal/app/shared"
	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	dockernetwork "github.com/rudraditya21/dockui/internal/docker/network"
	networkpage "github.com/rudraditya21/dockui/internal/pages/network"
	"github.com/rudraditya21/dockui/internal/types"
)

func HandleKey(state *networkpage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) (tea.Cmd, bool) {
	if state.InspectOpen {
		sections := networkpage.InspectSections(state.Details)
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
			return runAction(state, snapshot, service, dockernetwork.InspectNetworkAction, ""), true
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

	if state.Prompt.Active {
		return handlePromptInput(state, snapshot, service, msg), true
	}

	switch msg.String() {
	case "/":
		state.Search.Active = true
		clearFeedback(state)
		clearInspect(state)
		state.Prompt = networkpage.PromptState{}
		return nil, true
	case "j":
		moveSelection(state, snapshot, 1)
		return nil, true
	case "k":
		moveSelection(state, snapshot, -1)
		return nil, true
	case "n":
		startPrompt(state, snapshot, dockernetwork.CreateNetworkAction)
		return nil, true
	case "f":
		state.TypeFilter = networkpage.NextTypeFilter(state.TypeFilter)
		clearFeedback(state)
		clearInspect(state)
		state.Prompt = networkpage.PromptState{}
		ClampState(state, snapshot)
		return nil, true
	case "o":
		state.SortMode = networkpage.NextSortMode(state.SortMode)
		clearFeedback(state)
		clearInspect(state)
		state.Prompt = networkpage.PromptState{}
		ClampState(state, snapshot)
		return nil, true
	case "c":
		if SelectedIsSystem(snapshot, state) {
			setActionError(state, "system networks are inspect-only")
			return nil, true
		}
		startPrompt(state, snapshot, dockernetwork.ConnectNetworkAction)
		return nil, true
	case "x":
		if SelectedIsSystem(snapshot, state) {
			setActionError(state, "system networks are inspect-only")
			return nil, true
		}
		startPrompt(state, snapshot, dockernetwork.DisconnectNetworkAction)
		return nil, true
	case "i":
		return runAction(state, snapshot, service, dockernetwork.InspectNetworkAction, ""), true
	case "d":
		if Selected(snapshot, state) == nil {
			return nil, true
		}
		if SelectedIsSystem(snapshot, state) {
			setActionError(state, "system networks cannot be removed")
			return nil, true
		}
		clearFeedback(state)
		state.PendingRemove = true
		return nil, true
	case "y":
		if !state.PendingRemove {
			return nil, true
		}
		state.PendingRemove = false
		return runAction(state, snapshot, service, dockernetwork.RemoveNetworkAction, ""), true
	case "esc":
		clearFeedback(state)
		clearInspect(state)
		state.Search.Query = ""
		state.TypeFilter = ""
		state.Prompt = networkpage.PromptState{}
		ClampState(state, snapshot)
		return nil, true
	}

	return nil, false
}

func ClampState(state *networkpage.State, snapshot types.Snapshot) {
	networks := networkpage.FilteredNetworks(snapshot.Networks, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		state.Selected,
		state.SelectedIdentity,
		networks,
		networkSelectionIdentity,
	)
	count := len(networks)
	if count == 0 {
		state.PendingRemove = false
		if state.InspectOpen {
			clearInspect(state)
		}
		return
	}

	if state.InspectOpen && state.InspectNetwork != "" && !containsNetwork(networks, state.InspectNetwork) {
		clearInspect(state)
	}
}

func ApplyAction(state *networkpage.State, service *docker.Service, msg dockernetwork.NetworkActionMsg) tea.Cmd {
	state.Busy = false

	if msg.Err != "" {
		setActionError(state, msg.Err)
		if msg.Action != dockernetwork.InspectNetworkAction {
			return docker.Fetch(service)
		}
		return nil
	}

	applyActionSuccess(state, msg)
	if msg.Action != dockernetwork.InspectNetworkAction {
		return docker.Fetch(service)
	}

	return nil
}

func Selected(snapshot types.Snapshot, state *networkpage.State) *types.Network {
	networks := networkpage.FilteredNetworks(snapshot.Networks, *state)
	if len(networks) == 0 {
		return nil
	}

	ClampState(state, snapshot)
	selected := networks[state.Selected]
	return &selected
}

func SelectedName(snapshot types.Snapshot, state *networkpage.State) string {
	selected := Selected(snapshot, state)
	if selected == nil {
		return ""
	}

	return selected.Name
}

func SelectedIsSystem(snapshot types.Snapshot, state *networkpage.State) bool {
	selected := Selected(snapshot, state)
	if selected == nil {
		return false
	}

	return networkpage.IsSystemNetwork(*selected)
}

func handleSearchInput(state *networkpage.State, snapshot types.Snapshot, msg tea.KeyMsg) {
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

func handlePromptInput(state *networkpage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) tea.Cmd {
	switch msg.Type {
	case tea.KeyEsc:
		state.Prompt = networkpage.PromptState{}
		return nil
	case tea.KeyEnter:
		value := strings.TrimSpace(state.Prompt.Value)
		action := state.Prompt.Action
		if value == "" {
			setActionError(state, "input cannot be empty")
			return nil
		}

		state.Prompt = networkpage.PromptState{}
		return runAction(state, snapshot, service, action, value)
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(state.Prompt.Value)
		if len(query) > 0 {
			state.Prompt.Value = string(query[:len(query)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		state.Prompt.Value += appshared.SearchInputText(msg)
	}

	return nil
}

func moveSelection(state *networkpage.State, snapshot types.Snapshot, delta int) {
	networks := networkpage.FilteredNetworks(snapshot.Networks, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		appshared.MoveSelection(state.Selected, len(networks), delta),
		"",
		networks,
		networkSelectionIdentity,
	)
	state.PendingRemove = false
	clearInspect(state)
}

func networkSelectionIdentity(item types.Network) string {
	if item.ID != "" {
		return item.ID
	}
	return item.Name
}

func runAction(state *networkpage.State, snapshot types.Snapshot, service *docker.Service, action dockernetwork.NetworkAction, target string) tea.Cmd {
	if state.Busy {
		return nil
	}

	networkName := ""
	if action != dockernetwork.CreateNetworkAction {
		selected := Selected(snapshot, state)
		if selected == nil {
			setActionError(state, "no network selected")
			return nil
		}
		networkName = selected.Name
	}

	state.PendingRemove = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)

	if action == dockernetwork.InspectNetworkAction {
		return dockernetwork.RunNetworkInspect(service.Networks(), networkName)
	}

	return dockernetwork.RunNetworkAction(service.Networks(), networkName, target, action)
}

func startPrompt(state *networkpage.State, snapshot types.Snapshot, action dockernetwork.NetworkAction) {
	if action != dockernetwork.CreateNetworkAction && Selected(snapshot, state) == nil {
		setActionError(state, "no network selected")
		return
	}

	clearFeedback(state)
	state.Search.Active = false
	state.Prompt = networkpage.PromptState{
		Active: true,
		Action: action,
	}
}

func applyActionSuccess(state *networkpage.State, msg dockernetwork.NetworkActionMsg) {
	state.LastError = ""

	if msg.Action == dockernetwork.InspectNetworkAction {
		state.InspectOpen = true
		state.InspectNetwork = msg.Network
		state.InspectScroll = 0
		state.LastAction = "loaded details for " + msg.Network
		if msg.Details != nil {
			state.Details = *msg.Details
		}
		return
	}

	clearInspect(state)
	fallback := string(msg.Action) + " " + msg.Network
	if msg.Target != "" {
		fallback += " " + msg.Target
	}
	state.LastAction = appshared.ActionSummary(msg.Output, fallback)
}

func clearInspect(state *networkpage.State) {
	state.InspectOpen = false
	state.InspectNetwork = ""
	state.InspectScroll = 0
	state.InspectSection = 0
	state.InspectCollapsed = nil
	state.Details = types.NetworkDetails{}
}

func clearFeedback(state *networkpage.State) {
	state.PendingRemove = false
	appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
}

func setActionError(state *networkpage.State, message string) {
	appshared.SetActionError(&state.LastAction, &state.LastError, message)
}

func containsNetwork(items []types.Network, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}

	return false
}
