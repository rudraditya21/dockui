package network

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rudraditya21/dockui/internal/types"
)

type NetworkActionMsg struct {
	Action  NetworkAction
	Network string
	Target  string
	Output  string
	Err     string
	Details *types.NetworkDetails
}

type ServiceAPI interface {
	RunNetworkAction(string, string, NetworkAction) (string, string)
	RunNetworkInspect(string) (types.NetworkDetails, string)
}

func RunNetworkAction(service ServiceAPI, network, target string, action NetworkAction) tea.Cmd {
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

func RunNetworkInspect(service ServiceAPI, network string) tea.Cmd {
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
