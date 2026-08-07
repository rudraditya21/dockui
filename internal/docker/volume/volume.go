package volume

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/types"
	"github.com/rudraditya21/dockui/internal/utils"
)

func (s *Service) volumes() ([]types.Volume, string) {
	type volumeRow struct {
		Name   string `json:"Name"`
		Driver string `json:"Driver"`
		Scope  string `json:"Scope"`
	}

	rows, err := docker.DecodeJSONLines[volumeRow]("volume", "ls", "--format", "{{json .}}")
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

func (s *Service) inspectVolumes(names []string) (map[string]types.VolumeInspect, string) {
	if len(names) == 0 {
		return map[string]types.VolumeInspect{}, ""
	}

	args := append([]string{"volume", "inspect"}, names...)
	stdout, stderr, err := docker.RunDocker(args...)
	if err != nil {
		return nil, docker.FormatCommandError("docker volume inspect", stderr, err)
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

	result := make(map[string]types.VolumeInspect, len(inspections))
	for _, inspection := range inspections {
		size := "-"
		usageSource := "unavailable"
		if inspection.UsageData != nil {
			size = utils.HumanBytes(inspection.UsageData.Size)
			usageSource = "docker usage data"
		} else if mountSize := docker.DirectorySize(inspection.Mountpoint); mountSize != "" {
			size = mountSize
			usageSource = "mountpoint scan"
		}

		result[inspection.Name] = types.VolumeInspect{
			CreatedAt:   docker.FormatCreatedAt(inspection.CreatedAt),
			Size:        size,
			Mountpoint:  docker.FallbackSystemField(inspection.Mountpoint),
			Labels:      formatLabels(inspection.Labels),
			UsageSource: usageSource,
		}
	}

	return result, ""
}

func (s *Service) attachedVolumeContainers() (map[string][]string, string) {
	stdout, stderr, err := docker.RunDocker("ps", "-aq")
	if err != nil {
		return nil, docker.FormatCommandError("docker ps -aq", stderr, err)
	}

	ids := strings.Fields(stdout)
	if len(ids) == 0 {
		return map[string][]string{}, ""
	}

	args := append([]string{"inspect"}, ids...)
	stdout, stderr, err = docker.RunDocker(args...)
	if err != nil {
		return nil, docker.FormatCommandError("docker inspect", stderr, err)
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
		result[name] = docker.UniqueStrings(containers)
	}

	return result, ""
}

func (s *docker.Service) RunVolumeInspect(volume string) (types.VolumeDetails, string) {
	stdout, stderr, err := docker.RunDocker("volume", "inspect", volume)
	if err != nil {
		return types.VolumeDetails{}, docker.FormatCommandError("docker volume inspect", stderr, err)
	}

	var inspections []struct {
		Name       string            `json:"Name"`
		Driver     string            `json:"Driver"`
		Scope      string            `json:"Scope"`
		CreatedAt  string            `json:"CreatedAt"`
		Mountpoint string            `json:"Mountpoint"`
		Labels     map[string]string `json:"Labels"`
		Options    map[string]string `json:"Options"`
		UsageData  *struct {
			Size     int64 `json:"Size"`
			RefCount int64 `json:"RefCount"`
		} `json:"UsageData"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return types.VolumeDetails{}, fmt.Sprintf("parse docker volume inspect output: %v", parseErr)
	}
	if len(inspections) == 0 {
		return types.VolumeDetails{}, "volume inspect returned no data"
	}

	inspection := inspections[0]
	size := "-"
	usageSource := "unavailable"
	if inspection.UsageData != nil {
		size = utils.HumanBytes(inspection.UsageData.Size)
		usageSource = "docker usage data"
	} else if mountSize := docker.DirectorySize(inspection.Mountpoint); mountSize != "" {
		size = mountSize
		usageSource = "mountpoint scan"
	}

	attachedByName, attachedErr := s.attachedVolumeContainers()
	if attachedErr != "" {
		return types.VolumeDetails{}, attachedErr
	}

	details := types.VolumeDetails{
		Name:               inspection.Name,
		Driver:             docker.FallbackSystemField(inspection.Driver),
		Scope:              docker.FallbackSystemField(inspection.Scope),
		CreatedAt:          docker.FormatCreatedAt(inspection.CreatedAt),
		Mountpoint:         docker.FallbackSystemField(inspection.Mountpoint),
		Size:               size,
		UsageSource:        usageSource,
		AttachedContainers: append([]string(nil), attachedByName[inspection.Name]...),
		Labels:             sortedLabelPairs(inspection.Labels),
		Options:            sortedLabelPairs(inspection.Options),
	}

	sort.Strings(details.AttachedContainers)
	return details, ""
}
