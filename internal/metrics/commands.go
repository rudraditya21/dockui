package metrics

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type StatsMsg struct {
	Stats Stats
	Err   error
}

func Fetch(service *Service) tea.Cmd {
	return func() tea.Msg {
		stats, err := service.Stats()

		return StatsMsg{
			Stats: stats,
			Err:   err,
		}
	}
}

func Tick(service *Service, interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(time.Time) tea.Msg {
		stats, err := service.Stats()

		return StatsMsg{
			Stats: stats,
			Err:   err,
		}
	})
}
