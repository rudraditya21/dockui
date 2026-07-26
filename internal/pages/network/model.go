package network

import "github.com/rudraditya21/dockui/internal/docker"

func OrderedNetworks(networks []docker.Network) []docker.Network {
	system := make([]docker.Network, 0, len(networks))
	user := make([]docker.Network, 0, len(networks))

	for _, network := range networks {
		if IsSystemNetwork(network) {
			system = append(system, network)
			continue
		}

		user = append(user, network)
	}

	ordered := make([]docker.Network, 0, len(networks))
	ordered = append(ordered, system...)
	ordered = append(ordered, user...)
	return ordered
}

func IsSystemNetwork(network docker.Network) bool {
	switch network.Name {
	case "bridge", "host", "none":
		return true
	default:
		return false
	}
}
