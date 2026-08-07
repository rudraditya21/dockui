package docker

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/rudraditya21/dockui/internal/types"
	"github.com/rudraditya21/dockui/internal/utils"
)

func (s *Service) volumes() ([]types.Volume, string) {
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
	attachedByName, attachedErr := s.attachedVolumeContainers()

	volumes := make([]types.Volume, 0, len(rows))
	for _, row := range rows {
		volume := types.Volume{
			Name:               row.Name,
			Driver:             row.Driver,
			Scope:              row.Scope,
			Size:               "-",
			Mountpoint:         "-",
			AttachedContainers: "-",
			Labels:             "-",
			UsageSource:        "-",
		}
		if inspect, ok := inspectByName[row.Name]; ok {
			volume.CreatedAt = inspect.CreatedAt
			volume.Size = inspect.Size
			volume.Mountpoint = inspect.Mountpoint
			volume.Labels = inspect.Labels
			volume.UsageSource = inspect.UsageSource
		}
		if attached, ok := attachedByName[row.Name]; ok && len(attached) > 0 {
			volume.AttachedContainers = strings.Join(attached, ", ")
		}

		volumes = append(volumes, volume)
	}

	return volumes, joinErrors(inspectErr, attachedErr)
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
		Name       string            `json:"Name"`
		CreatedAt  string            `json:"CreatedAt"`
		Mountpoint string            `json:"Mountpoint"`
		Labels     map[string]string `json:"Labels"`
		UsageData  *struct {
			Size     int64 `json:"Size"`
			RefCount int64 `json:"RefCount"`
		} `json:"UsageData"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return nil, fmt.Sprintf("parse docker volume inspect output: %v", parseErr)
	}

	result := make(map[string]volumeInspect, len(inspections))
	for _, inspection := range inspections {
		size := "-"
		usageSource := "unavailable"
		if inspection.UsageData != nil {
			size = utils.HumanBytes(inspection.UsageData.Size)
			usageSource = "docker usage data"
		} else if mountSize := directorySize(inspection.Mountpoint); mountSize != "" {
			size = mountSize
			usageSource = "mountpoint scan"
		}

		result[inspection.Name] = volumeInspect{
			CreatedAt:   formatCreatedAt(inspection.CreatedAt),
			Size:        size,
			Mountpoint:  fallbackSystemField(inspection.Mountpoint),
			Labels:      formatLabels(inspection.Labels),
			UsageSource: usageSource,
		}
	}

	return result, ""
}

func (s *Service) attachedVolumeContainers() (map[string][]string, string) {
	stdout, stderr, err := runDocker("ps", "-aq")
	if err != nil {
		return nil, formatCommandError("docker ps -aq", stderr, err)
	}

	ids := strings.Fields(stdout)
	if len(ids) == 0 {
		return map[string][]string{}, ""
	}

	args := append([]string{"inspect"}, ids...)
	stdout, stderr, err = runDocker(args...)
	if err != nil {
		return nil, formatCommandError("docker inspect", stderr, err)
	}

	var inspections []struct {
		Name   string `json:"Name"`
		Mounts []struct {
			Type string `json:"Type"`
			Name string `json:"Name"`
		} `json:"Mounts"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return nil, fmt.Sprintf("parse docker inspect mounts output: %v", parseErr)
	}

	result := make(map[string][]string)
	for _, inspection := range inspections {
		containerName := strings.TrimPrefix(strings.TrimSpace(inspection.Name), "/")
		if containerName == "" {
			continue
		}

		for _, mount := range inspection.Mounts {
			if mount.Type != "volume" || strings.TrimSpace(mount.Name) == "" {
				continue
			}
			result[mount.Name] = append(result[mount.Name], containerName)
		}
	}

	for name, containers := range result {
		sort.Strings(containers)
		result[name] = uniqueStrings(containers)
	}

	return result, ""
}

func formatLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return "-"
	}

	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+labels[key])
	}

	return strings.Join(parts, ", ")
}

func joinErrors(values ...string) string {
	errors := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			errors = append(errors, value)
		}
	}

	return strings.Join(errors, "\n")
}

func uniqueStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}

	result := values[:1]
	for _, value := range values[1:] {
		if value != result[len(result)-1] {
			result = append(result, value)
		}
	}

	return result
}

type volumeInspect struct {
	CreatedAt   string
	Size        string
	Mountpoint  string
	Labels      string
	UsageSource string
}
