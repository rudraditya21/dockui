package image

import (
	tea "github.com/charmbracelet/bubbletea"

	appshared "github.com/rudraditya21/dockui/internal/app/shared"
	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	dockerimage "github.com/rudraditya21/dockui/internal/docker/image"
	imagepage "github.com/rudraditya21/dockui/internal/pages/image"
	"github.com/rudraditya21/dockui/internal/types"
)

func HandleKey(state *imagepage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) (tea.Cmd, bool) {
	if state.InspectOpen {
		sections := imagepage.InspectSections(state.Inspect)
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

	if state.HistoryOpen {
		switch msg.String() {
		case "w":
			if state.HistoryScroll > 0 {
				state.HistoryScroll--
			}
			return nil, true
		case "s":
			state.HistoryScroll++
			return nil, true
		case "h":
			return runHistory(state, snapshot, service), true
		case "esc":
			clearHistory(state)
			return nil, true
		}

		return nil, false
	}

	if state.Prompt.Active {
		return handlePromptInput(state, snapshot, service, msg), true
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
		clearHistory(state)
		state.Prompt = imagepage.PromptState{}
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
		state.PendingPrune = false
		state.PendingPruneUnused = false
		return nil, true
	case "i":
		return runInspect(state, snapshot, service), true
	case "h":
		return runHistory(state, snapshot, service), true
	case "t":
		if Selected(snapshot, state) == nil {
			return nil, true
		}
		clearFeedback(state)
		clearInspect(state)
		clearHistory(state)
		state.Prompt = imagepage.PromptState{Active: true, Action: dockerimage.TagImageAction}
		return nil, true
	case "d":
		if Selected(snapshot, state) == nil {
			return nil, true
		}
		clearFeedback(state)
		state.PendingRemove = true
		return nil, true
	case "D":
		if len(markedIDs(snapshot, state)) == 0 {
			setActionError(state, "no marked images")
			return nil, true
		}
		clearFeedback(state)
		state.PendingBulkRemove = true
		return nil, true
	case "p":
		clearFeedback(state)
		state.PendingPrune = true
		return nil, true
	case "u":
		clearFeedback(state)
		state.PendingPruneUnused = true
		return nil, true
	case "y":
		switch {
		case state.PendingBulkRemove:
			state.PendingBulkRemove = false
			return runMarkedAction(state, snapshot, service, dockerimage.RemoveImageAction), true
		case state.PendingRemove:
			state.PendingRemove = false
			return runAction(state, snapshot, service, dockerimage.RemoveImageAction), true
		case state.PendingPrune:
			state.PendingPrune = false
			return runPrune(state, service), true
		case state.PendingPruneUnused:
			state.PendingPruneUnused = false
			return runPruneUnused(state, service), true
		default:
			return nil, true
		}
	case "esc":
		clearFeedback(state)
		clearInspect(state)
		clearHistory(state)
		state.Prompt = imagepage.PromptState{}
		state.Search.Query = ""
		return nil, true
	}

	return nil, false
}

func ClampState(state *imagepage.State, snapshot types.Snapshot) {
	state.Marked = appshared.PruneMarked(state.Marked, snapshot.Images, func(item types.Image) string {
		return item.ID
	})

	images := imagepage.FilteredImages(snapshot.Images, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		state.Selected,
		state.SelectedIdentity,
		images,
		func(item types.Image) string { return item.ID },
	)
	count := len(images)
	if count == 0 {
		state.PendingRemove = false
		clearInspect(state)
		clearHistory(state)
		state.Prompt = imagepage.PromptState{}
	}
	if len(state.Marked) == 0 {
		state.PendingBulkRemove = false
	}
}

func ApplyAction(state *imagepage.State, service *docker.Service, msg dockerimage.ImageActionMsg) tea.Cmd {
	state.Busy = false

	if msg.Err != "" {
		setActionError(state, msg.Err)
		if msg.Output != "" {
			state.LastAction = msg.Output
		}
		return docker.Fetch(service)
	}

	applyActionSuccess(state, msg)
	return docker.Fetch(service)
}

func Selected(snapshot types.Snapshot, state *imagepage.State) *types.Image {
	images := imagepage.FilteredImages(snapshot.Images, *state)
	if len(images) == 0 {
		return nil
	}

	ClampState(state, snapshot)
	selected := images[state.Selected]
	return &selected
}

func SelectedName(snapshot types.Snapshot, state *imagepage.State) string {
	selected := Selected(snapshot, state)
	if selected == nil {
		return ""
	}
	if selected.Repository == "" {
		return selected.ID
	}
	if selected.Tag == "" {
		return selected.Repository
	}

	return selected.Repository + ":" + selected.Tag
}

func StatusTarget(snapshot types.Snapshot, state *imagepage.State) string {
	if count := len(markedIDs(snapshot, state)); count > 0 {
		return appshared.PluralTarget(count, "image")
	}

	return SelectedName(snapshot, state)
}

func handleSearchInput(state *imagepage.State, snapshot types.Snapshot, msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		state.Search.Active = false
		state.Search.Query = ""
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
		ClampState(state, snapshot)
	case tea.KeyRunes, tea.KeySpace:
		state.Search.Query += appshared.SearchInputText(msg)
		clearFeedback(state)
		ClampState(state, snapshot)
	}
}

