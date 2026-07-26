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

func shortID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}

func formatContainerPID(pid int) string {
	if pid <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", pid)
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

func renderContainerLogsView(width, height int, selected docker.Container, state State) string {
	logLines := []string{}
	if strings.TrimSpace(state.Containers.LogsOutput) != "" {
		logLines = strings.Split(strings.TrimRight(state.Containers.LogsOutput, "\n"), "\n")
	}

	innerWidth := maxInt(12, width-4)
	visible := maxInt(6, height-8)
	logStart, logEnd := logWindow(len(logLines), state.Containers.LogScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Container Logs"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", maxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(truncateLine(containerLogsMeta(selected, logStart, logEnd, len(logLines)), innerWidth)))
	content.WriteString("\n")
	content.WriteString("\n")

	if len(logLines) == 0 {
		content.WriteString("No log output.\n")
	} else {
		if logStart > 0 {
			content.WriteString(hintStyle.Render("... older above ..."))
			content.WriteString("\n")
		}
		for _, line := range logLines[logStart:logEnd] {
			content.WriteString(truncateLine(line, innerWidth))
			content.WriteString("\n")
		}
		if logEnd < len(logLines) {
			content.WriteString(hintStyle.Render("... newer below ..."))
			content.WriteString("\n")
		}
	}

	return trimBlock(content.String(), height)
}

func truncateLine(value string, width int) string {
	value = strings.TrimSpace(value)
	if width <= 0 {
		return ""
	}

	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width == 1 {
		return "…"
	}

	return string(runes[:width-1]) + "…"
}

func containerLogsMeta(selected docker.Container, logStart, logEnd, total int) string {
	rangeText := "no output"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", logStart+1, logEnd, total)
	}

	return fmt.Sprintf(
		"%s | id=%s | state=%s | image=%s | [w] up [s] down [l] reload [esc] close | %s",
		selected.Name,
		shortID(selected.ID),
		containerState(selected),
		selected.Image,
		rangeText,
	)
}

func renderContainerBottomArea(width, height int, containerError, actionError string) string {
	message := strings.TrimSpace(actionError)
	if message == "" {
		message = strings.TrimSpace(containerError)
	}
	if message == "" {
		return ""
	}

	availableLines := maxInt(3, height-(height*3)/4)
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Bold(true)
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FCA5A5"))

	lines := []string{
		errorStyle.Render("Container Error"),
		errorStyle.Render(strings.Repeat("-", minInt(width, 24))),
	}

	for _, line := range strings.Split(strings.TrimSpace(message), "\n") {
		lines = append(lines, textStyle.Render(clipLine(line, width)))
	}

	return trimBlock(strings.Join(lines, "\n"), availableLines)
}

func containerWindow(total, selected, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}

	if visible <= 0 || visible >= total {
		return 0, total
	}

	start := selected - visible/2
	if start < 0 {
		start = 0
	}

	end := start + visible
	if end > total {
		end = total
		start = end - visible
	}

	return start, end
}

func containerListRows(height, total int) int {
	rows := (height*3)/4 - 7
	if rows < 4 {
		rows = 4
	}
	if rows > total {
		rows = total
	}

	return rows
}
func logWindow(total, offset, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}

	if visible <= 0 || visible >= total {
		return 0, total
	}

	maxStart := total - visible
	start := offset
	if start > maxStart {
		start = maxStart
	}
	if start < 0 {
		start = 0
	}

	return start, start + visible
}
