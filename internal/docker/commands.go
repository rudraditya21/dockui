package docker

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/types"
)

type SnapshotMsg struct {
	Snapshot    types.Snapshot
	RefreshedAt time.Time
}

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

type ImageActionMsg struct {
	Action  ImageAction
	Image   string
	Target  string
	Targets []string
	Output  string
	Err     string
	Details *types.ImageDetails
	History []types.ImageHistoryEntry
}

type VolumeActionMsg struct {
	Action  VolumeAction
	Volume  string
	Targets []string
	Output  string
	Err     string
	Details *types.VolumeDetails
}

type NetworkActionMsg struct {
	Action  NetworkAction
	Network string
	Target  string
	Output  string
	Err     string
	Details *types.NetworkDetails
}

type ComposeActionMsg struct {
	Action  ComposeAction
	Project types.Project
	Output  string
	Err     string
	Logs    ComposeLogsOptions
	Details *types.ComposeDetails
}

type CleanupActionMsg struct {
	Action CleanupAction
	Output string
	Err    string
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
		}
	})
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

func RunContainerLogs(service *Service, container string, options ContainerLogsOptions) tea.Cmd {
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

func RunCleanupAction(service *Service, action CleanupAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunCleanupAction(action)

		return CleanupActionMsg{
			Action: action,
			Output: output,
			Err:    err,
		}
	}
}

func RunImageAction(service *Service, image string, action ImageAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunImageAction(image, action)

		return ImageActionMsg{
			Action: action,
			Image:  image,
			Output: output,
			Err:    err,
		}
	}
}

func RunImageActionWithTarget(service *Service, image, target string, action ImageAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunImageActionWithTarget(image, target, action)

		return ImageActionMsg{
			Action: action,
			Image:  image,
			Target: target,
			Output: output,
			Err:    err,
		}
	}
}

func RunBulkImageAction(service *Service, images []string, action ImageAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunBulkImageAction(images, action)

		msg := ImageActionMsg{
			Action:  action,
			Targets: append([]string(nil), images...),
			Output:  output,
			Err:     err,
		}
		if len(images) > 0 {
			msg.Image = images[0]
		}

		return msg
	}
}

func RunImageInspect(service *Service, image string) tea.Cmd {
	return func() tea.Msg {
		details, err := service.RunImageInspect(image)

		msg := ImageActionMsg{
			Action: InspectImageAction,
			Image:  image,
			Err:    err,
		}
		if err == "" {
			msg.Details = &details
		}

		return msg
	}
}

func RunImageHistory(service *Service, image string) tea.Cmd {
	return func() tea.Msg {
		history, err := service.RunImageHistory(image)

		return ImageActionMsg{
			Action:  HistoryImageAction,
			Image:   image,
			Err:     err,
			History: history,
		}
	}
}

func RunVolumeAction(service *Service, volume string, action VolumeAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunVolumeAction(volume, action)

		return VolumeActionMsg{
			Action: action,
			Volume: volume,
			Output: output,
			Err:    err,
		}
	}
}

func RunComposeAction(service *Service, project types.Project, action ComposeAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunComposeAction(project, action)

		return ComposeActionMsg{
			Action:  action,
			Project: project,
			Output:  output,
			Err:     err,
		}
	}
}

func RunComposeLogs(service *Service, project types.Project, options ComposeLogsOptions) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunComposeLogs(project, options)

		return ComposeActionMsg{
			Action:  LogsComposeAction,
			Project: project,
			Output:  output,
			Err:     err,
			Logs:    options,
		}
	}
}

func RunComposeInspect(service *Service, project types.Project) tea.Cmd {
	return func() tea.Msg {
		details, err := service.RunComposeInspect(project)

		msg := ComposeActionMsg{
			Action:  InspectComposeAction,
			Project: project,
			Err:     err,
		}
		if err == "" {
			msg.Details = &details
		}

		return msg
	}
}

func RunBulkVolumeAction(service *Service, volumes []string, action VolumeAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunBulkVolumeAction(volumes, action)

		msg := VolumeActionMsg{
			Action:  action,
			Targets: append([]string(nil), volumes...),
			Output:  output,
			Err:     err,
		}
		if len(volumes) > 0 {
			msg.Volume = volumes[0]
		}

		return msg
	}
}

func RunVolumeInspect(service *Service, volume string) tea.Cmd {
	return func() tea.Msg {
		details, err := service.RunVolumeInspect(volume)

		msg := VolumeActionMsg{
			Action: InspectVolumeAction,
			Volume: volume,
			Err:    err,
		}
		if err == "" {
			msg.Details = &details
		}

		return msg
	}
}

func RunNetworkAction(service *Service, network, target string, action NetworkAction) tea.Cmd {
	return func() tea.Msg {
		output, err := service.RunNetworkAction(network, target, action)

		return NetworkActionMsg{
			Action:  action,
			Network: network,
			Target:  target,
			Output:  output,
			Err:     err,
		}
	}
}

func RunNetworkInspect(service *Service, network string) tea.Cmd {
	return func() tea.Msg {
		details, err := service.RunNetworkInspect(network)

		msg := NetworkActionMsg{
			Action:  InspectNetworkAction,
			Network: network,
			Err:     err,
		}
		if err == "" {
			msg.Details = &details
		}

		return msg
	}
}
