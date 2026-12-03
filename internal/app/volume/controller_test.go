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
	if !handled || cmd != nil || !state.PendingRemove || state.Busy {
		t.Fatalf("remove request: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingRemove, state.Busy)
	}

	cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
	if !handled || cmd == nil || state.PendingRemove || !state.Busy {
		t.Fatalf("confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingRemove, state.Busy)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}
