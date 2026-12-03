package settings

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/types"
)

func Render(width, height int, snapshot types.Snapshot, state State) string {
	if !state.DockerLoaded {
		return components.RenderStatePage(
			"System",
			"Connecting to Docker",
			"Waiting for Docker daemon details, disk usage, and feature availability.",
			width,
		)
	}

	innerWidth := components.MaxInt(24, width-4)
	systemError := firstError(snapshot.Errors.System, snapshot.Errors.General)
	if state.PendingAction != "" {
		if item, ok := findCleanupItem(snapshot, state.PendingAction); ok {
			return renderCleanupConfirmation(innerWidth, height, item, state.LastError, systemError)
		}
	}

	var b strings.Builder
	b.WriteString(components.Section("System", innerWidth))
	b.WriteString(renderOverview(snapshot, innerWidth))
	b.WriteString("\n\n")
	b.WriteString(renderRuntime(snapshot.System, innerWidth))
	b.WriteString("\n\n")
	b.WriteString(renderFeatures(snapshot.System, innerWidth))
	b.WriteString("\n\n")
	b.WriteString(renderCleanup(snapshot, state, innerWidth))

	if len(snapshot.System.DiskUsage) > 0 {
		b.WriteString("\n\n")
		b.WriteString(renderDiskUsage(snapshot.System.DiskUsage, innerWidth))
	}

	if len(snapshot.System.Warnings) > 0 {
		b.WriteString("\n\n")
		b.WriteString(renderWarnings(snapshot.System.Warnings, innerWidth))
	}

	topBlock := components.TrimBlock(b.String(), components.MaxInt(1, (height*3)/4))
	bottom := components.RenderBottomErrorArea(innerWidth, height, "System Error", state.LastError, systemError)
	if bottom == "" {
		return components.TrimBlock(topBlock, height)
	}

	return components.TrimBlock(topBlock+"\n"+bottom, height)
}

func renderCleanupConfirmation(width, height int, item CleanupItem, actionError, pageError string) string {
	impact := item.Description
	if item.Impact != "" {
		impact += " Likely impact: " + item.Impact + "."
	}

	var b strings.Builder
	b.WriteString(components.Section("System Cleanup", width))
	b.WriteString(components.ConfirmationPrompt(
		width,
		"run cleanup for "+item.Title,
		[]string{item.Title},
		impact,
	))

	topBlock := components.TrimBlock(b.String(), components.MaxInt(1, (height*3)/4))
	bottom := components.RenderBottomErrorArea(width, height, "System Error", actionError, pageError)
	if bottom == "" {
		return components.TrimBlock(topBlock, height)
	}
	return components.TrimBlock(topBlock+"\n"+bottom, height)
}

func firstError(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}

	return strings.TrimSpace(fallback)
}
