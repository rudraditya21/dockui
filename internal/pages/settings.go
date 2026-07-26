package pages

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Settings struct{}

func (Settings) Render(width, height int, snapshot docker.Snapshot, state State) string {
	if !state.System.DockerLoaded {
		return renderStatePage(
			"System",
			"Connecting to Docker",
			"Waiting for Docker daemon details, disk usage, and feature availability.",
			width,
		)
	}

	innerWidth := maxInt(24, width-4)
	systemError := firstError(snapshot.Errors.System, snapshot.Errors.General)

	var b strings.Builder
	b.WriteString(section("System", innerWidth))
	b.WriteString(systemOverview(snapshot, innerWidth))
	b.WriteString("\n\n")
	b.WriteString(systemRuntime(snapshot.System, innerWidth))
	b.WriteString("\n\n")
	b.WriteString(systemFeatures(snapshot.System, innerWidth))

	if len(snapshot.System.DiskUsage) > 0 {
		b.WriteString("\n\n")
		b.WriteString(systemDiskUsage(snapshot.System.DiskUsage, innerWidth))
	}

	if len(snapshot.System.Warnings) > 0 {
		b.WriteString("\n\n")
		b.WriteString(systemWarnings(snapshot.System.Warnings, innerWidth))
	}

	topBlock := trimBlock(b.String(), maxInt(1, (height*3)/4))
	bottom := renderBottomErrorArea(innerWidth, height, "System Error", systemError, snapshot.Errors.General)
	if bottom == "" {
		return trimBlock(topBlock, height)
	}

	return trimBlock(topBlock+"\n"+bottom, height)
}

func systemOverview(snapshot docker.Snapshot, width int) string {
	var b strings.Builder

	b.WriteString("Overview\n")
	b.WriteString(strings.Repeat("-", minInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Engine          : %s\n", engineStatusLabel(snapshot.Info.Connected)))
	b.WriteString(fmt.Sprintf("Context         : %s\n", fallbackText(snapshot.Info.Context, "unknown")))
	b.WriteString(fmt.Sprintf("Client Version  : %s\n", fallbackText(snapshot.Info.ClientVersion, "unknown")))
	b.WriteString(fmt.Sprintf("Server Version  : %s\n", fallbackText(snapshot.Info.ServerVersion, "unavailable")))
	b.WriteString(fmt.Sprintf("Host Name       : %s\n", fallbackText(snapshot.System.Name, "unavailable")))
	b.WriteString(fmt.Sprintf("Containers      : %d total | %d running | %d paused | %d stopped\n",
		snapshot.System.Containers,
		snapshot.System.ContainersRunning,
		snapshot.System.ContainersPaused,
		snapshot.System.ContainersStopped,
	))
	b.WriteString(fmt.Sprintf("Images          : %d\n", snapshot.System.Images))

	return trimBlock(b.String(), 9)
}

func systemRuntime(system docker.System, width int) string {
	var b strings.Builder

	b.WriteString("Runtime\n")
	b.WriteString(strings.Repeat("-", minInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("OS              : %s\n", fallbackText(system.OperatingSystem, "unavailable")))
	b.WriteString(fmt.Sprintf("OS Version      : %s\n", fallbackText(system.OSVersion, "-")))
	b.WriteString(fmt.Sprintf("Kernel          : %s\n", fallbackText(system.KernelVersion, "-")))
	b.WriteString(fmt.Sprintf("Architecture    : %s\n", fallbackText(system.Architecture, "-")))
	b.WriteString(fmt.Sprintf("CPUs            : %s\n", systemCountValue(system.CPUs)))
	b.WriteString(fmt.Sprintf("Memory          : %s\n", systemMemoryValue(system.MemoryTotal)))
	b.WriteString(fmt.Sprintf("Storage Driver  : %s\n", fallbackText(system.Driver, "-")))
	b.WriteString(fmt.Sprintf("Root Dir        : %s\n", fallbackText(system.DockerRootDir, "-")))
	b.WriteString(fmt.Sprintf("Runtime         : %s\n", fallbackText(system.DefaultRuntime, "-")))
	b.WriteString(fmt.Sprintf("Cgroup Driver   : %s\n", fallbackText(system.CgroupDriver, "-")))
	b.WriteString(fmt.Sprintf("Log Driver      : %s\n", fallbackText(system.LoggingDriver, "-")))

	return trimBlock(b.String(), 12)
}

func systemFeatures(system docker.System, width int) string {
	var b strings.Builder

	b.WriteString("Features\n")
	b.WriteString(strings.Repeat("-", minInt(width, 18)))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf("Buildx          : %s\n", featureStatusLabel(system.Buildx)))
	b.WriteString(fmt.Sprintf("Compose         : %s\n", featureStatusLabel(system.Compose)))
	b.WriteString(fmt.Sprintf("Experimental    : %s\n", boolStatusLabel(system.Experimental, "enabled", "disabled")))

	return trimBlock(b.String(), 5)
}

func systemDiskUsage(rows []docker.DiskUsage, width int) string {
	var b strings.Builder

	b.WriteString("Disk Usage\n")
	b.WriteString(strings.Repeat("-", minInt(width, 18)))
	b.WriteString("\n")

	headers := []string{
		fit("TYPE", 16),
		fit("TOTAL", 8),
		fit("ACTIVE", 8),
		fit("SIZE", 14),
		fit("RECLAIMABLE", 18),
	}

	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		tableRows = append(tableRows, []string{
			fit(row.Type, 16),
			fit(row.TotalCount, 8),
			fit(row.Active, 8),
			fit(row.Size, 14),
			fit(row.Reclaimable, 18),
		})
	}

	writeTable(&b, width, headers, tableRows)
	return trimBlock(b.String(), len(rows)+4)
}

func systemWarnings(warnings []string, width int) string {
	var b strings.Builder

	b.WriteString("Engine Warnings\n")
	b.WriteString(strings.Repeat("-", minInt(width, 18)))
	b.WriteString("\n")

	warningStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F59E0B")).
		Bold(true)

	for _, warning := range warnings {
		b.WriteString(warningStyle.Render(clipLine("! "+warning, width)))
		b.WriteString("\n")
	}

	return trimBlock(b.String(), minInt(len(warnings)+2, 8))
}

func engineStatusLabel(connected bool) string {
	if connected {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#22C55E")).
			Bold(true).
			Render(" CONNECTED ")
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFF7ED")).
		Background(lipgloss.Color("#DC2626")).
		Bold(true).
		Render(" DISCONNECTED ")
}

func featureStatusLabel(feature docker.FeatureStatus) string {
	if feature.Available {
		version := fallbackText(feature.Version, "available")
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#86EFAC")).
			Bold(true).
			Render(" OK ") + " " + version
	}

	if strings.TrimSpace(feature.Error) != "" {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF7ED")).
			Background(lipgloss.Color("#B91C1C")).
			Bold(true).
			Render(" MISSING ") + " " + clipLine(singleLinePage(feature.Error), 36)
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#E2E8F0")).
		Background(lipgloss.Color("#475569")).
		Bold(true).
		Render(" UNKNOWN ")
}

func boolStatusLabel(value bool, yes, no string) string {
	if value {
		return yes
	}

	return no
}

func systemCountValue(value int) string {
	if value <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", value)
}

func systemMemoryValue(value int64) string {
	if value <= 0 {
		return "-"
	}

	return humanBytesPage(value)
}

func humanBytesPage(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%dB", size)
	}

	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f%ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

func singleLinePage(value string) string {
	for i, r := range value {
		if r == '\n' || r == '\r' {
			return value[:i]
		}
	}

	return value
}
