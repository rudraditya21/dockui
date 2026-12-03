package container

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestDeleteRequiresConfirmationAndCanBeCancelled(t *testing.T) {
	state := containerpage.State{}
	snapshot := types.Snapshot{Containers: []types.Container{{Name: "api", State: "exited"}}}
	service := docker.NewService()

	cmd, handled := HandleKey(&state, snapshot, service, runeKey("d"))
	if !handled || cmd != nil || !state.PendingRemove || state.Busy {
		t.Fatalf("delete request: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingRemove, state.Busy)
	}

	cmd, handled = HandleKey(&state, snapshot, service, key(tea.KeyEsc))
	if !handled || cmd != nil || state.PendingRemove || state.Busy {
		t.Fatalf("cancel: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingRemove, state.Busy)
	}

	HandleKey(&state, snapshot, service, runeKey("d"))
	cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
	if !handled || cmd == nil || state.PendingRemove || !state.Busy {
		t.Fatalf("confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingRemove, state.Busy)
	}
}

func TestListSelectionMovesWithinFilteredItems(t *testing.T) {
	state := containerpage.State{}
	snapshot := types.Snapshot{Containers: []types.Container{{Name: "api"}, {Name: "web"}}}

	if _, handled := HandleKey(&state, snapshot, docker.NewService(), runeKey("j")); !handled || state.Selected != 1 {
		t.Fatalf("down key: handled=%v selected=%d, want true and 1", handled, state.Selected)
	}
	if _, handled := HandleKey(&state, snapshot, docker.NewService(), runeKey("j")); !handled || state.Selected != 1 {
		t.Fatalf("down at list end: handled=%v selected=%d, want true and 1", handled, state.Selected)
	}
}

func TestMarkedContainerRemovalRequiresConfirmation(t *testing.T) {
	state := containerpage.State{}
	snapshot := types.Snapshot{Containers: []types.Container{{Name: "api"}, {Name: "web"}}}
	service := docker.NewService()

	HandleKey(&state, snapshot, service, runeKey("j"))
	HandleKey(&state, snapshot, service, tea.KeyMsg{Type: tea.KeySpace})
	if !state.Marked["web"] {
		t.Fatalf("space did not mark selected container: %#v", state.Marked)
	}

	cmd, handled := HandleKey(&state, snapshot, service, runeKey("D"))
	if !handled || cmd != nil || !state.PendingBulkRemove || state.Busy {
		t.Fatalf("bulk remove request: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingBulkRemove, state.Busy)
	}

	cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
	if !handled || cmd == nil || state.PendingBulkRemove || !state.Busy {
		t.Fatalf("bulk remove confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingBulkRemove, state.Busy)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}

func key(keyType tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: keyType}
}
