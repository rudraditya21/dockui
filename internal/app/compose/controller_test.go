package compose

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	composepage "github.com/rudraditya21/dockui/internal/pages/compose"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestComposeDownRequiresConfirmation(t *testing.T) {
	state := composepage.State{}
	snapshot := types.Snapshot{Projects: []types.Project{{Name: "demo", ConfigFiles: "compose.yaml"}}}
	service := docker.NewService()

	cmd, handled := HandleKey(&state, snapshot, service, runeKey("d"))
	if !handled || cmd != nil || !state.PendingDown || state.Busy {
		t.Fatalf("down request: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingDown, state.Busy)
	}

	cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
	if !handled || cmd == nil || state.PendingDown || !state.Busy {
		t.Fatalf("confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingDown, state.Busy)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}
