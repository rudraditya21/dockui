package compose

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/types"
)

type ComposeActionMsg struct {
	Action  ComposeAction
	Project types.Project
	Output  string
	Err     string
	Logs    types.ComposeLogsOptions
	Details *types.ComposeDetails
}

type ServiceAPI interface {
	RunComposeAction(types.Project, ComposeAction) (string, string)
	RunComposeLogs(types.Project, types.ComposeLogsOptions) (string, string)
	RunComposeInspect(types.Project) (types.ComposeDetails, string)
}

func RunComposeAction(service ServiceAPI, project types.Project, action ComposeAction) tea.Cmd {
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

func RunComposeLogs(service ServiceAPI, project types.Project, options types.ComposeLogsOptions) tea.Cmd {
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

func RunComposeInspect(service ServiceAPI, project types.Project) tea.Cmd {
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
