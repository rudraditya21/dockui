package network

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	networkpage "github.com/rudraditya21/dockui/internal/pages/network"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestNetworkRemovalRequiresConfirmationAndProtectsSystemNetworks(t *testing.T) {
	service := docker.NewService()
	userNetwork := types.Snapshot{Networks: []types.Network{{Name: "custom", Driver: "bridge"}}}
	state := networkpage.State{}

	cmd, handled := HandleKey(&state, userNetwork, service, runeKey("d"))
	if !handled || cmd != nil || !state.PendingRemove || state.Busy || state.SelectedIdentity != "custom" {
		t.Fatalf("remove request: handled=%v cmd=%v pending=%v busy=%v selection=%q", handled, cmd != nil, state.PendingRemove, state.Busy, state.SelectedIdentity)
	}

	cmd, handled = HandleKey(&state, userNetwork, service, runeKey("y"))
	if !handled || cmd == nil || state.PendingRemove || !state.Busy {
		t.Fatalf("confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, state.PendingRemove, state.Busy)
	}

	state = networkpage.State{}
	systemNetwork := types.Snapshot{Networks: []types.Network{{Name: "bridge", Driver: "bridge"}}}
	cmd, handled = HandleKey(&state, systemNetwork, service, runeKey("d"))
	if !handled || cmd != nil || state.PendingRemove || state.Busy || state.LastError == "" {
		t.Fatalf("system network remove: handled=%v cmd=%v pending=%v busy=%v error=%q", handled, cmd != nil, state.PendingRemove, state.Busy, state.LastError)
	}
}

func TestClampStatePreservesNetworkIDSelection(t *testing.T) {
	state := networkpage.State{Selected: 0, SelectedIdentity: "network-custom-id"}
	snapshot := types.Snapshot{Networks: []types.Network{
		{ID: "network-custom-id", Name: "custom"},
		{ID: "network-bridge-id", Name: "bridge", Driver: "bridge"},
	}}

	ClampState(&state, snapshot)
	if state.Selected != 1 || state.SelectedIdentity != "network-custom-id" {
		t.Fatalf("selection = (%d, %q), want custom network by ID at index 1 after system networks are grouped first", state.Selected, state.SelectedIdentity)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}
