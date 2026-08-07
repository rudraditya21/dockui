package docker

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/rudraditya21/dockui/internal/types"
	"github.com/rudraditya21/dockui/internal/utils"
)

func (s *Service) RunVolumeInspect(volume string) (types.VolumeDetails, string) {
	stdout, stderr, err := runDocker("volume", "inspect", volume)
	if err != nil {
		return types.VolumeDetails{}, formatCommandError("docker volume inspect", stderr, err)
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
	} else if mountSize := directorySize(inspection.Mountpoint); mountSize != "" {
		size = mountSize
		usageSource = "mountpoint scan"
	}

	attachedByName, attachedErr := s.attachedVolumeContainers()
	if attachedErr != "" {
		return types.VolumeDetails{}, attachedErr
	}

	details := types.VolumeDetails{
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
