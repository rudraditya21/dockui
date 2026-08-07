package container

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/types"
)

type ContainerStatsMsg struct {
	Stats       []types.ContainerLiveStats
	Err         string
	RefreshedAt time.Time
}

type ContainerActionMsg struct {
	Action    ContainerAction
	Container string
	Targets   []string
	Output    string
	Err       string
	Logs      types.ContainerLogsOptions
	Command   string
	Details   *types.ContainerDetails
}

func FetchContainerStats(service *Service) tea.Cmd {
	return func() tea.Msg {
		stats, err := service.ContainerLiveStats()

		return ContainerStatsMsg{
			Stats:       stats,
			Err:         err,
			RefreshedAt: time.Now(),
		}
	}
}

func TickContainerStats(service *Service, interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		stats, err := service.ContainerLiveStats()

		return ContainerStatsMsg{
			Stats:       stats,
			Err:         err,
			RefreshedAt: t,
		}
	})
}

func RunContainerAction(service *Service, container string, action ContainerAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunContainerAction(container, action)

		return ContainerActionMsg{
			Action:    action,
			Container: container,
			Output:    output,
			Err:       err,
		}
	}
}

func RunContainerLogs(service *Service, container string, options types.ContainerLogsOptions) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunContainerLogs(container, options)

		return ContainerActionMsg{
			Action:    LogsContainerAction,
			Container: container,
			Output:    output,
			Err:       err,
			Logs:      options,
		}
	}
}

func RunContainerInspect(service *Service, container string) tea.Cmd {
	return func() tea.Msg {
		details, err := service.RunContainerInspect(container)

		msg := ContainerActionMsg{
			Action:    InspectContainerAction,
			Container: container,
			Err:       err,
		}
		if err == "" {
			msg.Details = &details
		}

		return msg
	}
}

func RunContainerExec(service *Service, container, command string) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunContainerExec(container, command)

		return ContainerActionMsg{
			Action:    ExecContainerAction,
			Container: container,
			Command:   command,
			Output:    output,
			Err:       err,
		}
	}
}

func RunBulkContainerAction(service *Service, containers []string, action ContainerAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunBulkContainerAction(containers, action)

		msg := ContainerActionMsg{
			Action:  action,
			Targets: append([]string(nil), containers...),
			Output:  output,
			Err:     err,
		}
		if len(containers) > 0 {
			msg.Container = containers[0]
		}

		return msg
	}
}
