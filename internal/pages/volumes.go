package pages

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/rudraditya21/dockui/internal/docker"
)

type Volumes struct{}

func (Volumes) Render(width, height int, snapshot docker.Snapshot, state State) string {
	volumeError := firstError(snapshot.Errors.Volumes, snapshot.Errors.General)
	if err := volumeError; err != "" && len(snapshot.Volumes) == 0 {
		return pageError("Volumes", err, width)
	}

	if len(snapshot.Volumes) == 0 {
		return pageEmpty("Volumes", "No volumes found.", width)
	}

	var b strings.Builder
	innerWidth := maxInt(24, width-4)
	selectedIndex := state.Volumes.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(snapshot.Volumes) {
		selectedIndex = len(snapshot.Volumes) - 1
	}

	nameWidth := 24
	driverWidth := 12
	scopeWidth := 8
	createdWidth := 16
	sizeWidth := maxInt(8, innerWidth-nameWidth-driverWidth-scopeWidth-createdWidth-17)
	listRows := maxInt(4, (height*3)/4-7)
	if listRows > len(snapshot.Volumes) {
		listRows = len(snapshot.Volumes)
	}
	listStart, listEnd := containerWindow(len(snapshot.Volumes), selectedIndex, listRows)
	selected := snapshot.Volumes[selectedIndex]

	b.WriteString(section("Volumes", innerWidth))
	b.WriteString(fmt.Sprintf("Total Volumes: %d\n\n", len(snapshot.Volumes)))
	b.WriteString(clipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s | Action: [d] delete",
			listStart+1,
			listEnd,
			len(snapshot.Volumes),
			selected.Name,
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	headerCells := []string{
		fit("", 2),
		fit("NAME", nameWidth),
		fit("DRIVER", driverWidth),
		fit("SCOPE", scopeWidth),
		fit("CREATED", createdWidth),
		fit("SIZE", sizeWidth),
	}
	headerLine := strings.Join(headerCells, " | ")
	b.WriteString(clipLine(headerLine, innerWidth))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("-", minInt(innerWidth, len([]rune(headerLine)))))
	b.WriteString("\n")

	if listStart > 0 {
		b.WriteString("... more above ...\n")
	}

	for i := listStart; i < listEnd; i++ {
		volume := snapshot.Volumes[i]
		pointer := "  "
		if i == selectedIndex {
			pointer = "> "
		}

		rowCells := []string{
			fit(pointer, 2),
			fit(volume.Name, nameWidth),
			fit(volume.Driver, driverWidth),
			fit(volume.Scope, scopeWidth),
			fit(fallbackText(volume.CreatedAt, "-"), createdWidth),
			fit(fallbackText(volume.Size, "-"), sizeWidth),
		}
		b.WriteString(clipLine(strings.Join(rowCells, " | "), innerWidth))
		b.WriteString("\n")
	}

	if listEnd < len(snapshot.Volumes) {
		b.WriteString("... more below ...\n")
	}

	if state.Volumes.PendingRemove {
		b.WriteString("\n")
		b.WriteString(clipLine(fmt.Sprintf("Delete %s? Press y to confirm or esc to cancel.", selected.Name), innerWidth))
		b.WriteString("\n")
	}

	topBlock := trimBlock(b.String(), maxInt(1, (height*3)/4))
	bottom := renderVolumeBottomArea(innerWidth, height, volumeError, state.Volumes.LastError)
	if bottom == "" {
		return trimBlock(topBlock, height)
	}

	return trimBlock(topBlock+"\n"+bottom, height)
}

func renderVolumeBottomArea(width, height int, volumeError, actionError string) string {
	message := strings.TrimSpace(actionError)
	if message == "" {
		message = strings.TrimSpace(volumeError)
	}
	if message == "" {
		return ""
	}

	availableLines := maxInt(3, height-(height*3)/4)
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Bold(true)
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FCA5A5"))

	lines := []string{
		errorStyle.Render("Volume Error"),
		errorStyle.Render(strings.Repeat("-", minInt(width, 24))),
	}

	for _, line := range strings.Split(strings.TrimSpace(message), "\n") {
		lines = append(lines, textStyle.Render(clipLine(line, width)))
	}

	return trimBlock(strings.Join(lines, "\n"), availableLines)
}
