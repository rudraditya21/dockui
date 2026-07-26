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
	if view, handled := collectionPageState("Containers", "Containers", width, state, snapshot, len(snapshot.Containers), containerError); handled {
		return view
	}

	containers := FilteredContainers(snapshot.Containers, state.Containers)

	var b strings.Builder

	selectedIndex := state.Containers.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(containers) {
		selectedIndex = len(containers) - 1
	}

	if len(containers) == 0 {
		b.WriteString(section("Containers", maxInt(24, width-4)))
		b.WriteString(fmt.Sprintf("Total Containers: %d\n", len(snapshot.Containers)))
		b.WriteString(fmt.Sprintf("Visible: %d\n", len(containers)))
		b.WriteString(ContainerFilterSummary(state.Containers))
		b.WriteString("\n\n")
		if state.Containers.Search.Active {
			b.WriteString("Search: /" + state.Containers.Search.Query + "\n\n")
		}
		b.WriteString("No containers match the current search or status filter.")
		return trimBlock(b.String(), height)
	}

	selected := containers[selectedIndex]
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
	stateWidth := 11
	statusWidth := maxInt(12, width-nameWidth-imageWidth-idWidth-pidWidth-networksWidth-cpuWidth-memWidth-memPctWidth-diskIOWidth-netIOWidth-stateWidth-39)
	listRows := containerListRows(height, len(containers))
	listStart, listEnd := containerWindow(len(containers), selectedIndex, listRows)

	b.WriteString(section("Containers", innerWidth))
	b.WriteString(fmt.Sprintf("Total Containers: %d | Visible: %d\n", len(snapshot.Containers), len(containers)))
	b.WriteString(clipLine(ContainerFilterSummary(state.Containers), innerWidth))
	b.WriteString("\n")
	if state.Containers.Search.Active {
		b.WriteString(clipLine("Search: /"+state.Containers.Search.Query, innerWidth))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(clipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s | Sort: %s | Actions: [s] start [x] stop [r] restart [d] remove [l] logs",
			listStart+1,
			listEnd,
			len(containers),
			selected.Name,
			ContainerSortLabel(state.Containers.SortMode),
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
		container := containers[i]
		stateLabel := containerStateLabel(container)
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
			renderStateBadge(stateLabel, stateWidth),
			fit(status, statusWidth),
		}
		b.WriteString(clipLine(strings.Join(rowCells, " | "), innerWidth))
		b.WriteString("\n")
	}

	if listEnd < len(containers) {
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

func containerStateLabel(container docker.Container) string {
	status := strings.ToLower(strings.TrimSpace(container.Status))
	state := strings.ToLower(strings.TrimSpace(container.State))

	switch {
	case strings.Contains(status, "unhealthy"):
		return "unhealthy"
	case strings.Contains(status, "healthy"):
		return "healthy"
	case state != "":
		return state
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
		return "unknown"
	}
}

func renderStateBadge(state string, width int) string {
	value := fit(strings.ToUpper(state), width)

	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#22C55E")).
			Bold(true).
			Render(value)
	case "healthy":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#86EFAC")).
			Bold(true).
			Render(value)
	case "unhealthy":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF7ED")).
			Background(lipgloss.Color("#DC2626")).
			Bold(true).
			Render(value)
	case "exited", "stopped", "dead":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF7ED")).
			Background(lipgloss.Color("#EF4444")).
			Bold(true).
			Render(value)
	case "paused":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#451A03")).
			Background(lipgloss.Color("#F59E0B")).
			Bold(true).
			Render(value)
	case "restarting", "created":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#082F49")).
			Background(lipgloss.Color("#38BDF8")).
			Bold(true).
			Render(value)
	default:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			Background(lipgloss.Color("#475569")).
			Bold(true).
			Render(value)
	}
}
