package container

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func Render(width, height int, snapshot docker.Snapshot, state State) string {
	containers := FilteredContainers(snapshot.Containers, state)
	markedCount := len(state.Marked)

	var b strings.Builder

	selectedIndex := state.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(containers) {
		selectedIndex = len(containers) - 1
	}

	if len(containers) == 0 {
		b.WriteString(components.Section("Containers", components.MaxInt(24, width-4)))
		b.WriteString(fmt.Sprintf("Total Containers: %d\n", len(snapshot.Containers)))
		b.WriteString(fmt.Sprintf("Visible: %d\n", len(containers)))
		b.WriteString(FilterSummary(state))
		b.WriteString("\n\n")
		if state.Search.Active {
			b.WriteString("Search: /" + state.Search.Query + "\n\n")
		}
		b.WriteString("No containers match the current search or status filter.")
		return components.TrimBlock(b.String(), height)
	}

	selected := containers[selectedIndex]
	if state.ExecOpen {
		return RenderExec(width, height, selected, state)
	}
	if state.DetailsOpen {
		return RenderDetails(width, height, selected, state)
	}
	if state.LogsOpen {
		return RenderLogs(width, height, selected, state)
	}

	innerWidth := components.MaxInt(24, width-4)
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
	statusWidth := components.MaxInt(12, width-nameWidth-imageWidth-idWidth-pidWidth-networksWidth-cpuWidth-memWidth-memPctWidth-diskIOWidth-netIOWidth-stateWidth-39)
	listRows := ListRows(height, len(containers))
	listStart, listEnd := components.Window(len(containers), selectedIndex, listRows)

	b.WriteString(components.Section("Containers", innerWidth))
	b.WriteString(fmt.Sprintf("Total Containers: %d | Visible: %d\n", len(snapshot.Containers), len(containers)))
	b.WriteString(components.ClipLine(FilterSummary(state), innerWidth))
	b.WriteString("\n")
	if state.Search.Active {
		b.WriteString(components.ClipLine("Search: /"+state.Search.Query, innerWidth))
		b.WriteString("\n")
	}
	if state.ExecPrompt.Active {
		b.WriteString(components.ClipLine("Exec: "+state.ExecPrompt.Value, innerWidth))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(components.ClipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s | Marked: %d | Sort: %s",
			listStart+1,
			listEnd,
			len(containers),
			selected.Name,
			markedCount,
			SortLabel(state.SortMode),
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	headerCells := []string{
		components.Fit("", 2),
		components.Fit("NAME", nameWidth),
		components.Fit("IMAGE", imageWidth),
		components.Fit("ID", idWidth),
		components.Fit("PORTS", portsWidth),
		components.Fit("PID", pidWidth),
		components.Fit("NETWORKS", networksWidth),
		components.Fit("CPU(%)", cpuWidth),
		components.Fit("MEMORY", memWidth),
		components.Fit("MEM(%)", memPctWidth),
		components.Fit("DISK I/O", diskIOWidth),
		components.Fit("NET I/O", netIOWidth),
		components.Fit("STATE", stateWidth),
		components.Fit("STATUS", statusWidth),
	}
	headerLine := strings.Join(headerCells, " | ")
	b.WriteString(components.ClipLine(headerLine, innerWidth))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("-", components.MinInt(innerWidth, len([]rune(headerLine)))))
	b.WriteString("\n")

	if listStart > 0 {
		b.WriteString(components.ClipLine("... more above ...", innerWidth))
		b.WriteString("\n")
	}

	for i := listStart; i < listEnd; i++ {
		item := containers[i]
		stateLabel := StateLabel(item)
		status := item.Status
		if status == "" {
			status = item.State
		}

		pointer := "  "
		pointer = rowMarker(i == selectedIndex, state.Marked[item.Name])

		rowCells := []string{
			components.Fit(pointer, 2),
			components.Fit(item.Name, nameWidth),
			components.Fit(item.Image, imageWidth),
			components.Fit(ShortID(item.ID), idWidth),
			components.Fit(components.FallbackText(item.Ports, "-"), portsWidth),
			components.Fit(FormatPID(item.PID), pidWidth),
			components.Fit(components.FallbackText(item.Networks, "-"), networksWidth),
			components.Fit(components.FallbackText(item.CPU, "-"), cpuWidth),
			components.Fit(components.FallbackText(item.Memory, "-"), memWidth),
			components.Fit(components.FallbackText(item.MemoryPercent, "-"), memPctWidth),
			components.Fit(components.FallbackText(item.DiskIO, "-"), diskIOWidth),
			components.Fit(components.FallbackText(item.NetworkIO, "-"), netIOWidth),
			StateBadge(stateLabel, stateWidth),
			components.Fit(status, statusWidth),
		}
		b.WriteString(components.ClipLine(strings.Join(rowCells, " | "), innerWidth))
		b.WriteString("\n")
	}

	if listEnd < len(containers) {
		b.WriteString(components.ClipLine("... more below ...", innerWidth))
		b.WriteString("\n")
	}

	if state.PendingBulkRemove {
		b.WriteString("\n")
		b.WriteString(components.ClipLine(fmt.Sprintf("Remove %d marked containers? Press y to confirm or esc to cancel.", markedCount), innerWidth))
		b.WriteString("\n")
	}

	if state.PendingRemove {
		b.WriteString("\n")
		b.WriteString(components.ClipLine(fmt.Sprintf("Remove %s? Press y to confirm or esc to cancel.", selected.Name), innerWidth))
		b.WriteString("\n")
	}
	if state.ExecPrompt.Active {
		b.WriteString("\n")
		b.WriteString(components.ClipLine("Enter a shell command to run inside the selected container.", innerWidth))
		b.WriteString("\n")
	}

	topBlock := components.TrimBlock(b.String(), components.MaxInt(1, (height*3)/4))
	bottom := RenderBottomArea(innerWidth, height, firstError(snapshot.Errors.Containers, snapshot.Errors.General), state.LastError)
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

func rowMarker(selected, marked bool) string {
	switch {
	case selected && marked:
		return ">*"
	case selected:
		return "> "
	case marked:
		return " *"
	default:
		return "  "
	}
}
