package docker

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/rudraditya21/dockui/internal/types"
)

func (s *Service) RunNetworkInspect(network string) (types.NetworkDetails, string) {
	stdout, stderr, err := runDocker("network", "inspect", network)
	if err != nil {
		return types.NetworkDetails{}, formatCommandError("docker network inspect", stderr, err)
	}

	var inspections []struct {
		ID         string            `json:"Id"`
		Name       string            `json:"Name"`
		Driver     string            `json:"Driver"`
		Scope      string            `json:"Scope"`
		Created    string            `json:"Created"`
		Internal   bool              `json:"Internal"`
		Attachable bool              `json:"Attachable"`
		Ingress    bool              `json:"Ingress"`
		EnableIPv6 bool              `json:"EnableIPv6"`
		Labels     map[string]string `json:"Labels"`
		Options    map[string]string `json:"Options"`
		IPAM       struct {
			Config []struct {
				Subnet  string `json:"Subnet"`
				Gateway string `json:"Gateway"`
			} `json:"Config"`
		} `json:"IPAM"`
		Containers map[string]struct {
			Name        string `json:"Name"`
			IPv4Address string `json:"IPv4Address"`
			IPv6Address string `json:"IPv6Address"`
		} `json:"Containers"`
		Peers []struct {
			Name string `json:"Name"`
			IP   string `json:"IP"`
		} `json:"Peers"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return types.NetworkDetails{}, fmt.Sprintf("parse docker network inspect output: %v", parseErr)
	}
	if len(inspections) == 0 {
		return types.NetworkDetails{}, "network inspect returned no data"
	}

	inspection := inspections[0]
	details := types.NetworkDetails{
		ID:         shortContainerID(inspection.ID),
		Name:       inspection.Name,
		Driver:     fallbackSystemField(inspection.Driver),
		Scope:      fallbackSystemField(inspection.Scope),
		CreatedAt:  formatCreatedAt(inspection.Created),
		Internal:   inspection.Internal,
		Attachable: inspection.Attachable,
		Ingress:    inspection.Ingress,
		EnableIPv6: inspection.EnableIPv6,
		Labels:     sortedLabelPairs(inspection.Labels),
		Options:    sortedLabelPairs(inspection.Options),
	}

	for _, cfg := range inspection.IPAM.Config {
		if subnet := strings.TrimSpace(cfg.Subnet); subnet != "" {
			details.Subnets = append(details.Subnets, subnet)
		}
		if gateway := strings.TrimSpace(cfg.Gateway); gateway != "" {
			details.Gateways = append(details.Gateways, gateway)
		}
	}
	sort.Strings(details.Subnets)
	sort.Strings(details.Gateways)

	containerLines := make([]string, 0, len(inspection.Containers))
	for _, container := range inspection.Containers {
		name := strings.TrimSpace(container.Name)
		if name == "" {
			name = "unknown"
		}

		line := name
		parts := make([]string, 0, 2)
		if ipv4 := strings.TrimSpace(container.IPv4Address); ipv4 != "" {
			parts = append(parts, "ipv4="+trimCIDR(ipv4))
		}
		if ipv6 := strings.TrimSpace(container.IPv6Address); ipv6 != "" {
			parts = append(parts, "ipv6="+trimCIDR(ipv6))
		}
		if len(parts) > 0 {
			line += " (" + strings.Join(parts, ", ") + ")"
		}
		containerLines = append(containerLines, line)
	}
	sort.Strings(containerLines)
	details.Containers = containerLines

	peerLines := make([]string, 0, len(inspection.Peers))
	for _, peer := range inspection.Peers {
		line := strings.TrimSpace(peer.Name)
		if ip := strings.TrimSpace(peer.IP); ip != "" {
			if line != "" {
				line += " "
			}
			line += ip
		}
		if strings.TrimSpace(line) != "" {
			peerLines = append(peerLines, line)
		}
	}
	sort.Strings(peerLines)
	details.Peers = peerLines

	return details, ""
}

func trimCIDR(value string) string {
	value = strings.TrimSpace(value)
	if idx := strings.Index(value, "/"); idx >= 0 {
		return value[:idx]
	}
	return value
}