func handlePromptInput(state *imagepage.State, snapshot types.Snapshot, service *docker.Service, msg tea.KeyMsg) tea.Cmd {
	switch msg.Type {
	case tea.KeyEsc:
		state.Prompt = imagepage.PromptState{}
	case tea.KeyEnter:
		if state.Prompt.Action == dockerimage.TagImageAction {
			target := state.Prompt.Value
			state.Prompt = imagepage.PromptState{}
			return runTag(state, snapshot, service, target)
		}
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

func moveSelection(state *imagepage.State, snapshot types.Snapshot, delta int) {
	images := imagepage.FilteredImages(snapshot.Images, *state)
	state.Selected, state.SelectedIdentity = appshared.ClampSelectionByKey(
		appshared.MoveSelection(state.Selected, len(images), delta),
		"",
		images,
		func(item types.Image) string { return item.ID },
	)
	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.PendingPrune = false
	state.PendingPruneUnused = false
	clearInspect(state)
	clearHistory(state)
	state.Prompt = imagepage.PromptState{}
}

func runAction(state *imagepage.State, snapshot types.Snapshot, service *docker.Service, action dockerimage.ImageAction) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no image selected")
		return nil
	}

	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.PendingPrune = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearInspect(state)
	clearHistory(state)
	state.Prompt = imagepage.PromptState{}

	return dockerimage.RunImageAction(service.Images(), selected.ID, action)
}

func runMarkedAction(state *imagepage.State, snapshot types.Snapshot, service *docker.Service, action dockerimage.ImageAction) tea.Cmd {
	if state.Busy {
		return nil
	}

	targets := markedIDs(snapshot, state)
	if len(targets) == 0 {
		setActionError(state, "no marked images")
		return nil
	}

	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.PendingPrune = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearInspect(state)
	clearHistory(state)
	state.Prompt = imagepage.PromptState{}

	return dockerimage.RunBulkImageAction(service.Images(), targets, action)
}

func runPrune(state *imagepage.State, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.PendingPrune = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearInspect(state)
	clearHistory(state)
	state.Prompt = imagepage.PromptState{}

	return dockerimage.RunImageAction(service.Images(), "", dockerimage.PruneImageAction)
}

func runPruneUnused(state *imagepage.State, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.PendingPrune = false
	state.PendingPruneUnused = false
	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearInspect(state)
	clearHistory(state)
	state.Prompt = imagepage.PromptState{}

	return dockerimage.RunImageAction(service.Images(), "", dockerimage.PruneUnusedImageAction)
}

