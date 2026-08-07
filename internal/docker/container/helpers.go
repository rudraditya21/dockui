package container

import (
	"fmt"
	"sort"
	"strings"
	"time"

	dockershared "github.com/rudraditya21/dockui/internal/docker/shared"
)

func parseContainerCreatedAt(value string) int64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}

	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.Unix()
	}

	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.Unix()
	}

	return 0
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

		line := fmt.Sprintf("%s %s -> %s (%s)", mount.Type, source, dockershared.FallbackSystemField(mount.Destination), mode)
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
