package app

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker/compose"
	"github.com/rudraditya21/dockui/internal/docker/container"
	"github.com/rudraditya21/dockui/internal/docker/image"
	"github.com/rudraditya21/dockui/internal/docker/network"
	"github.com/rudraditya21/dockui/internal/docker/volume"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
	"github.com/rudraditya21/dockui/internal/types"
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

func selectedNetworkName(m Model) string {
	network := m.selectedNetwork()
	if network == nil {
		return ""
	}

	return network.Name
}

func selectedProjectName(m Model) string {
	project := m.selectedProject()
	if project == nil {
		return ""
	}

	return project.Name
}

func (m *Model) clearContainerLogs() {
	m.Pages.Containers.LogsOpen = false
	m.Pages.Containers.LogsOutput = ""
	m.Pages.Containers.LogsContainer = ""
	m.Pages.Containers.LogScroll = 0
	m.Pages.Containers.LogFollow = false
	m.Pages.Containers.LogSearch = containerpage.SearchState{}
}

func (m *Model) clearContainerDetails() {
	m.Pages.Containers.DetailsOpen = false
	m.Pages.Containers.DetailsContainer = ""
	m.Pages.Containers.DetailsScroll = 0
	m.Pages.Containers.Details = types.ContainerDetails{}
}

func (m *Model) clearContainerExec() {
	m.Pages.Containers.ExecOpen = false
	m.Pages.Containers.ExecContainer = ""
	m.Pages.Containers.ExecCommand = ""
	m.Pages.Containers.ExecOutput = ""
	m.Pages.Containers.ExecScroll = 0
	m.Pages.Containers.ExecPrompt = containerpage.PromptState{}
}

func (m *Model) clearContainerFeedback() {
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.PendingBulkRemove = false
	m.Pages.Containers.ExecPrompt = containerpage.PromptState{}
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""
}

func (m *Model) clearImageFeedback() {
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.PendingPruneUnused = false
	m.Pages.Images.LastAction = ""
	m.Pages.Images.LastError = ""
}

func (m *Model) clearImageInspect() {
	m.Pages.Images.InspectOpen = false
	m.Pages.Images.InspectScroll = 0
	m.Pages.Images.InspectSection = 0
	m.Pages.Images.InspectCollapsed = nil
	m.Pages.Images.Inspect = types.ImageDetails{}
}

func (m *Model) clearImageHistory() {
	m.Pages.Images.HistoryOpen = false
	m.Pages.Images.HistoryScroll = 0
	m.Pages.Images.History = nil
}

func (m *Model) clearVolumeFeedback() {
	m.Pages.Volumes.PendingRemove = false
	m.Pages.Volumes.PendingBulkRemove = false
	m.Pages.Volumes.LastAction = ""
	m.Pages.Volumes.LastError = ""
}

func (m *Model) clearVolumeInspect() {
	m.Pages.Volumes.InspectOpen = false
	m.Pages.Volumes.InspectVolume = ""
	m.Pages.Volumes.InspectScroll = 0
	m.Pages.Volumes.InspectSection = 0
	m.Pages.Volumes.InspectCollapsed = nil
	m.Pages.Volumes.Details = types.VolumeDetails{}
}

func (m *Model) clearNetworkInspect() {
	m.Pages.Networks.InspectOpen = false
	m.Pages.Networks.InspectNetwork = ""
	m.Pages.Networks.InspectScroll = 0
	m.Pages.Networks.InspectSection = 0
	m.Pages.Networks.InspectCollapsed = nil
	m.Pages.Networks.Details = types.NetworkDetails{}
}

func (m *Model) clearNetworkFeedback() {
	m.Pages.Networks.PendingRemove = false
	m.Pages.Networks.LastAction = ""
	m.Pages.Networks.LastError = ""
}

func (m *Model) clearComposeLogs() {
	m.Pages.Compose.LogsOpen = false
	m.Pages.Compose.LogsProject = ""
	m.Pages.Compose.LogsOutput = ""
	m.Pages.Compose.LogScroll = 0
	m.Pages.Compose.LogTailLines = 0
}

