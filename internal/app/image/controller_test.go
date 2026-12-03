package image

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	imagepage "github.com/rudraditya21/dockui/internal/pages/image"
	"github.com/rudraditya21/dockui/internal/types"
)

func TestDestructiveImageActionsRequireConfirmation(t *testing.T) {
	tests := []struct {
		name       string
		requestKey string
		pending    func(imagepage.State) bool
	}{
		{name: "remove image", requestKey: "d", pending: func(state imagepage.State) bool { return state.PendingRemove }},
		{name: "prune dangling images", requestKey: "p", pending: func(state imagepage.State) bool { return state.PendingPrune }},
		{name: "prune unused images", requestKey: "u", pending: func(state imagepage.State) bool { return state.PendingPruneUnused }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := imagepage.State{}
			snapshot := types.Snapshot{Images: []types.Image{{ID: "sha256:abc", Repository: "api", Tag: "latest"}}}
			service := docker.NewService()

			cmd, handled := HandleKey(&state, snapshot, service, runeKey(test.requestKey))
			if !handled || cmd != nil || !test.pending(state) || state.Busy {
				t.Fatalf("request: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, test.pending(state), state.Busy)
			}

			cmd, handled = HandleKey(&state, snapshot, service, key(tea.KeyEsc))
			if !handled || cmd != nil || test.pending(state) || state.Busy {
				t.Fatalf("cancel: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, test.pending(state), state.Busy)
			}

			HandleKey(&state, snapshot, service, runeKey(test.requestKey))
			cmd, handled = HandleKey(&state, snapshot, service, runeKey("y"))
			if !handled || cmd == nil || test.pending(state) || !state.Busy {
				t.Fatalf("confirm: handled=%v cmd=%v pending=%v busy=%v", handled, cmd != nil, test.pending(state), state.Busy)
			}
		})
	}
}

func runeKey(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}

func key(keyType tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: keyType}
}
