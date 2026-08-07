package network

import "fmt"

type NetworkAction string

const (
	CreateNetworkAction     NetworkAction = "create"
	InspectNetworkAction    NetworkAction = "inspect"
	RemoveNetworkAction     NetworkAction = "remove"
	ConnectNetworkAction    NetworkAction = "connect"
	DisconnectNetworkAction NetworkAction = "disconnect"
)

func (s *Service) RunNetworkAction(network, target string, action NetworkAction) (string, string) {
	switch action {
	case CreateNetworkAction:
		_, stderr, err := runDocker("network", "create", target)
		if err != nil {
			return "", formatCommandError("docker network create", stderr, err)
		}

		return fmt.Sprintf("created network %s", target), ""
	case InspectNetworkAction:
		details, err := s.RunNetworkInspect(network)
		if err != "" {
			return "", err
		}

		return fmt.Sprintf("loaded details for %s", details.Name), ""
	case RemoveNetworkAction:
		_, stderr, err := runDocker("network", "rm", network)
		if err != nil {
			return "", formatCommandError("docker network rm", stderr, err)
		}

		return fmt.Sprintf("removed network %s", network), ""
	case ConnectNetworkAction:
		_, stderr, err := runDocker("network", "connect", network, target)
		if err != nil {
			return "", formatCommandError("docker network connect", stderr, err)
		}

		return fmt.Sprintf("connected %s to %s", target, network), ""
	case DisconnectNetworkAction:
		_, stderr, err := runDocker("network", "disconnect", network, target)
		if err != nil {
			return "", formatCommandError("docker network disconnect", stderr, err)
		}

		return fmt.Sprintf("disconnected %s from %s", target, network), ""
	default:
		return "", fmt.Sprintf("unsupported network action: %s", action)
	}
}
