package pages

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/rudraditya21/dockui/internal/docker"
)

type Containers struct{}

func (Containers) Render(width, height int, snapshot docker.Snapshot, state State) string {
	containerError := firstError(snapshot.Errors.Containers, snapshot.Errors.General)
	if err := containerError; err != "" && len(snapshot.Containers) == 0 {
		return pageError("Containers", err, width)
	}

	if len(snapshot.Containers) == 0 {
		return pageEmpty("Containers", "No containers found.", width)
	}

	var b strings.Builder

	selectedIndex := state.Containers.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(snapshot.Containers) {
		selectedIndex = len(snapshot.Containers) - 1
	}

	selected := snapshot.Containers[selectedIndex]
	if state.Containers.LogsOpen {
		return renderContainerLogsView(width, height, selected, state)
	}

	innerWidth := maxInt(24, width-4)
	nameWidth := 16
	imageWidth := 12
	idWidth := 12
	portsWidth := 14
	pidWidth := 6
	networksWidth := 10
	cpuWidth := 8
	memWidth := 12
	memPctWidth := 8
	diskIOWidth := 12
	netIOWidth := 12
	stateWidth := 8
	statusWidth := maxInt(12, width-nameWidth-imageWidth-idWidth-pidWidth-networksWidth-cpuWidth-memWidth-memPctWidth-diskIOWidth-netIOWidth-stateWidth-39)
	listRows := containerListRows(height, len(snapshot.Containers))
	listStart, listEnd := containerWindow(len(snapshot.Containers), selectedIndex, listRows)

	b.WriteString(section("Containers", innerWidth))
	b.WriteString(fmt.Sprintf("Total Containers: %d\n\n", len(snapshot.Containers)))
	b.WriteString(clipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s | Actions: [s] start [x] stop [r] restart [d] remove [l] logs",
			listStart+1,
			listEnd,
			len(snapshot.Containers),
			selected.Name,
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	headerCells := []string{
		fit("", 2),
		fit("NAME", nameWidth),
		fit("IMAGE", imageWidth),
		fit("ID", idWidth),
		fit("PORTS", portsWidth),
		fit("PID", pidWidth),
		fit("NETWORKS", networksWidth),
		fit("CPU(%)", cpuWidth),
		fit("MEMORY", memWidth),
		fit("MEM(%)", memPctWidth),
		fit("DISK I/O", diskIOWidth),
		fit("NET I/O", netIOWidth),
		fit("STATE", stateWidth),
		fit("STATUS", statusWidth),
	}
	headerLine := strings.Join(headerCells, " | ")
	b.WriteString(clipLine(headerLine, innerWidth))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("-", minInt(innerWidth, len([]rune(headerLine)))))
	b.WriteString("\n")

	if listStart > 0 {
		b.WriteString(clipLine("... more above ...", innerWidth))
		b.WriteString("\n")
	}

	for i := listStart; i < listEnd; i++ {
		container := snapshot.Containers[i]
		status := container.Status
		if status == "" {
			status = container.State
		}

		pointer := "  "
		if i == selectedIndex {
			pointer = "> "
		}

		rowCells := []string{
			fit(pointer, 2),
			fit(container.Name, nameWidth),
			fit(container.Image, imageWidth),
			fit(shortID(container.ID), idWidth),
			fit(fallbackText(container.Ports, "-"), portsWidth),
			fit(formatContainerPID(container.PID), pidWidth),
			fit(fallbackText(container.Networks, "-"), networksWidth),
			fit(fallbackText(container.CPU, "-"), cpuWidth),
			fit(fallbackText(container.Memory, "-"), memWidth),
			fit(fallbackText(container.MemoryPercent, "-"), memPctWidth),
			fit(fallbackText(container.DiskIO, "-"), diskIOWidth),
			fit(fallbackText(container.NetworkIO, "-"), netIOWidth),
			colorState(fit(containerState(container), stateWidth), containerState(container)),
			fit(status, statusWidth),
		}
		b.WriteString(clipLine(strings.Join(rowCells, " | "), innerWidth))
		b.WriteString("\n")
	}

	if listEnd < len(snapshot.Containers) {
		b.WriteString(clipLine("... more below ...", innerWidth))
		b.WriteString("\n")
	}

	if state.Containers.PendingRemove {
		b.WriteString("\n")
		b.WriteString(clipLine(fmt.Sprintf("Remove %s? Press y to confirm or esc to cancel.", selected.Name), innerWidth))
		b.WriteString("\n")
	}

	topBlock := trimBlock(b.String(), maxInt(1, (height*3)/4))
	bottom := renderContainerBottomArea(innerWidth, height, containerError, state.Containers.LastError)
	if bottom == "" {
		return trimBlock(topBlock, height)
	}

	return trimBlock(topBlock+"\n"+bottom, height)
}

func containerState(container docker.Container) string {
	if strings.TrimSpace(container.State) != "" {
		return container.State
	}

	status := strings.ToLower(container.Status)
	switch {
	case strings.Contains(status, "up"):
		return "running"
	case strings.Contains(status, "exited"):
		return "exited"
	case strings.Contains(status, "created"):
		return "created"
	case strings.Contains(status, "paused"):
		return "paused"
	case strings.Contains(status, "restarting"):
		return "restarting"
	default:
		return fallbackText(container.State, "unknown")
	}
}

func colorState(value, state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E")).Render(value)
	case "exited", "stopped", "dead":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Render(value)
	case "paused":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Render(value)
	case "restarting", "created":
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Render(value)
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1")).Render(value)
	}
}