func runInspect(state *imagepage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no image selected")
		return nil
	}

	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearPendingActions(state)
	clearHistory(state)
	state.Prompt = imagepage.PromptState{}

	return dockerimage.RunImageInspect(service.Images(), selected.ID)
}

func runHistory(state *imagepage.State, snapshot types.Snapshot, service *docker.Service) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no image selected")
		return nil
	}

	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearPendingActions(state)
	clearInspect(state)
	state.Prompt = imagepage.PromptState{}

	return dockerimage.RunImageHistory(service.Images(), selected.ID)
}

func runTag(state *imagepage.State, snapshot types.Snapshot, service *docker.Service, target string) tea.Cmd {
	if state.Busy {
		return nil
	}

	selected := Selected(snapshot, state)
	if selected == nil {
		setActionError(state, "no image selected")
		return nil
	}

	appshared.BeginAction(&state.Busy, &state.LastAction, &state.LastError)
	clearPendingActions(state)
	clearInspect(state)
	clearHistory(state)
	state.Prompt = imagepage.PromptState{}

	return dockerimage.RunImageActionWithTarget(service.Images(), selected.ID, target, dockerimage.TagImageAction)
}

func applyActionSuccess(state *imagepage.State, msg dockerimage.ImageActionMsg) {
	state.LastError = ""
	state.PendingBulkRemove = false
	state.PendingPrune = false
	state.PendingPruneUnused = false

	switch msg.Action {
	case dockerimage.InspectImageAction:
		clearHistory(state)
		state.InspectOpen = true
		state.InspectScroll = 0
		if msg.Details != nil {
			state.Inspect = *msg.Details
		}
		state.LastAction = appshared.ActionSummary(msg.Output, "inspect "+msg.Image)
		return
	case dockerimage.HistoryImageAction:
		clearInspect(state)
		state.HistoryOpen = true
		state.HistoryScroll = 0
		state.History = append([]types.ImageHistoryEntry(nil), msg.History...)
		state.LastAction = appshared.ActionSummary(msg.Output, "history "+msg.Image)
		return
	}

	clearInspect(state)
	clearHistory(state)

	if len(msg.Targets) > 0 || msg.Action == dockerimage.PruneImageAction || msg.Action == dockerimage.PruneUnusedImageAction {
		state.Marked = nil
	}

	fallback := string(msg.Action) + " " + msg.Image
	if msg.Target != "" {
		fallback += " " + msg.Target
	}
	state.LastAction = appshared.ActionSummary(msg.Output, fallback)
}

func clearFeedback(state *imagepage.State) {
	clearPendingActions(state)
	appshared.ClearActionFeedback(&state.LastAction, &state.LastError)
}

func clearPendingActions(state *imagepage.State) {
	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.PendingPrune = false
	state.PendingPruneUnused = false
}

func clearInspect(state *imagepage.State) {
	state.InspectOpen = false
	state.InspectScroll = 0
	state.InspectSection = 0
	state.InspectCollapsed = nil
	state.Inspect = types.ImageDetails{}
}

func clearHistory(state *imagepage.State) {
	state.HistoryOpen = false
	state.HistoryScroll = 0
	state.History = nil
}

func setActionError(state *imagepage.State, message string) {
	appshared.SetActionError(&state.LastAction, &state.LastError, message)
}

func toggleMark(state *imagepage.State, snapshot types.Snapshot) {
	selected := Selected(snapshot, state)
	if selected == nil {
		return
	}

	state.Marked = appshared.ToggleMarked(state.Marked, selected.ID)
	state.PendingRemove = false
	state.PendingBulkRemove = false
	state.PendingPrune = false
}

func markedIDs(snapshot types.Snapshot, state *imagepage.State) []string {
	return appshared.OrderedMarkedKeys(snapshot.Images, state.Marked, func(item types.Image) string {
		return item.ID
	})
}
