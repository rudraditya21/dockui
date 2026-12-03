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
	Revision    uint64
}

func Fetch(service *Service) tea.Cmd {
	return func() tea.Msg {
		revision := service.snapshotRevision.Add(1)
		snapshot := service.Snapshot()
		return SnapshotMsg{
			Snapshot:    snapshot,
			RefreshedAt: time.Now(),
			Revision:    revision,
		}
	}
}

func Tick(service *Service, interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(time.Time) tea.Msg {
		revision := service.snapshotRevision.Add(1)
		snapshot := service.Snapshot()
		return SnapshotMsg{
			Snapshot:    snapshot,
			RefreshedAt: time.Now(),
			Periodic:    true,
			Revision:    revision,
		}
	})
}
