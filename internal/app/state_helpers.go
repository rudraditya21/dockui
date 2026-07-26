package app

import (
	"fmt"

	"github.com/rudraditya21/dockui/internal/docker"
)

func selectedContainerName(m Model) string {
	container := m.selectedContainer()
	if container == nil {
		return ""
	}

	return container.Name
}

func selectedVolumeName(m Model) string {
	volume := m.selectedVolume()
	if volume == nil {
		return ""
	}

	return volume.Name
}

func selectedImageName(m Model) string {
	image := m.selectedImage()
	if image == nil {
		return ""
	}

	if image.Repository == "" {
		return image.ID
	}
	if image.Tag == "" {
		return image.Repository
	}

	return image.Repository + ":" + image.Tag
}

func (m *Model) clearContainerLogs() {
	m.Pages.Containers.LogsOpen = false
	m.Pages.Containers.LogsOutput = ""
	m.Pages.Containers.LogsContainer = ""
	m.Pages.Containers.LogScroll = 0
}

func (m *Model) clearContainerFeedback() {
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.PendingBulkRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""
}

func (m *Model) clearImageFeedback() {
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.LastAction = ""
	m.Pages.Images.LastError = ""
}

func (m *Model) clearVolumeFeedback() {
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.PendingBulkRemove = false
	m.Pages.Volumes.LastAction = ""
	m.Pages.Volumes.LastError = ""
}

func singleLine(value string) string {
	value = fmt.Sprint(value)
	for i, r := range value {
		if r == '\n' || r == '\r' {
			return value[:i]
		}
	}

	return value
}

func (m *Model) setContainerActionError(message string) {
	m.Pages.Containers.LastError = message
	m.Pages.Containers.LastAction = ""
}

func (m *Model) setVolumeActionError(message string) {
	m.Pages.Volumes.LastError = message
	m.Pages.Volumes.LastAction = ""
}

func (m *Model) setImageActionError(message string) {
	m.Pages.Images.LastError = message
	m.Pages.Images.LastAction = ""
}

func (m *Model) applyContainerActionSuccess(msg docker.ContainerActionMsg) {
	m.Pages.Containers.LastError = ""
	m.Pages.Containers.PendingBulkRemove = false

	switch msg.Action {
	case docker.LogsContainerAction:
		m.Pages.Containers.LogsOpen = true
		m.Pages.Containers.LogsContainer = msg.Container
		m.Pages.Containers.LogsOutput = msg.Output
		m.Pages.Containers.LogScroll = 0
		m.Pages.Containers.LastAction = fmt.Sprintf("loaded logs for %s", msg.Container)
	default:
		m.clearContainerLogs()
		if len(msg.Targets) > 0 {
			m.Pages.Containers.Marked = nil
		}
		m.Pages.Containers.LastAction = actionSummary(msg.Output, fmt.Sprintf("%s %s", msg.Action, msg.Container))
	}
}

func (m *Model) applyImageActionSuccess(msg docker.ImageActionMsg) {
	m.Pages.Images.LastError = ""
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false

	if len(msg.Targets) > 0 || msg.Action == docker.PruneImageAction {
		m.Pages.Images.Marked = nil
	}

	m.Pages.Images.LastAction = actionSummary(msg.Output, fmt.Sprintf("%s %s", msg.Action, msg.Image))
}

func (m *Model) applyVolumeActionSuccess(msg docker.VolumeActionMsg) {
	m.Pages.Volumes.LastError = ""
	m.Pages.Volumes.PendingBulkRemove = false

	if len(msg.Targets) > 0 {
		m.Pages.Volumes.Marked = nil
	}

	m.Pages.Volumes.LastAction = actionSummary(msg.Output, string(msg.Action)+" "+msg.Volume)
}

func actionSummary(output, fallback string) string {
	if value := singleLine(output); value != "" {
		return value
	}

	return fallback
}
