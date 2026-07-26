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

func (m *Model) clearContainerLogs() {
	m.Pages.Containers.LogsOpen = false
	m.Pages.Containers.LogsOutput = ""
	m.Pages.Containers.LogsContainer = ""
	m.Pages.Containers.LogScroll = 0
}

func (m *Model) clearContainerFeedback() {
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""
}

func (m *Model) clearVolumeFeedback() {
	m.Pages.Volumes.PendingRemove = false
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

func (m *Model) applyContainerActionSuccess(msg docker.ContainerActionMsg) {
	m.Pages.Containers.LastError = ""

	switch msg.Action {
	case docker.LogsContainerAction:
		m.Pages.Containers.LogsOpen = true
		m.Pages.Containers.LogsContainer = msg.Container
		m.Pages.Containers.LogsOutput = msg.Output
		m.Pages.Containers.LogScroll = 0
		m.Pages.Containers.LastAction = fmt.Sprintf("loaded logs for %s", msg.Container)
	default:
		m.clearContainerLogs()
		m.Pages.Containers.LastAction = fmt.Sprintf("%s %s", msg.Action, msg.Container)
	}
}
