package docker

import (
	tea "github.com/charmbracelet/bubbletea"
	composepkg "github.com/rudraditya21/dockui/internal/docker/compose"
	containerpkg "github.com/rudraditya21/dockui/internal/docker/container"
	imagepkg "github.com/rudraditya21/dockui/internal/docker/image"
	networkpkg "github.com/rudraditya21/dockui/internal/docker/network"
	volumepkg "github.com/rudraditya21/dockui/internal/docker/volume"
	"github.com/rudraditya21/dockui/internal/types"
)

type ImageAction = imagepkg.ImageAction
type Volume = types.Volume

const (
	RemoveImageAction      = imagepkg.RemoveImageAction
	PruneImageAction       = imagepkg.PruneImageAction
	PruneUnusedImageAction = imagepkg.PruneUnusedImageAction
	InspectImageAction     = imagepkg.InspectImageAction
	HistoryImageAction     = imagepkg.HistoryImageAction
	TagImageAction         = imagepkg.TagImageAction
)

func (s *Service) ContainerLiveStats() ([]types.ContainerLiveStats, string) {
	return s.containerService.ContainerLiveStats()
}

func (s *Service) RunContainerAction(container string, action containerpkg.ContainerAction) (string, string) {
	return s.containerService.RunContainerAction(container, action)
}

func (s *Service) RunContainerLogs(container string, options types.ContainerLogsOptions) (string, string) {
	return s.containerService.RunContainerLogs(container, options)
}

func (s *Service) RunContainerInspect(container string) (types.ContainerDetails, string) {
	return s.containerService.RunContainerInspect(container)
}

func (s *Service) RunContainerExec(containerName, command string) (string, string) {
	return s.containerService.RunContainerExec(containerName, command)
}

func (s *Service) RunBulkContainerAction(containers []string, action containerpkg.ContainerAction) (string, string) {
	return s.containerService.RunBulkContainerAction(containers, action)
}

func (s *Service) RunVolumeAction(volume string, action volumepkg.VolumeAction) (string, string) {
	return s.volumeService.RunVolumeAction(volume, action)
}

func (s *Service) RunBulkVolumeAction(volumes []string, action volumepkg.VolumeAction) (string, string) {
	return s.volumeService.RunBulkVolumeAction(volumes, action)
}

func (s *Service) RunVolumeInspect(volume string) (types.VolumeDetails, string) {
	return s.volumeService.RunVolumeInspect(volume)
}

func (s *Service) RunImageAction(imageID string, action imagepkg.ImageAction) (string, string) {
	return s.imageService.RunImageAction(imageID, action)
}

func (s *Service) RunImageActionWithTarget(imageID, target string, action imagepkg.ImageAction) (string, string) {
	return s.imageService.RunImageActionWithTarget(imageID, target, action)
}

func (s *Service) RunBulkImageAction(images []string, action imagepkg.ImageAction) (string, string) {
	return s.imageService.RunBulkImageAction(images, action)
}

func (s *Service) RunImageInspect(imageID string) (types.ImageDetails, string) {
	return s.imageService.RunImageInspect(imageID)
}

func (s *Service) RunImageHistory(imageID string) ([]types.ImageHistoryEntry, string) {
	return s.imageService.RunImageHistory(imageID)
}

func (s *Service) RunNetworkAction(networkName, target string, action networkpkg.NetworkAction) (string, string) {
	return s.networkService.RunNetworkAction(networkName, target, action)
}

func (s *Service) RunNetworkInspect(networkName string) (types.NetworkDetails, string) {
	return s.networkService.RunNetworkInspect(networkName)
}

func (s *Service) RunComposeAction(project types.Project, action composepkg.ComposeAction) (string, string) {
	return s.composeService.RunComposeAction(project, action)
}

func (s *Service) RunComposeLogs(project types.Project, options types.ComposeLogsOptions) (string, string) {
	return s.composeService.RunComposeLogs(project, options)
}

func (s *Service) RunComposeInspect(project types.Project) (types.ComposeDetails, string) {
	return s.composeService.RunComposeInspect(project)
}

func RunImageAction(service *Service, imageID string, action ImageAction) tea.Cmd {
	return imagepkg.RunImageAction(service, imageID, action)
}

func RunImageActionWithTarget(service *Service, imageID, target string, action ImageAction) tea.Cmd {
	return imagepkg.RunImageActionWithTarget(service, imageID, target, action)
}

func RunBulkImageAction(service *Service, images []string, action ImageAction) tea.Cmd {
	return imagepkg.RunBulkImageAction(service, images, action)
}

func RunImageInspect(service *Service, imageID string) tea.Cmd {
	return imagepkg.RunImageInspect(service, imageID)
}

func RunImageHistory(service *Service, imageID string) tea.Cmd {
	return imagepkg.RunImageHistory(service, imageID)
}