func (m *Model) clearComposeDetails() {
	m.Pages.Compose.DetailsOpen = false
	m.Pages.Compose.DetailsProject = ""
	m.Pages.Compose.DetailsScroll = 0
	m.Pages.Compose.DetailsSection = 0
	m.Pages.Compose.DetailsCollapsed = nil
	m.Pages.Compose.Details = types.ComposeDetails{}
}

func (m *Model) clearComposeFeedback() {
	m.Pages.Compose.PendingDown = false
	m.Pages.Compose.LastAction = ""
	m.Pages.Compose.LastError = ""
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

func (m *Model) setNetworkActionError(message string) {
	m.Pages.Networks.LastError = message
	m.Pages.Networks.LastAction = ""
}

func (m *Model) setComposeActionError(message string) {
	m.Pages.Compose.LastError = message
	m.Pages.Compose.LastAction = ""
}

func (m *Model) applyContainerActionSuccess(msg container.ContainerActionMsg) {
	m.Pages.Containers.LastError = ""
	m.Pages.Containers.PendingBulkRemove = false

	switch msg.Action {
	case container.InspectContainerAction:
		m.clearContainerExec()
		m.clearContainerLogs()
		m.Pages.Containers.DetailsOpen = true
		m.Pages.Containers.DetailsContainer = msg.Container
		m.Pages.Containers.DetailsScroll = 0
		if msg.Details != nil {
			m.Pages.Containers.Details = *msg.Details
		}
		m.Pages.Containers.LastAction = fmt.Sprintf("loaded details for %s", msg.Container)
	case container.LogsContainerAction:
		m.clearContainerExec()
		m.clearContainerDetails()
		m.Pages.Containers.LogsOpen = true
		m.Pages.Containers.LogsContainer = msg.Container
		m.Pages.Containers.LogsOutput = msg.Output
		if msg.Logs.Tail > 0 {
			m.Pages.Containers.LogTailIndex = containerLogTailIndex(msg.Logs.Tail)
		}
		m.Pages.Containers.LogTimestamps = msg.Logs.Timestamps
		m.Pages.Containers.LastAction = fmt.Sprintf("loaded logs for %s", msg.Container)
	case container.ExecContainerAction:
		m.clearContainerDetails()
		m.clearContainerLogs()
		m.Pages.Containers.ExecOpen = true
		m.Pages.Containers.ExecContainer = msg.Container
		m.Pages.Containers.ExecCommand = msg.Command
		m.Pages.Containers.ExecOutput = msg.Output
		m.Pages.Containers.ExecScroll = 0
		m.Pages.Containers.LastAction = fmt.Sprintf("ran exec command in %s", msg.Container)
	default:
		m.clearContainerExec()
		m.clearContainerLogs()
		m.clearContainerDetails()
		if len(msg.Targets) > 0 {
			m.Pages.Containers.Marked = nil
		}
		m.Pages.Containers.LastAction = actionSummary(msg.Output, fmt.Sprintf("%s %s", msg.Action, msg.Container))
	}
}

func (m *Model) applyImageActionSuccess(msg image.ImageActionMsg) {
	m.Pages.Images.LastError = ""
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.PendingPruneUnused = false

	switch msg.Action {
	case image.InspectImageAction:
		m.clearImageHistory()
		m.Pages.Images.InspectOpen = true
		m.Pages.Images.InspectScroll = 0
		if msg.Details != nil {
			m.Pages.Images.Inspect = *msg.Details
		}
		m.Pages.Images.LastAction = actionSummary(msg.Output, fmt.Sprintf("inspect %s", msg.Image))
		return
	case image.HistoryImageAction:
		m.clearImageInspect()
		m.Pages.Images.HistoryOpen = true
		m.Pages.Images.HistoryScroll = 0
		m.Pages.Images.History = append([]types.ImageHistoryEntry(nil), msg.History...)
		m.Pages.Images.LastAction = actionSummary(msg.Output, fmt.Sprintf("history %s", msg.Image))
		return
	}

	m.clearImageInspect()
	m.clearImageHistory()

	if len(msg.Targets) > 0 || msg.Action == image.PruneImageAction || msg.Action == image.PruneUnusedImageAction {
		m.Pages.Images.Marked = nil
	}

	fallback := fmt.Sprintf("%s %s", msg.Action, msg.Image)
	if msg.Target != "" {
		fallback += " " + msg.Target
	}
	m.Pages.Images.LastAction = actionSummary(msg.Output, fallback)
}

func (m *Model) applyVolumeActionSuccess(msg volume.VolumeActionMsg) {
	m.Pages.Volumes.LastError = ""
	m.Pages.Volumes.PendingBulkRemove = false

	if msg.Action == volume.InspectVolumeAction {
		m.Pages.Volumes.InspectOpen = true
		m.Pages.Volumes.InspectVolume = msg.Volume
		m.Pages.Volumes.InspectScroll = 0
		if msg.Details != nil {
			m.Pages.Volumes.Details = *msg.Details
		}
		m.Pages.Volumes.LastAction = fmt.Sprintf("loaded details for %s", msg.Volume)
		return
	}

	m.clearVolumeInspect()
	if len(msg.Targets) > 0 {
		m.Pages.Volumes.Marked = nil
	}

	m.Pages.Volumes.LastAction = actionSummary(msg.Output, string(msg.Action)+" "+msg.Volume)
}

func (m *Model) applyNetworkActionSuccess(msg network.NetworkActionMsg) {
	m.Pages.Networks.LastError = ""

	if msg.Action == network.InspectNetworkAction {
		m.Pages.Networks.InspectOpen = true
		m.Pages.Networks.InspectNetwork = msg.Network
		m.Pages.Networks.InspectScroll = 0
		m.Pages.Networks.LastAction = fmt.Sprintf("loaded details for %s", msg.Network)
		if msg.Details != nil {
			m.Pages.Networks.Details = *msg.Details
		}
		return
	}

	m.clearNetworkInspect()
	fallback := string(msg.Action) + " " + msg.Network
	if msg.Target != "" {
		fallback += " " + msg.Target
	}
	m.Pages.Networks.LastAction = actionSummary(msg.Output, fallback)
}

func (m *Model) applyComposeActionSuccess(msg compose.ComposeActionMsg) {
	m.Pages.Compose.LastError = ""

	if msg.Action == compose.InspectComposeAction {
		m.clearComposeLogs()
		m.Pages.Compose.DetailsOpen = true
		m.Pages.Compose.DetailsProject = msg.Project.Name
		m.Pages.Compose.DetailsScroll = 0
		if msg.Details != nil {
			m.Pages.Compose.Details = *msg.Details
		}
		m.Pages.Compose.LastAction = fmt.Sprintf("loaded details for %s", msg.Project.Name)
		return
	}

	if msg.Action == compose.LogsComposeAction {
		m.clearComposeDetails()
		m.Pages.Compose.LogsOpen = true
		m.Pages.Compose.LogsProject = msg.Project.Name
		m.Pages.Compose.LogsOutput = msg.Output
		m.Pages.Compose.LogScroll = 0
		m.Pages.Compose.LogTailLines = msg.Logs.Tail
		m.Pages.Compose.LastAction = fmt.Sprintf("loaded logs for %s", msg.Project.Name)
		return
	}

	m.clearComposeLogs()
	m.clearComposeDetails()
	m.Pages.Compose.LastAction = actionSummary(msg.Output, string(msg.Action)+" "+msg.Project.Name)
}

func actionSummary(output, fallback string) string {
	if value := singleLine(output); value != "" {
		return value
	}

	return fallback
}

func (m *Model) applyLiveContainerStats(stats []types.ContainerLiveStats) {
	if len(m.Snapshot.Containers) == 0 {
		return
	}

	statsByID := make(map[string]types.ContainerLiveStats, len(stats))
	for _, stat := range stats {
		statsByID[stat.ID] = stat
	}

	for i := range m.Snapshot.Containers {
		container := &m.Snapshot.Containers[i]
		if stat, ok := statsByID[container.ID]; ok {
			container.CPU = stat.CPU
			container.Memory = stat.Memory
			container.MemoryPercent = stat.MemoryPercent
			container.DiskIO = stat.DiskIO
			container.NetworkIO = stat.NetworkIO
			continue
		}

		if strings.TrimSpace(container.State) != "running" {
			container.CPU = "-"
			container.Memory = "-"
			container.MemoryPercent = "-"
			container.DiskIO = "-"
			container.NetworkIO = "-"
		}
	}
}
