package docker

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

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

	rows, err := decodeJSONLines[containerRow]("ps", "-a", "--format", "{{json .}}")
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
			container.CPU = fallbackMetric(stats.CPU, "-")
			container.Memory = fallbackMetric(stats.Memory, "-")
			container.MemoryPercent = fallbackMetric(stats.MemoryPercent, "-")
			container.DiskIO = fallbackMetric(stats.DiskIO, "-")
			container.NetworkIO = fallbackMetric(stats.NetworkIO, "-")
		}

		containers = append(containers, container)
	}

	return containers, strings.Join(warnings, "\n")
}

func (s *Service) inspectContainers(ids []string) (map[string]containerInspect, string) {
	if len(ids) == 0 {
		return map[string]containerInspect{}, ""
	}

	args := append([]string{"inspect"}, ids...)
	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return nil, formatCommandError("docker inspect", stderr, err)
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

	result := make(map[string]containerInspect, len(inspections))
	for _, inspection := range inspections {
		networkNames := make([]string, 0, len(inspection.NetworkSettings.Networks))
		for name := range inspection.NetworkSettings.Networks {
			networkNames = append(networkNames, name)
		}
		sort.Strings(networkNames)

		result[shortContainerID(inspection.ID)] = containerInspect{
			CreatedUnix: parseContainerCreatedAt(inspection.Created),
			PID:         inspection.State.Pid,
			Networks:    strings.Join(networkNames, ","),
		}
	}

	return result, ""
}

func (s *Service) containerStats() (map[string]containerStat, string) {
	type statsRow struct {
		ID       string `json:"ID"`
		CPUPerc  string `json:"CPUPerc"`
		MemUsage string `json:"MemUsage"`
		MemPerc  string `json:"MemPerc"`
		NetIO    string `json:"NetIO"`
		BlockIO  string `json:"BlockIO"`
	}

	rows, err := decodeJSONLines[statsRow]("stats", "--no-stream", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	result := make(map[string]containerStat, len(rows))
	for _, row := range rows {
		result[row.ID] = containerStat{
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
			CPU:           fallbackMetric(stat.CPU, "-"),
			Memory:        fallbackMetric(stat.Memory, "-"),
			MemoryPercent: fallbackMetric(stat.MemoryPercent, "-"),
			DiskIO:        fallbackMetric(stat.DiskIO, "-"),
			NetworkIO:     fallbackMetric(stat.NetworkIO, "-"),
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].ID < stats[j].ID
	})

	return stats, ""
}

type containerInspect struct {
	CreatedUnix int64
	PID         int
	Networks    string
}

type containerStat struct {
	CPU           string
	Memory        string
	MemoryPercent string
	DiskIO        string
	NetworkIO     string
}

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
