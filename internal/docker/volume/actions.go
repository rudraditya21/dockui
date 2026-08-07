package volume

import (
	"fmt"

	dockershared "github.com/rudraditya21/dockui/internal/docker/shared"
)

type VolumeAction string

const (
	InspectVolumeAction VolumeAction = "inspect"
	RemoveVolumeAction  VolumeAction = "remove"
)

func (s *Service) RunVolumeAction(volume string, action VolumeAction) (string, string) {
	switch action {
	case InspectVolumeAction:
		details, err := s.RunVolumeInspect(volume)
		if err != "" {
			return "", err
		}
		return fmt.Sprintf("loaded details for %s", details.Name), ""
	case RemoveVolumeAction:
		return dockershared.RunContainerMutation("volume", "rm", volume)
	default:
		return "", fmt.Sprintf("unsupported volume action: %s", action)
	}
}

func (s *Service) RunBulkVolumeAction(volumes []string, action VolumeAction) (string, string) {
	switch action {
	case RemoveVolumeAction:
		return dockershared.RunBulkAction("volume", volumes, string(action), func(volume string) (string, string) {
			return s.RunVolumeAction(volume, action)
		})
	default:
		return "", fmt.Sprintf("unsupported bulk volume action: %s", action)
	}
}
