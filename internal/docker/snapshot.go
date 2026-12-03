package docker

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/types"
)

type SnapshotMsg struct {
	Snapshot    types.Snapshot
	RefreshedAt time.Time
	Periodic    bool
}

func Fetch(service *Service) tea.Cmd {
	return func() tea.Msg {
		return SnapshotMsg{
			Snapshot:    service.Snapshot(),
			RefreshedAt: time.Now(),
		}
	}
}

func Tick(service *Service, interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return SnapshotMsg{
			Snapshot:    service.Snapshot(),
			RefreshedAt: t,
			Periodic:    true,
		}
	})
}
