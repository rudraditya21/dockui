package settings

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/types"
)

func renderOverview(snapshot docker.Snapshot, width int) string {
	var b strings.Builder

	b.WriteString("Overview\n")
	b.WriteString(strings.Repeat("-", components.MinInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Engine          : %s\n", engineStatusLabel(snapshot.Info.Connected)))
	b.WriteString(fmt.Sprintf("Context         : %s\n", components.FallbackText(snapshot.Info.Context, "unknown")))
	b.WriteString(fmt.Sprintf("Client Version  : %s\n", components.FallbackText(snapshot.Info.ClientVersion, "unknown")))
	b.WriteString(fmt.Sprintf("Server Version  : %s\n", components.FallbackText(snapshot.Info.ServerVersion, "unavailable")))
	b.WriteString(fmt.Sprintf("Host Name       : %s\n", components.FallbackText(snapshot.System.Name, "unavailable")))
	b.WriteString(fmt.Sprintf("Containers      : %d total | %d running | %d paused | %d stopped\n",
		snapshot.System.Containers,
		snapshot.System.ContainersRunning,
		snapshot.System.ContainersPaused,
		snapshot.System.ContainersStopped,
	))
	b.WriteString(fmt.Sprintf("Images          : %d\n", snapshot.System.Images))

	return components.TrimBlock(b.String(), 9)
}

func renderRuntime(system types.System, width int) string {
	var b strings.Builder

	b.WriteString("Runtime\n")
	b.WriteString(strings.Repeat("-", components.MinInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("OS              : %s\n", components.FallbackText(system.OperatingSystem, "unavailable")))
	b.WriteString(fmt.Sprintf("OS Version      : %s\n", components.FallbackText(system.OSVersion, "-")))
	b.WriteString(fmt.Sprintf("Kernel          : %s\n", components.FallbackText(system.KernelVersion, "-")))
	b.WriteString(fmt.Sprintf("Architecture    : %s\n", components.FallbackText(system.Architecture, "-")))
	b.WriteString(fmt.Sprintf("CPUs            : %s\n", systemCountValue(system.CPUs)))
	b.WriteString(fmt.Sprintf("Memory          : %s\n", systemMemoryValue(system.MemoryTotal)))
	b.WriteString(fmt.Sprintf("Storage Driver  : %s\n", components.FallbackText(system.Driver, "-")))
	b.WriteString(fmt.Sprintf("Root Dir        : %s\n", components.FallbackText(system.DockerRootDir, "-")))
	b.WriteString(fmt.Sprintf("Runtime         : %s\n", components.FallbackText(system.DefaultRuntime, "-")))
	b.WriteString(fmt.Sprintf("Cgroup Driver   : %s\n", components.FallbackText(system.CgroupDriver, "-")))
	b.WriteString(fmt.Sprintf("Log Driver      : %s\n", components.FallbackText(system.LoggingDriver, "-")))

	return components.TrimBlock(b.String(), 12)
}

func renderFeatures(system types.System, width int) string {
	var b strings.Builder

	b.WriteString("Features\n")
	b.WriteString(strings.Repeat("-", components.MinInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Buildx          : %s\n", featureStatusLabel(system.Buildx)))
	b.WriteString(fmt.Sprintf("Compose         : %s\n", featureStatusLabel(system.Compose)))
	b.WriteString(fmt.Sprintf("Experimental    : %s\n", boolStatusLabel(system.Experimental, "enabled", "disabled")))

	return components.TrimBlock(b.String(), 5)
}

func renderCleanup(snapshot docker.Snapshot, state State, width int) string {
	var b strings.Builder

	items := CleanupItems(snapshot)
	selected := selectedCleanupItem(snapshot, state)

	b.WriteString("Cleanup\n")
	b.WriteString(strings.Repeat("-", components.MinInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Selected        : %s\n", selected.Title))
	b.WriteString(fmt.Sprintf("Description     : %s\n", selected.Description))
	b.WriteString("\n")

	headers := []string{
		components.Fit("", 2),
		components.Fit("TARGET", 20),
		components.Fit("WHAT IT DOES", 42),
		components.Fit("IMPACT", components.MaxInt(20, width-74)),
	}

	rows := make([][]string, 0, len(items))
	for i, item := range items {
		pointer := "  "
		if i == state.Selected {
			pointer = "> "
		}

		rows = append(rows, []string{
			components.Fit(pointer, 2),
			components.Fit(item.Title, 20),
			components.Fit(item.Description, 42),
			components.Fit(item.Impact, components.MaxInt(20, width-74)),
		})
	}

	components.WriteTable(&b, width, headers, rows)
	return strings.TrimRight(b.String(), "\n")
}

func renderDiskUsage(rows []types.DiskUsage, width int) string {
	var b strings.Builder

	b.WriteString("Disk Usage\n")
	b.WriteString(strings.Repeat("-", components.MinInt(width, 18)))
	b.WriteString("\n")

	headers := []string{
		components.Fit("TYPE", 16),
		components.Fit("TOTAL", 8),
		components.Fit("ACTIVE", 8),
		components.Fit("SIZE", 14),
		components.Fit("RECLAIMABLE", 18),
	}

	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		tableRows = append(tableRows, []string{
			components.Fit(row.Type, 16),
			components.Fit(row.TotalCount, 8),
			components.Fit(row.Active, 8),
			components.Fit(row.Size, 14),
			components.Fit(row.Reclaimable, 18),
		})
	}

	components.WriteTable(&b, width, headers, tableRows)
	return components.TrimBlock(b.String(), len(rows)+4)
}

func selectedCleanupItem(snapshot docker.Snapshot, state State) CleanupItem {
	items := CleanupItems(snapshot)
	if len(items) == 0 {
		return CleanupItem{}
	}

	selected := state.Selected
	if selected < 0 {
		selected = 0
	}
	if selected >= len(items) {
		selected = len(items) - 1
	}

	return items[selected]
}
