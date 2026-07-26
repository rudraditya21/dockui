package volume

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func Render(width, height int, snapshot docker.Snapshot, state State, volumeError string) string {
	var b strings.Builder
	innerWidth := components.MaxInt(24, width-4)
	markedCount := len(state.Marked)
	volumes := FilteredVolumes(snapshot.Volumes, state)

	if len(snapshot.Volumes) == 0 {
		b.WriteString(components.Section("Volumes", innerWidth))
		b.WriteString("Total Volumes: 0\n\n")
		b.WriteString("No volumes found.")
		bottom := components.RenderBottomErrorArea(innerWidth, height, "Volume Error", state.LastError, volumeError)
		if bottom == "" {
			return components.TrimBlock(b.String(), height)
		}

		topBlock := components.TrimBlock(b.String(), components.MaxInt(1, (height*3)/4))
		return components.TrimBlock(topBlock+"\n"+bottom, height)
	}

	selectedIndex := state.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(volumes) {
		selectedIndex = len(volumes) - 1
	}

	b.WriteString(components.Section("Volumes", innerWidth))
	b.WriteString(fmt.Sprintf("Total Volumes: %d | Visible: %d\n", len(snapshot.Volumes), len(volumes)))
	b.WriteString(components.ClipLine(FilterSummary(state), innerWidth))
	b.WriteString("\n")
	if state.Search.Active {
		b.WriteString(components.ClipLine("Search: /"+state.Search.Query, innerWidth))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	if len(volumes) == 0 {
		b.WriteString("No volumes match the current search or scope filter.")
		bottom := components.RenderBottomErrorArea(innerWidth, height, "Volume Error", state.LastError, volumeError)
		if bottom == "" {
			return components.TrimBlock(b.String(), height)
		}

		topBlock := components.TrimBlock(b.String(), components.MaxInt(1, (height*3)/4))
		return components.TrimBlock(topBlock+"\n"+bottom, height)
	}

	nameWidth := 24
	driverWidth := 12
	scopeWidth := 8
	createdWidth := 16
	sizeWidth := 10
	usageWidth := 16
	attachedWidth := 20
	labelsWidth := 20
	mountWidth := components.MaxInt(12, innerWidth-nameWidth-driverWidth-scopeWidth-createdWidth-sizeWidth-usageWidth-attachedWidth-labelsWidth-31)
	listRows := components.MaxInt(4, height-9)
	if listRows > len(volumes) {
		listRows = len(volumes)
	}
	listStart, listEnd := components.Window(len(volumes), selectedIndex, listRows)
	selected := volumes[selectedIndex]
	if state.InspectOpen {
		return renderWithVolumeError(RenderInspect(width, height, selected, state), innerWidth, height, state.LastError, volumeError)
	}

	b.WriteString(components.ClipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s | Marked: %d",
			listStart+1,
			listEnd,
			len(volumes),
			selected.Name,
			markedCount,
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	headerCells := []string{
		components.Fit("", 2),
		components.Fit("NAME", nameWidth),
		components.Fit("DRIVER", driverWidth),
		components.Fit("SCOPE", scopeWidth),
		components.Fit("CREATED", createdWidth),
		components.Fit("MOUNTPOINT", mountWidth),
		components.Fit("ATTACHED", attachedWidth),
		components.Fit("LABELS", labelsWidth),
		components.Fit("USAGE SOURCE", usageWidth),
		components.Fit("SIZE", sizeWidth),
	}
	rows := make([][]string, 0, listEnd-listStart)
	if listStart > 0 {
		b.WriteString("... more above ...\n")
	}

	for i := listStart; i < listEnd; i++ {
		item := volumes[i]
		pointer := rowMarker(i == selectedIndex, state.Marked[item.Name])

		rows = append(rows, []string{
			components.Fit(pointer, 2),
			components.Fit(item.Name, nameWidth),
			components.Fit(item.Driver, driverWidth),
			components.Fit(item.Scope, scopeWidth),
			components.Fit(components.FallbackText(item.CreatedAt, "-"), createdWidth),
			components.Fit(components.FallbackText(item.Mountpoint, "-"), mountWidth),
			components.Fit(components.FallbackText(item.AttachedContainers, "-"), attachedWidth),
			components.Fit(components.FallbackText(item.Labels, "-"), labelsWidth),
			components.Fit(components.FallbackText(item.UsageSource, "-"), usageWidth),
			components.Fit(components.FallbackText(item.Size, "-"), sizeWidth),
		})
	}
	components.WriteTable(&b, innerWidth, headerCells, rows)

	if listEnd < len(volumes) {
		b.WriteString("... more below ...\n")
	}

	if state.PendingBulkRemove {
		b.WriteString("\n")
		b.WriteString(components.ClipLine(fmt.Sprintf("Delete %d marked volumes? Press y to confirm or esc to cancel.", markedCount), innerWidth))
		b.WriteString("\n")
	}

	if state.PendingRemove {
		b.WriteString("\n")
		b.WriteString(components.ClipLine(fmt.Sprintf("Delete %s? Press y to confirm or esc to cancel.", selected.Name), innerWidth))
		b.WriteString("\n")
	}

	bottom := components.RenderBottomErrorArea(innerWidth, height, "Volume Error", state.LastError, volumeError)
	if bottom == "" {
		return components.TrimBlock(b.String(), height)
	}

	topBlock := components.TrimBlock(b.String(), components.MaxInt(1, (height*3)/4))
	return components.TrimBlock(topBlock+"\n"+bottom, height)
}

func renderWithVolumeError(top string, innerWidth, height int, actionError, pageError string) string {
	bottom := components.RenderBottomErrorArea(innerWidth, height, "Volume Error", actionError, pageError)
	if bottom == "" {
		return components.TrimBlock(top, height)
	}

	topBlock := components.TrimBlock(top, components.MaxInt(1, (height*3)/4))
	return components.TrimBlock(topBlock+"\n"+bottom, height)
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
