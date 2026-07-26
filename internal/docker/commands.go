package docker

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type SnapshotMsg struct {
	Snapshot Snapshot
}

type ContainerActionMsg struct {
	Action    ContainerAction
	Container string
	Output    string
	Err       string
}

type VolumeActionMsg struct {
	Action VolumeAction
	Volume string
	Output string
	Err    string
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
