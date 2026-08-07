package compose

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/types"
)

type ComposeActionMsg struct {
	Action  compose.ComposeAction
	Project types.Project
	Output  string
	Err     string
	Logs    types.ComposeLogsOptions
	Details *types.ComposeDetails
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
