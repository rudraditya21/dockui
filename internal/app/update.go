package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/constants"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/metrics"
	"github.com/rudraditya21/dockui/internal/pages"
)

func (m Model) Init() tea.Cmd {

	return tea.Batch(
		docker.Fetch(m.Docker),
		docker.Tick(
			m.Docker,
			constants.RefreshInterval,
		),
		metrics.Fetch(m.Metrics),
		metrics.Tick(
			m.Metrics,
			constants.RefreshInterval,
		),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

	case metrics.StatsMsg:
		if msg.Err == nil {
			m.Stats = msg.Stats
		}

		return m, metrics.Tick(
			m.Metrics,
			constants.RefreshInterval,
		)

	case docker.SnapshotMsg:
		m.Snapshot = msg.Snapshot
		m.updateRefreshState(msg.Snapshot, msg.RefreshedAt)
		m.Pages.System.DockerLoaded = true
		m.clampContainerState()
		m.clampVolumeState()

		return m, docker.Tick(
			m.Docker,
			constants.RefreshInterval,
		)

	case docker.ContainerActionMsg:
		return m, m.applyContainerAction(msg)

	case docker.VolumeActionMsg:
		return m, m.applyVolumeAction(msg)

	case tea.KeyMsg:
		if m.Navigation.CurrentPage() == pages.ContainersPage {
			if cmd := m.handleContainersKey(msg.String()); cmd != nil {
				return m, cmd
			}
		}
		if m.Navigation.CurrentPage() == pages.VolumesPage {
			if cmd := m.handleVolumesKey(msg.String()); cmd != nil {
				return m, cmd
			}
		}

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up":
			m.Navigation.MoveUp()

		case "down":
			m.Navigation.MoveDown()

		case "home":
			m.Navigation.Home()
		}
	}

	return m, nil
}
