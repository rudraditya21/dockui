package docker

import (
	"encoding/json"
	"fmt"
	"strings"

	composepkg "github.com/rudraditya21/dockui/internal/docker/compose"
	containerpkg "github.com/rudraditya21/dockui/internal/docker/container"
	imagepkg "github.com/rudraditya21/dockui/internal/docker/image"
	networkpkg "github.com/rudraditya21/dockui/internal/docker/network"
	"github.com/rudraditya21/dockui/internal/docker/shared"
	volumepkg "github.com/rudraditya21/dockui/internal/docker/volume"
	"github.com/rudraditya21/dockui/internal/types"
)

type Service struct {
	containerService *containerpkg.Service
	imageService     *imagepkg.Service
	networkService   *networkpkg.Service
	volumeService    *volumepkg.Service
	composeService   *composepkg.Service
}

func NewService() *Service {
	return &Service{
		containerService: containerpkg.NewService(),
		imageService:     imagepkg.NewService(),
		networkService:   networkpkg.NewService(),
		volumeService:    volumepkg.NewService(),
		composeService:   composepkg.NewService(),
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

func (s *Service) Snapshot() types.Snapshot {
	snapshot := types.Snapshot{}

	snapshot.System.Buildx, snapshot.System.Compose = s.featureStatuses()

	info, infoErr := s.info()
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

	system, err := s.system()
	system.Buildx = snapshot.System.Buildx
	system.Compose = snapshot.System.Compose
	snapshot.System = system
	if err != "" {
		snapshot.Errors.System = err
	}

	diskUsage, err := s.diskUsage()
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

	images, err := s.images()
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

	networks, err := s.networks()
	if err != "" {
		snapshot.Errors.Networks = err
	} else {
		snapshot.Networks = networks
	}

	projects, err := s.projects()
	if err != "" {
		snapshot.Errors.Projects = err
	} else {
		snapshot.Projects = projects
	}

	return snapshot
}

func (s *Service) info() (types.Info, string) {
	stdout, stderr, err := shared.RunDocker("version", "--format", "{{json .}}")
	if strings.TrimSpace(stdout) == "" {
		return types.Info{}, shared.FormatCommandError("docker version", stderr, err)
	}

	var result struct {
		Client struct {
			Version string `json:"Version"`
			Context string `json:"Context"`
		} `json:"Client"`
		Server *struct {
			Version string `json:"Version"`
		} `json:"Server"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &result); parseErr != nil {
		return types.Info{}, fmt.Sprintf("parse docker version output: %v", parseErr)
	}

	info := types.Info{
		Context:       result.Client.Context,
		ClientVersion: result.Client.Version,
	}

	if result.Server != nil {
		info.Connected = true
		info.ServerVersion = result.Server.Version
		return info, ""
	}

	if err != nil {
		return info, shared.FormatCommandError("docker daemon unavailable", stderr, err)
	}

	return info, "docker daemon unavailable"
}

func (s *Service) images() ([]types.Image, string) {
	type imageRow struct {
		ID         string `json:"ID"`
		Repository string `json:"Repository"`
		Tag        string `json:"Tag"`
		Size       string `json:"Size"`
	}

	rows, err := shared.DecodeJSONLines[imageRow]("image", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	images := make([]types.Image, 0, len(rows))
	for _, row := range rows {
		images = append(images, types.Image{
			ID:         row.ID,
			Repository: row.Repository,
			Tag:        row.Tag,
			Size:       row.Size,
		})
	}

	return images, ""
}

func (s *Service) networks() ([]types.Network, string) {
	type networkRow struct {
		ID     string `json:"ID"`
		Name   string `json:"Name"`
		Driver string `json:"Driver"`
		Scope  string `json:"Scope"`
	}

	rows, err := shared.DecodeJSONLines[networkRow]("network", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	networks := make([]types.Network, 0, len(rows))
	for _, row := range rows {
		networks = append(networks, types.Network{
			ID:     row.ID,
			Name:   row.Name,
			Driver: row.Driver,
			Scope:  row.Scope,
		})
	}

	return networks, ""
}

func (s *Service) projects() ([]types.Project, string) {
	stdout, stderr, err := shared.RunDocker("compose", "ls", "--format", "json")
	if err != nil {
		return nil, shared.FormatCommandError("docker compose ls", stderr, err)
	}

	var projects []types.Project
	if parseErr := json.Unmarshal([]byte(stdout), &projects); parseErr == nil {
		return projects, ""
	}

	rows, parseErr := shared.DecodeJSONLinesFromOutput[types.Project](stdout)
	if parseErr != "" {
		return nil, fmt.Sprintf("parse docker compose ls output: %s", parseErr)
	}

	return rows, ""
}
