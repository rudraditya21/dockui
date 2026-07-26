package settings

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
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

func renderRuntime(system docker.System, width int) string {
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

func renderFeatures(system docker.System, width int) string {
	var b strings.Builder

	b.WriteString("Features\n")
	b.WriteString(strings.Repeat("-", components.MinInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Buildx          : %s\n", featureStatusLabel(system.Buildx)))
	b.WriteString(fmt.Sprintf("Compose         : %s\n", featureStatusLabel(system.Compose)))
	b.WriteString(fmt.Sprintf("Experimental    : %s\n", boolStatusLabel(system.Experimental, "enabled", "disabled")))

	return components.TrimBlock(b.String(), 5)
}

func renderDiskUsage(rows []docker.DiskUsage, width int) string {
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
