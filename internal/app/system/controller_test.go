package system

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	settingspage "github.com/rudraditya21/dockui/internal/pages/settings"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestCleanupRequiresConfirmationAndCanBeCancelled(t *testing.T) {
	tests := []struct {
		name   string
		index  int
		action docker.CleanupAction
	}{
		{name: "stopped containers", index: 0, action: docker.PruneStoppedContainersAction},
		{name: "unused volumes", index: 1, action: docker.PruneUnusedVolumesAction},
		{name: "unused networks", index: 2, action: docker.PruneUnusedNetworksAction},
		{name: "build cache", index: 3, action: docker.PruneBuildCacheAction},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := settingspage.State{DockerLoaded: true}
			snapshot := types.Snapshot{Info: types.Info{Connected: true}, System: types.System{ContainersStopped: 3}}
			service := docker.NewService()
			for range test.index {
				HandleKey(&state, snapshot, service, runeKey("j"))
			}

			cmd, handled := HandleKey(&state, snapshot, service, runeKey("p"))
			if !handled || cmd != nil || state.PendingAction != test.action || state.Busy {
				t.Fatalf("cleanup request: handled=%v cmd=%v pending=%q busy=%v", handled, cmd != nil, state.PendingAction, state.Busy)
			}

			cmd, handled = HandleKey(&state, snapshot, service, key(tea.KeyEsc))
			if !handled || cmd != nil || state.PendingAction != "" || state.Busy {
				t.Fatalf("cancel: handled=%v cmd=%v pending=%q busy=%v", handled, cmd != nil, state.PendingAction, state.Busy)
			}

			HandleKey(&state, snapshot, service, runeKey("p"))
			cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
			if !handled || cmd == nil || state.PendingAction != "" || !state.Busy {
				t.Fatalf("confirm: handled=%v cmd=%v pending=%q busy=%v", handled, cmd != nil, state.PendingAction, state.Busy)
			}
		})
	}
}

func TestClampStateTracksCleanupActionIdentity(t *testing.T) {
	state := settingspage.State{Selected: 1, SelectedIdentity: string(docker.PruneUnusedNetworksAction)}
	ClampState(&state, types.Snapshot{})
	if state.Selected != 2 || state.SelectedIdentity != string(docker.PruneUnusedNetworksAction) {
		t.Fatalf("selection = (%d, %q), want unused-networks action at index 2", state.Selected, state.SelectedIdentity)
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}

func key(keyType tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: keyType}
}
