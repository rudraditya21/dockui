package docker

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type SnapshotMsg struct {
	Snapshot Snapshot
}

func Fetch(service *Service) tea.Cmd {
	return func() tea.Msg {
		return SnapshotMsg{
			Snapshot: service.Snapshot(),
		}
	}
}

func Tick(service *Service, interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(time.Time) tea.Msg {
		return SnapshotMsg{
			Snapshot: service.Snapshot(),
		}
	})
}
