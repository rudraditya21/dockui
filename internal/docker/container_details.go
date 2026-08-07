package docker

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/rudraditya21/dockui/internal/types"
)

func (s *Service) RunContainerInspect(container string) (types.ContainerDetails, string) {
	stdout, stderr, err := runDocker("inspect", container)
	if err != nil {
		return types.ContainerDetails{}, formatCommandError("docker inspect", stderr, err)
	}

	var inspections []struct {
		ID      string `json:"Id"`
		Name    string `json:"Name"`
		Created string `json:"Created"`
		Config  struct {
			Image       string            `json:"Image"`
			Cmd         []string          `json:"Cmd"`
			Entrypoint  []string          `json:"Entrypoint"`
			WorkingDir  string            `json:"WorkingDir"`
			User        string            `json:"User"`
			Env         []string          `json:"Env"`
			Labels      map[string]string `json:"Labels"`
			Healthcheck *struct {
				Test []string `json:"Test"`
			} `json:"Healthcheck"`
		} `json:"Config"`
		State struct {
			Status string `json:"Status"`
			Health *struct {
				Status        string `json:"Status"`
				FailingStreak int    `json:"FailingStreak"`
			} `json:"Health"`
		} `json:"State"`
		HostConfig struct {
			RestartPolicy struct {
				Name              string `json:"Name"`
				MaximumRetryCount int    `json:"MaximumRetryCount"`
			} `json:"RestartPolicy"`
		} `json:"HostConfig"`
		Mounts []struct {
			Type        string `json:"Type"`
			Name        string `json:"Name"`
			Source      string `json:"Source"`
			Destination string `json:"Destination"`
			Mode        string `json:"Mode"`
			RW          bool   `json:"RW"`
		} `json:"Mounts"`
		NetworkSettings struct {
			Networks map[string]struct {
				IPAddress           string   `json:"IPAddress"`
				GlobalIPv6Address   string   `json:"GlobalIPv6Address"`
				Aliases             []string `json:"Aliases"`
				MacAddress          string   `json:"MacAddress"`
				NetworkID           string   `json:"NetworkID"`
				EndpointID          string   `json:"EndpointID"`
				Gateway             string   `json:"Gateway"`
				IPPrefixLen         int      `json:"IPPrefixLen"`
				GlobalIPv6PrefixLen int      `json:"GlobalIPv6PrefixLen"`
			} `json:"Networks"`
		} `json:"NetworkSettings"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return types.ContainerDetails{}, fmt.Sprintf("parse docker inspect output: %v", parseErr)
	}
	if len(inspections) == 0 {
		return types.ContainerDetails{}, "container inspect returned no data"
	}

	inspection := inspections[0]
	details := types.ContainerDetails{
		ID:            shortContainerID(inspection.ID),
		Name:          strings.TrimPrefix(strings.TrimSpace(inspection.Name), "/"),
		Image:         fallbackSystemField(inspection.Config.Image),
		State:         fallbackSystemField(inspection.State.Status),
		Status:        fallbackSystemField(inspection.State.Status),
		Command:       joinCommand(inspection.Config.Cmd),
		Entrypoint:    joinCommand(inspection.Config.Entrypoint),
		WorkingDir:    fallbackSystemField(inspection.Config.WorkingDir),
		User:          fallbackSystemField(inspection.Config.User),
		CreatedAt:     formatCreatedAt(inspection.Created),
		RestartPolicy: formatRestartPolicy(inspection.HostConfig.RestartPolicy.Name, inspection.HostConfig.RestartPolicy.MaximumRetryCount),
		HealthStatus:  formatHealthStatus(inspection.State.Health),
		Healthcheck:   formatHealthcheck(inspection.Config.Healthcheck),
		Env:           append([]string(nil), inspection.Config.Env...),
		Labels:        sortedLabelPairs(inspection.Config.Labels),
	}

	details.Mounts, details.BindMounts = formatContainerMounts(inspection.Mounts)
	details.Networks, details.IPs = formatContainerNetworks(inspection.NetworkSettings.Networks)

	sort.Strings(details.Env)

	return details, ""
}

func joinCommand(parts []string) string {
	filtered := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			filtered = append(filtered, part)
		}
	}
	if len(filtered) == 0 {
		return "-"
	}

	return strings.Join(filtered, " ")
}

func formatRestartPolicy(name string, retries int) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "-"
	}
	if retries > 0 {
		return fmt.Sprintf("%s (%d retries)", name, retries)
	}

	return name
}

func formatHealthStatus(health *struct {
	Status        string `json:"Status"`
	FailingStreak int    `json:"FailingStreak"`
}) string {
	if health == nil {
		return "not configured"
	}
	status := strings.TrimSpace(health.Status)
	if status == "" {
		status = "unknown"
	}
	if health.FailingStreak > 0 {
		return fmt.Sprintf("%s (failing streak %d)", status, health.FailingStreak)
	}

	return status
}

func formatHealthcheck(healthcheck *struct {
	Test []string `json:"Test"`
}) string {
	if healthcheck == nil || len(healthcheck.Test) == 0 {
		return "-"
	}

	return strings.Join(healthcheck.Test, " ")
}

func sortedLabelPairs(labels map[string]string) []string {
	if len(labels) == 0 {
		return nil
	}

	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	values := make([]string, 0, len(keys))
	for _, key := range keys {
		values = append(values, key+"="+labels[key])
	}

	return values
}

func formatContainerMounts(mounts []struct {
	Type        string `json:"Type"`
	Name        string `json:"Name"`
	Source      string `json:"Source"`
	Destination string `json:"Destination"`
	Mode        string `json:"Mode"`
	RW          bool   `json:"RW"`
}) ([]string, []string) {
	all := make([]string, 0, len(mounts))
	binds := make([]string, 0)

	for _, mount := range mounts {
		mode := "ro"
		if mount.RW {
			mode = "rw"
		}

		source := strings.TrimSpace(mount.Source)
		if strings.TrimSpace(mount.Name) != "" {
			source = mount.Name
		}
		if source == "" {
			source = "-"
		}

		line := fmt.Sprintf("%s %s -> %s (%s)", mount.Type, source, fallbackSystemField(mount.Destination), mode)
		all = append(all, line)
		if mount.Type == "bind" {
			binds = append(binds, line)
		}
	}

	sort.Strings(all)
	sort.Strings(binds)
	return all, binds
}

func formatContainerNetworks(networks map[string]struct {
	IPAddress           string   `json:"IPAddress"`
	GlobalIPv6Address   string   `json:"GlobalIPv6Address"`
	Aliases             []string `json:"Aliases"`
	MacAddress          string   `json:"MacAddress"`
	NetworkID           string   `json:"NetworkID"`
	EndpointID          string   `json:"EndpointID"`
	Gateway             string   `json:"Gateway"`
	IPPrefixLen         int      `json:"IPPrefixLen"`
	GlobalIPv6PrefixLen int      `json:"GlobalIPv6PrefixLen"`
}) ([]string, []string) {
	names := make([]string, 0, len(networks))
	for name := range networks {
		names = append(names, name)
	}
	sort.Strings(names)

	networkLines := make([]string, 0, len(names))
	ipLines := make([]string, 0, len(names)*2)
	for _, name := range names {
		network := networks[name]
		aliases := uniqueNonEmpty(network.Aliases)
		aliasText := ""
		if len(aliases) > 0 {
			aliasText = " aliases=" + strings.Join(aliases, ",")
		}

		networkLines = append(networkLines, name+aliasText)

		if ip := strings.TrimSpace(network.IPAddress); ip != "" {
			ipLines = append(ipLines, fmt.Sprintf("%s ipv4=%s", name, ip))
		}
		if ip := strings.TrimSpace(network.GlobalIPv6Address); ip != "" {
			ipLines = append(ipLines, fmt.Sprintf("%s ipv6=%s", name, ip))
		}
	}

	return networkLines, ipLines
}

func uniqueNonEmpty(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
