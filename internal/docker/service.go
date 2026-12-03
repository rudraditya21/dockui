package docker

import (
	"sync/atomic"

	composepkg "github.com/rudraditya21/dockui/internal/docker/compose"
	containerpkg "github.com/rudraditya21/dockui/internal/docker/container"
	imagepkg "github.com/rudraditya21/dockui/internal/docker/image"
	networkpkg "github.com/rudraditya21/dockui/internal/docker/network"
	systempkg "github.com/rudraditya21/dockui/internal/docker/system"
	volumepkg "github.com/rudraditya21/dockui/internal/docker/volume"
	"github.com/rudraditya21/dockui/internal/types"
)

type Service struct {
	snapshotRevision atomic.Uint64

	containerService *containerpkg.Service
	imageService     *imagepkg.Service
	networkService   *networkpkg.Service
	volumeService    *volumepkg.Service
	composeService   *composepkg.Service
	systemService    *systempkg.Service
}

func (s *Service) SnapshotRevision() uint64 {
	return s.snapshotRevision.Load()
}

func NewService() *Service {
	return &Service{
		containerService: containerpkg.NewService(),
		imageService:     imagepkg.NewService(),
		networkService:   networkpkg.NewService(),
		volumeService:    volumepkg.NewService(),
		composeService:   composepkg.NewService(),
		systemService:    systempkg.NewService(),
	}
}

func (s *Service) Containers() *containerpkg.Service {
	return s.containerService
}

func (s *Service) Images() *imagepkg.Service {
	return s.imageService
}

func (s *Service) Networks() *networkpkg.Service {
	return s.networkService
}

func (s *Service) Volumes() *volumepkg.Service {
	return s.volumeService
}

func (s *Service) Compose() *composepkg.Service {
	return s.composeService
}

func (s *Service) System() *systempkg.Service {
	return s.systemService
}

func (s *Service) Snapshot() types.Snapshot {
	snapshot := types.Snapshot{}

	info, infoErr := s.systemService.Info()
	snapshot.Info = info

	if infoErr != "" {
		snapshot.Errors.General = infoErr
	}

	if !snapshot.Info.Connected {
		snapshot.Errors.System = snapshot.Errors.General
		snapshot.Errors.Containers = snapshot.Errors.General
		snapshot.Errors.Images = snapshot.Errors.General
		snapshot.Errors.Volumes = snapshot.Errors.General
		snapshot.Errors.Networks = snapshot.Errors.General
		snapshot.Errors.Projects = snapshot.Errors.General

		return snapshot
	}

	snapshot.System.Buildx, snapshot.System.Compose = s.systemService.FeatureStatuses()

	system, err := s.systemService.Details()
	system.Buildx = snapshot.System.Buildx
	system.Compose = snapshot.System.Compose
	snapshot.System = system
	if err != "" {
		snapshot.Errors.System = err
	}

	diskUsage, err := s.systemService.DiskUsage()
	if err != "" {
		if snapshot.Errors.System != "" {
			snapshot.Errors.System += "\n" + err
		} else {
			snapshot.Errors.System = err
		}
	} else {
		snapshot.System.DiskUsage = diskUsage
	}

	containers, err := s.containerService.List()
	snapshot.Containers = containers
	if err != "" {
		snapshot.Errors.Containers = err
	}

	images, err := s.imageService.List()
	if err != "" {
		snapshot.Errors.Images = err
	} else {
		snapshot.Images = images
	}

	volumes, err := s.volumeService.List()
	if err != "" {
		snapshot.Errors.Volumes = err
	} else {
		snapshot.Volumes = volumes
	}

	networks, err := s.networkService.List()
	if err != "" {
		snapshot.Errors.Networks = err
	} else {
		snapshot.Networks = networks
	}

	projects, err := s.composeService.List()
	if err != "" {
		snapshot.Errors.Projects = err
	} else {
		snapshot.Projects = projects
	}

	return snapshot
}
