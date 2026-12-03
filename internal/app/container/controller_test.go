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

	if _, handled := HandleKey(&state, snapshot, docker.NewService(), runeKey("j")); !handled || state.Selected != 1 || state.SelectedIdentity != "web" {
		t.Fatalf("down key: handled=%v selected=(%d, %q), want true and (1, web)", handled, state.Selected, state.SelectedIdentity)
	}
	if _, handled := HandleKey(&state, snapshot, docker.NewService(), runeKey("j")); !handled || state.Selected != 1 {
		t.Fatalf("down at list end: handled=%v selected=%d, want true and 1", handled, state.Selected)
	}
}

func TestClampStatePreservesContainerIDSelectionAndNameMarks(t *testing.T) {
	state := containerpage.State{
		Selected:         1,
		SelectedIdentity: "container-web-id",
		Marked:           map[string]bool{"api": true},
	}
	snapshot := types.Snapshot{Containers: []types.Container{
		{ID: "container-web-id", Name: "web"},
		{ID: "container-api-id", Name: "api"},
	}}

	ClampState(&state, snapshot)
	if state.Selected != 0 || state.SelectedIdentity != "container-web-id" {
		t.Fatalf("selection = (%d, %q), want web by container ID at index 0", state.Selected, state.SelectedIdentity)
	}
	if !state.Marked["api"] {
		t.Fatalf("container name mark was lost: %#v", state.Marked)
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

func TestPreserveLiveStatsKeepsNewerMetricsAcrossSnapshot(t *testing.T) {
	current := []types.Container{{
		ID:            "container-id",
		CPU:           "12.5%",
		Memory:        "20MiB / 100MiB",
		MemoryPercent: "20%",
		DiskIO:        "1MiB / 2MiB",
		NetworkIO:     "3MiB / 4MiB",
	}}
	next := types.Snapshot{Containers: []types.Container{{ID: "container-id", State: "running", CPU: "-"}}}

	PreserveLiveStats(&next, current)
	got := next.Containers[0]
	if got.CPU != "12.5%" || got.Memory != "20MiB / 100MiB" || got.MemoryPercent != "20%" || got.DiskIO != "1MiB / 2MiB" || got.NetworkIO != "3MiB / 4MiB" {
		t.Fatalf("snapshot stats = %#v, want current live metrics preserved", got)
	}
}

func TestApplyLiveStatsDoesNotApplyStatsToStoppedContainers(t *testing.T) {
	snapshot := types.Snapshot{Containers: []types.Container{{
		ID:    "container-id",
		State: "exited",
		CPU:   "-",
	}}}
	stats := []types.ContainerLiveStats{{ID: "container-id", CPU: "12.5%", Memory: "20MiB / 100MiB"}}

	ApplyLiveStats(&snapshot, stats)
	if got := snapshot.Containers[0]; got.CPU != "-" || got.Memory != "-" {
		t.Fatalf("stopped container retained live stats: %#v", got)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}

func key(keyType tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: keyType}
}
