package app

import (
	tea "github.com/charmbracelet/bubbletea"

	appcontainer "github.com/rudraditya21/dockui/internal/app/container"
	"github.com/rudraditya21/dockui/internal/constants"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/docker/compose"
	"github.com/rudraditya21/dockui/internal/docker/container"
	"github.com/rudraditya21/dockui/internal/docker/image"
	"github.com/rudraditya21/dockui/internal/docker/network"
	"github.com/rudraditya21/dockui/internal/docker/volume"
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
		container.FetchContainerStats(m.Docker.Containers()),
		container.TickContainerStats(
			m.Docker.Containers(),
			constants.LiveStatsInterval,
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

	case container.ContainerStatsMsg:
		if msg.Err == "" {
			appcontainer.ApplyLiveStats(&m.Snapshot, msg.Stats)
		}

		return m, container.TickContainerStats(
			m.Docker.Containers(),
			constants.LiveStatsInterval,
		)

	case docker.SnapshotMsg:
		m.Snapshot = msg.Snapshot
		m.updateRefreshState(msg.Snapshot, msg.RefreshedAt)
		m.Pages.System.DockerLoaded = true
		m.clampSystemState()
		m.clampContainerState()
		m.clampImageState()
		m.clampVolumeState()
		m.clampNetworkState()
		m.clampComposeState()

		cmds := []tea.Cmd{
			docker.Tick(
				m.Docker,
				constants.RefreshInterval,
			),
		}
		if cmd := m.followContainerLogsCmd(); cmd != nil {
			cmds = append(cmds, cmd)
		}

		return m, tea.Batch(cmds...)

	case container.ContainerActionMsg:
		return m, m.applyContainerAction(msg)

	case image.ImageActionMsg:
		return m, m.applyImageAction(msg)

	case volume.VolumeActionMsg:
		return m, m.applyVolumeAction(msg)

	case network.NetworkActionMsg:
		return m, m.applyNetworkAction(msg)

	case compose.ComposeActionMsg:
		return m, m.applyComposeAction(msg)

	case docker.CleanupActionMsg:
		return m, m.applySystemCleanup(msg)

	case tea.KeyMsg:
		if m.Navigation.CurrentPage() == pages.SettingsPage {
			if cmd, handled := m.handleSystemKey(msg); handled {
				return m, cmd
			}
		}
		if m.Navigation.CurrentPage() == pages.ContainersPage {
			if cmd, handled := m.handleContainersKey(msg); handled {
				return m, cmd
			}
		}
		if m.Navigation.CurrentPage() == pages.ImagesPage {
			if cmd, handled := m.handleImagesKey(msg); handled {
				return m, cmd
			}
		}
		if m.Navigation.CurrentPage() == pages.VolumesPage {
			if cmd, handled := m.handleVolumesKey(msg); handled {
				return m, cmd
			}
		}
		if m.Navigation.CurrentPage() == pages.NetworksPage {
			if cmd, handled := m.handleNetworksKey(msg); handled {
				return m, cmd
			}
		}
		if m.Navigation.CurrentPage() == pages.ComposePage {
			if cmd, handled := m.handleComposeKey(msg); handled {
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
