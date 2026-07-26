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
		docker.FetchContainerStats(m.Docker),
		docker.TickContainerStats(
			m.Docker,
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

	case docker.ContainerStatsMsg:
		if msg.Err == "" {
			m.applyLiveContainerStats(msg.Stats)
		}

		return m, docker.TickContainerStats(
			m.Docker,
			constants.LiveStatsInterval,
		)

	case docker.SnapshotMsg:
		m.Snapshot = msg.Snapshot
		m.updateRefreshState(msg.Snapshot, msg.RefreshedAt)
		m.Pages.System.DockerLoaded = true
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

	case docker.ContainerActionMsg:
		return m, m.applyContainerAction(msg)

	case docker.ImageActionMsg:
		return m, m.applyImageAction(msg)

	case docker.VolumeActionMsg:
		return m, m.applyVolumeAction(msg)

	case docker.NetworkActionMsg:
		return m, m.applyNetworkAction(msg)

	case docker.ComposeActionMsg:
		return m, m.applyComposeAction(msg)

	case containerShellFinishedMsg:
		if msg.err != nil {
			m.setContainerActionError(msg.err.Error())
			return m, nil
		}
		m.Pages.Containers.LastError = ""
		m.Pages.Containers.LastAction = "shell closed for " + msg.container
		return m, docker.Fetch(m.Docker)

	case tea.KeyMsg:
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
