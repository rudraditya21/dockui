package app

import (
	tea "github.com/charmbracelet/bubbletea"

	appsystem "github.com/rudraditya21/dockui/internal/app/system"
	"github.com/rudraditya21/dockui/internal/docker"
)

func (m *Model) handleSystemKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	return appsystem.HandleKey(&m.Pages.System, m.Snapshot, m.Docker, msg)
}

func (m *Model) clampSystemState() {
	appsystem.ClampState(&m.Pages.System, m.Snapshot)
}

func (m *Model) applySystemCleanup(msg docker.CleanupActionMsg) tea.Cmd {
	return appsystem.ApplyCleanup(&m.Pages.System, m.Docker, msg)
}
