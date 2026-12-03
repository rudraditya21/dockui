package volume

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	volumepage "github.com/rudraditya21/dockui/internal/pages/volume"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestVolumeRemovalRequiresConfirmation(t *testing.T) {
	state := volumepage.State{}
	snapshot := types.Snapshot{Volumes: []types.Volume{{Name: "db-data"}}}
	service := docker.NewService()

	cmd, handled := HandleKey(&state, snapshot, service, runeKey("d"))
	if !handled || cmd != nil || !state.PendingRemove || state.Busy || state.SelectedIdentity != "db-data" {
		t.Fatalf("remove request: handled=%v cmd=%v pending=%v busy=%v selection=%q", handled, cmd != nil, state.PendingRemove, state.Busy, state.SelectedIdentity)
	}

	cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
	if !handled || cmd == nil || state.PendingRemove || !state.Busy {
		t.Fatalf("confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingRemove, state.Busy)
	}
}

func TestClampStatePreservesVolumeNameSelectionAndMarks(t *testing.T) {
	state := volumepage.State{
		Selected:         0,
		SelectedIdentity: "web-data",
		Marked:           map[string]bool{"api-data": true},
	}
	snapshot := types.Snapshot{Volumes: []types.Volume{{Name: "web-data"}, {Name: "api-data"}}}

	ClampState(&state, snapshot)
	if state.Selected != 1 || state.SelectedIdentity != "web-data" {
		t.Fatalf("selection = (%d, %q), want web-data at index 1 after name sorting", state.Selected, state.SelectedIdentity)
	}
	if !state.Marked["api-data"] {
		t.Fatalf("volume name mark was lost: %#v", state.Marked)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}
