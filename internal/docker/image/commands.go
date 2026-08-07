package image

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/types"
)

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

type ServiceAPI interface {
	RunImageAction(string, ImageAction) (string, string)
	RunImageActionWithTarget(string, string, ImageAction) (string, string)
	RunBulkImageAction([]string, ImageAction) (string, string)
	RunImageInspect(string) (types.ImageDetails, string)
	RunImageHistory(string) ([]types.ImageHistoryEntry, string)
}

func RunImageAction(service ServiceAPI, image string, action ImageAction) tea.Cmd {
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

func RunImageActionWithTarget(service ServiceAPI, image, target string, action ImageAction) tea.Cmd {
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

func RunBulkImageAction(service ServiceAPI, images []string, action ImageAction) tea.Cmd {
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

func RunImageInspect(service ServiceAPI, image string) tea.Cmd {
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

func RunImageHistory(service ServiceAPI, image string) tea.Cmd {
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
