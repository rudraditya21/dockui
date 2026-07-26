package settings

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func Render(width, height int, snapshot docker.Snapshot, loaded bool) string {
	if !loaded {
		return components.RenderStatePage(
			"System",
			"Connecting to Docker",
			"Waiting for Docker daemon details, disk usage, and feature availability.",
			width,
		)
	}

	innerWidth := components.MaxInt(24, width-4)
	systemError := firstError(snapshot.Errors.System, snapshot.Errors.General)

	var b strings.Builder
	b.WriteString(components.Section("System", innerWidth))
	b.WriteString(renderOverview(snapshot, innerWidth))
	b.WriteString("\n\n")
	b.WriteString(renderRuntime(snapshot.System, innerWidth))
	b.WriteString("\n\n")
	b.WriteString(renderFeatures(snapshot.System, innerWidth))

	if len(snapshot.System.DiskUsage) > 0 {
		b.WriteString("\n\n")
		b.WriteString(renderDiskUsage(snapshot.System.DiskUsage, innerWidth))
	}

	if len(snapshot.System.Warnings) > 0 {
		b.WriteString("\n\n")
		b.WriteString(renderWarnings(snapshot.System.Warnings, innerWidth))
	}

	topBlock := components.TrimBlock(b.String(), components.MaxInt(1, (height*3)/4))
	bottom := components.RenderBottomErrorArea(innerWidth, height, "System Error", systemError, snapshot.Errors.General)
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
