package container

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	dockershared "github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

func (s *Service) containers() ([]types.Container, string) {
	type containerRow struct {
		ID     string `json:"ID"`
		Names  string `json:"Names"`
		Image  string `json:"Image"`
		Ports  string `json:"Ports"`
		State  string `json:"State"`
		Status string `json:"Status"`
	}

	rows, err := dockershared.DecodeJSONLines[containerRow]("ps", "-a", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	inspectByID, inspectErr := s.inspectContainers(ids)
	statsByID, statsErr := s.containerStats()

	warnings := make([]string, 0, 2)
	if inspectErr != "" {
		warnings = append(warnings, inspectErr)
	}
	if statsErr != "" {
		warnings = append(warnings, statsErr)
	}

	containers := make([]types.Container, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		row := rows[i]
		container := types.Container{
			ID:            row.ID,
			Name:          row.Names,
			Image:         row.Image,
			Ports:         row.Ports,
			State:         row.State,
			Status:        row.Status,
			CPU:           "-",
			Memory:        "-",
			MemoryPercent: "-",
			DiskIO:        "-",
			NetworkIO:     "-",
		}

		if inspect, ok := inspectByID[row.ID]; ok {
			container.CreatedUnix = inspect.CreatedUnix
			container.PID = inspect.PID
			container.Networks = inspect.Networks
		}

		if stats, ok := statsByID[row.ID]; ok {
			container.CPU = dockershared.FallbackMetric(stats.CPU, "-")
			container.Memory = dockershared.FallbackMetric(stats.Memory, "-")
			container.MemoryPercent = dockershared.FallbackMetric(stats.MemoryPercent, "-")
			container.DiskIO = dockershared.FallbackMetric(stats.DiskIO, "-")
			container.NetworkIO = dockershared.FallbackMetric(stats.NetworkIO, "-")
		}

		containers = append(containers, container)
	}

	return containers, strings.Join(warnings, "\n")
}

func (s *Service) inspectContainers(ids []string) (map[string]types.ContainerInspect, string) {
	if len(ids) == 0 {
		return map[string]types.ContainerInspect{}, ""
	}

	args := append([]string{"inspect"}, ids...)
	stdout, stderr, err := dockershared.RunDocker(args...)
	if err != nil {
		return nil, dockershared.FormatCommandError("docker inspect", stderr, err)
	}

	var inspections []struct {
		ID      string `json:"Id"`
		Created string `json:"Created"`
		State   struct {
			Pid int `json:"Pid"`
		} `json:"State"`
		NetworkSettings struct {
			Networks map[string]struct{} `json:"Networks"`
		} `json:"NetworkSettings"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return nil, fmt.Sprintf("parse docker inspect output: %v", parseErr)
	}

	result := make(map[string]types.ContainerInspect, len(inspections))
	for _, inspection := range inspections {
		networkNames := make([]string, 0, len(inspection.NetworkSettings.Networks))
		for name := range inspection.NetworkSettings.Networks {
			networkNames = append(networkNames, name)
		}
		sort.Strings(networkNames)

		result[dockershared.ShortContainerID(inspection.ID)] = types.ContainerInspect{
			CreatedUnix: parseContainerCreatedAt(inspection.Created),
			PID:         inspection.State.Pid,
			Networks:    strings.Join(networkNames, ","),
		}
	}

	return result, ""
}

func (s *Service) containerStats() (map[string]types.ContainerStat, string) {
	type statsRow struct {
		ID       string `json:"ID"`
		CPUPerc  string `json:"CPUPerc"`
		MemUsage string `json:"MemUsage"`
		MemPerc  string `json:"MemPerc"`
		NetIO    string `json:"NetIO"`
		BlockIO  string `json:"BlockIO"`
	}

	rows, err := dockershared.DecodeJSONLines[statsRow]("stats", "--no-stream", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	result := make(map[string]types.ContainerStat, len(rows))
	for _, row := range rows {
		result[row.ID] = types.ContainerStat{
			CPU:           strings.TrimSpace(row.CPUPerc),
			Memory:        strings.TrimSpace(row.MemUsage),
			MemoryPercent: strings.TrimSpace(row.MemPerc),
			DiskIO:        strings.TrimSpace(row.BlockIO),
			NetworkIO:     strings.TrimSpace(row.NetIO),
		}
	}

	return result, ""
}

func (s *Service) ContainerLiveStats() ([]types.ContainerLiveStats, string) {
	statsByID, err := s.containerStats()
	if err != "" {
		return nil, err
	}

	stats := make([]types.ContainerLiveStats, 0, len(statsByID))
	for id, stat := range statsByID {
		stats = append(stats, types.ContainerLiveStats{
			ID:            id,
			CPU:           dockershared.FallbackMetric(stat.CPU, "-"),
			Memory:        dockershared.FallbackMetric(stat.Memory, "-"),
			MemoryPercent: dockershared.FallbackMetric(stat.MemoryPercent, "-"),
			DiskIO:        dockershared.FallbackMetric(stat.DiskIO, "-"),
			NetworkIO:     dockershared.FallbackMetric(stat.NetworkIO, "-"),
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].ID < stats[j].ID
	})

	return stats, ""
}

func (s *Service) RunContainerInspect(container string) (types.ContainerDetails, string) {
	stdout, stderr, err := dockershared.RunDocker("inspect", container)
	if err != nil {
		return types.ContainerDetails{}, dockershared.FormatCommandError("docker inspect", stderr, err)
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
		ID:            dockershared.ShortContainerID(inspection.ID),
		Name:          strings.TrimPrefix(strings.TrimSpace(inspection.Name), "/"),
		Image:         dockershared.FallbackSystemField(inspection.Config.Image),
		State:         dockershared.FallbackSystemField(inspection.State.Status),
		Status:        dockershared.FallbackSystemField(inspection.State.Status),
		Command:       dockershared.JoinCommand(inspection.Config.Cmd),
		Entrypoint:    dockershared.JoinCommand(inspection.Config.Entrypoint),
		WorkingDir:    dockershared.FallbackSystemField(inspection.Config.WorkingDir),
		User:          dockershared.FallbackSystemField(inspection.Config.User),
		CreatedAt:     dockershared.FormatCreatedAt(inspection.Created),
		RestartPolicy: formatRestartPolicy(inspection.HostConfig.RestartPolicy.Name, inspection.HostConfig.RestartPolicy.MaximumRetryCount),
		HealthStatus:  formatHealthStatus(inspection.State.Health),
		Healthcheck:   formatHealthcheck(inspection.Config.Healthcheck),
		Env:           append([]string(nil), inspection.Config.Env...),
		Labels:        dockershared.SortedLabelPairs(inspection.Config.Labels),
	}

	details.Mounts, details.BindMounts = formatContainerMounts(inspection.Mounts)
	details.Networks, details.IPs = formatContainerNetworks(inspection.NetworkSettings.Networks)

	sort.Strings(details.Env)

	return details, ""
}
