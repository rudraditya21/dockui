package volume

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/types"
)

type VolumeActionMsg struct {
	Action  VolumeAction
	Volume  string
	Targets []string
	Output  string
	Err     string
	Details *types.VolumeDetails
}

func RunVolumeAction(service *docker.Service, volume string, action VolumeAction) tea.Cmd {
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

func RunBulkVolumeAction(service *docker.Service, volumes []string, action VolumeAction) tea.Cmd {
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

func RunVolumeInspect(service *docker.Service, volume string) tea.Cmd {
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
