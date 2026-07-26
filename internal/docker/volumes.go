package docker

import (
	"encoding/json"
	"fmt"
)

func (s *Service) volumes() ([]Volume, string) {
	type volumeRow struct {
		Name   string `json:"Name"`
		Driver string `json:"Driver"`
		Scope  string `json:"Scope"`
	}

	rows, err := decodeJSONLines[volumeRow]("volume", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}

	inspectByName, inspectErr := s.inspectVolumes(names)

	volumes := make([]Volume, 0, len(rows))
	for _, row := range rows {
		volume := Volume{
			Name:   row.Name,
			Driver: row.Driver,
			Scope:  row.Scope,
			Size:   "-",
		}
		if inspect, ok := inspectByName[row.Name]; ok {
			volume.CreatedAt = inspect.CreatedAt
			volume.Size = inspect.Size
		}

		volumes = append(volumes, volume)
	}

	return volumes, inspectErr
}

func (s *Service) inspectVolumes(names []string) (map[string]volumeInspect, string) {
	if len(names) == 0 {
		return map[string]volumeInspect{}, ""
	}

	args := append([]string{"volume", "inspect"}, names...)
	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return nil, formatCommandError("docker volume inspect", stderr, err)
	}

	var inspections []struct {
		Name       string `json:"Name"`
		CreatedAt  string `json:"CreatedAt"`
		Mountpoint string `json:"Mountpoint"`
		UsageData  *struct {
			Size int64 `json:"Size"`
		} `json:"UsageData"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return nil, fmt.Sprintf("parse docker volume inspect output: %v", parseErr)
	}

	result := make(map[string]volumeInspect, len(inspections))
	for _, inspection := range inspections {
		size := "-"
		if inspection.UsageData != nil && inspection.UsageData.Size > 0 {
			size = humanBytes(inspection.UsageData.Size)
		} else if mountSize := directorySize(inspection.Mountpoint); mountSize != "" {
			size = mountSize
		}

		result[inspection.Name] = volumeInspect{
			CreatedAt: formatCreatedAt(inspection.CreatedAt),
			Size:      size,
		}
	}

	return result, ""
}

type volumeInspect struct {
	CreatedAt string
	Size      string
}
