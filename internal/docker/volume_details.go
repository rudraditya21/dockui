package docker

import (
	"encoding/json"
	"fmt"
	"sort"
)

func (s *Service) RunVolumeInspect(volume string) (VolumeDetails, string) {
	stdout, stderr, err := runDocker("volume", "inspect", volume)
	if err != nil {
		return VolumeDetails{}, formatCommandError("docker volume inspect", stderr, err)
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
		return VolumeDetails{}, fmt.Sprintf("parse docker volume inspect output: %v", parseErr)
	}
	if len(inspections) == 0 {
		return VolumeDetails{}, "volume inspect returned no data"
	}

	inspection := inspections[0]
	size := "-"
	usageSource := "unavailable"
	if inspection.UsageData != nil {
		size = humanBytes(inspection.UsageData.Size)
		usageSource = "docker usage data"
	} else if mountSize := directorySize(inspection.Mountpoint); mountSize != "" {
		size = mountSize
		usageSource = "mountpoint scan"
	}

	attachedByName, attachedErr := s.attachedVolumeContainers()
	if attachedErr != "" {
		return VolumeDetails{}, attachedErr
	}

	details := VolumeDetails{
		Name:               inspection.Name,
		Driver:             fallbackSystemField(inspection.Driver),
		Scope:              fallbackSystemField(inspection.Scope),
		CreatedAt:          formatCreatedAt(inspection.CreatedAt),
		Mountpoint:         fallbackSystemField(inspection.Mountpoint),
		Size:               size,
		UsageSource:        usageSource,
		AttachedContainers: append([]string(nil), attachedByName[inspection.Name]...),
		Labels:             sortedLabelPairs(inspection.Labels),
		Options:            sortedLabelPairs(inspection.Options),
	}

	sort.Strings(details.AttachedContainers)
	return details, ""
}
