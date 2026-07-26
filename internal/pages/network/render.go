package network

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func Render(width, height int, snapshot docker.Snapshot, state State, networkError string) string {
	if state.InspectOpen {
		return renderInspect(width, height, state, networkError)
	}

	var b strings.Builder
	innerWidth := components.MaxInt(24, width-4)
	networks := OrderedNetworks(snapshot.Networks)

	b.WriteString(components.Section("Networks", innerWidth))
	systemCount, userCount := counts(networks)
	b.WriteString(fmt.Sprintf("Total Networks: %d | System: %d | User: %d\n\n", len(networks), systemCount, userCount))

	if len(networks) == 0 {
		b.WriteString("No networks found. Press n to create a new network.\n")
		writePromptOrRemove(&b, innerWidth, state, "")
		return renderWithNetworkError(b.String(), innerWidth, height, state.LastError, networkError)
	}

	selectedIndex := state.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(networks) {
		selectedIndex = len(networks) - 1
	}

	selected := networks[selectedIndex]
	nameWidth := 24
	typeWidth := 10
	driverWidth := 18
	scopeWidth := components.MaxInt(8, innerWidth-nameWidth-typeWidth-driverWidth-15)
	listRows := components.MaxInt(4, (height*3)/4-10)
	if listRows > len(networks) {
		listRows = len(networks)
	}
	listStart, listEnd := components.Window(len(networks), selectedIndex, listRows)

	actions := "[n] create [i] inspect"
	if !IsSystemNetwork(selected) {
		actions += " [d] remove [c] connect [x] disconnect"
	}

	b.WriteString(components.ClipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s | Type: %s | Actions: %s",
			listStart+1,
			listEnd,
			len(networks),
			selected.Name,
			networkTypeLabel(selected),
			actions,
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	headers := []string{
		components.Fit("", 2),
		components.Fit("NAME", nameWidth),
		components.Fit("TYPE", typeWidth),
		components.Fit("DRIVER", driverWidth),
		components.Fit("SCOPE", scopeWidth),
	}
	rows := make([][]string, 0, listEnd-listStart)
	currentSection := ""

	if listStart > 0 {
		b.WriteString("... more above ...\n")
	}

	for i := listStart; i < listEnd; i++ {
		item := networks[i]
		section := sectionLabel(item)
		if section != currentSection {
			if len(rows) > 0 {
				components.WriteTable(&b, innerWidth, headers, rows)
				rows = rows[:0]
				b.WriteString("\n")
			}
			b.WriteString(components.ClipLine(section+":", innerWidth))
			b.WriteString("\n")
			currentSection = section
		}

		pointer := "  "
		if i == selectedIndex {
			pointer = "> "
		}

		rows = append(rows, []string{
			components.Fit(pointer, 2),
			components.Fit(components.FallbackText(item.Name, "-"), nameWidth),
			components.Fit(networkTypeLabel(item), typeWidth),
			components.Fit(components.FallbackText(item.Driver, "-"), driverWidth),
			components.Fit(components.FallbackText(item.Scope, "-"), scopeWidth),
		})
	}

	if len(rows) > 0 {
		components.WriteTable(&b, innerWidth, headers, rows)
	}

	if listEnd < len(networks) {
		b.WriteString("... more below ...\n")
	}

	writePromptOrRemove(&b, innerWidth, state, selected.Name)
	return renderWithNetworkError(b.String(), innerWidth, height, state.LastError, networkError)
}

func renderInspect(width, height int, state State, networkError string) string {
	var b strings.Builder
	innerWidth := components.MaxInt(24, width-4)

	lines := strings.Split(strings.TrimSpace(state.InspectOutput), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = []string{"No inspect output."}
	}

	visibleRows := components.MaxInt(4, height-7)
	start, end := scrollWindow(len(lines), state.InspectScroll, visibleRows)

	b.WriteString(components.Section("Network Inspect", innerWidth))
	b.WriteString(components.ClipLine(
		fmt.Sprintf(
			"Network: %s | Showing %d-%d of %d | [w/s] scroll [i] reload [esc] close",
			state.InspectNetwork,
			start+1,
			end,
			len(lines),
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	if start > 0 {
		b.WriteString("... more above ...\n")
	}

	for _, line := range lines[start:end] {
		b.WriteString(components.ClipLine(line, innerWidth))
		b.WriteString("\n")
	}

	if end < len(lines) {
		b.WriteString("... more below ...\n")
	}

	return renderWithNetworkError(b.String(), innerWidth, height, state.LastError, networkError)
}

func writePromptOrRemove(builder *strings.Builder, width int, state State, networkName string) {
	switch {
	case state.Prompt.Active:
		builder.WriteString("\n")
		builder.WriteString(components.ClipLine(promptLabel(state.Prompt.Action, networkName)+state.Prompt.Value, width))
		builder.WriteString("\n")
	case state.PendingRemove && networkName != "":
		builder.WriteString("\n")
		builder.WriteString(components.ClipLine(fmt.Sprintf("Remove %s? Press y to confirm or esc to cancel.", networkName), width))
		builder.WriteString("\n")
	}
}

func promptLabel(action docker.NetworkAction, networkName string) string {
	switch action {
	case docker.CreateNetworkAction:
		return "Create network name: "
	case docker.ConnectNetworkAction:
		return fmt.Sprintf("Connect container to %s: ", networkName)
	case docker.DisconnectNetworkAction:
		return fmt.Sprintf("Disconnect container from %s: ", networkName)
	default:
		return "Input: "
	}
}

func sectionLabel(network docker.Network) string {
	if IsSystemNetwork(network) {
		return "System Networks"
	}

	return "User Networks"
}

func networkTypeLabel(network docker.Network) string {
	if IsSystemNetwork(network) {
		return "SYSTEM"
	}

	return "USER"
}

func counts(networks []docker.Network) (int, int) {
	system := 0
	user := 0
	for _, network := range networks {
		if IsSystemNetwork(network) {
			system++
			continue
		}
		user++
	}

	return system, user
}

func renderWithNetworkError(top string, innerWidth, height int, actionError, pageError string) string {
	bottom := components.RenderBottomErrorArea(innerWidth, height, "Network Error", actionError, pageError)
	if bottom == "" {
		return components.TrimBlock(top, height)
	}

	topBlock := components.TrimBlock(top, components.MaxInt(1, (height*3)/4))
	return components.TrimBlock(topBlock+"\n"+bottom, height)
}

func scrollWindow(total, offset, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible <= 0 || visible >= total {
		return 0, total
	}
	if offset < 0 {
		offset = 0
	}
	maxStart := total - visible
	if offset > maxStart {
		offset = maxStart
	}

	return offset, offset + visible
}
