package app

import "github.com/rudraditya21/dockui/internal/types"

func retainLastGoodData(previous, current types.Snapshot) types.Snapshot {
	if current.Errors.System != "" {
		current.System = previous.System
	}
	if current.Errors.Containers != "" {
		current.Containers = previous.Containers
	}
	if current.Errors.Images != "" {
		current.Images = previous.Images
	}
	if current.Errors.Volumes != "" {
		current.Volumes = previous.Volumes
	}
	if current.Errors.Networks != "" {
		current.Networks = previous.Networks
	}
	if current.Errors.Projects != "" {
		current.Projects = previous.Projects
	}

	return current
}
