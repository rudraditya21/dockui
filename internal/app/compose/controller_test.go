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
	if !handled || cmd != nil || !state.PendingDown || state.Busy || state.SelectedIdentity != "demo" {
		t.Fatalf("down request: handled=%v cmd=%v pending=%v busy=%v selection=%q", handled, cmd != nil, state.PendingDown, state.Busy, state.SelectedIdentity)
	}

	cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
	if !handled || cmd == nil || state.PendingDown || !state.Busy {
		t.Fatalf("confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingDown, state.Busy)
	}
}

func TestClampStatePreservesComposeProjectNameSelection(t *testing.T) {
	state := composepage.State{Selected: 0, SelectedIdentity: "web"}
	snapshot := types.Snapshot{Projects: []types.Project{{Name: "api"}, {Name: "web"}}}

	ClampState(&state, snapshot)
	if state.Selected != 1 || state.SelectedIdentity != "web" {
		t.Fatalf("selection = (%d, %q), want web project at index 1 after name sorting", state.Selected, state.SelectedIdentity)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}
