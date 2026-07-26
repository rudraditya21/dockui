package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Volumes struct{}

func (Volumes) Render(width, height int, snapshot docker.Snapshot, state State) string {
	volumeError := firstError(snapshot.Errors.Volumes, snapshot.Errors.General)
	if view, handled := collectionPageState("Volumes", "Volumes", width, state, snapshot, len(snapshot.Volumes), volumeError); handled {
		return view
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
	sizeWidth := 10
	usageWidth := 16
	attachedWidth := 20
	labelsWidth := 20
	mountWidth := maxInt(12, innerWidth-nameWidth-driverWidth-scopeWidth-createdWidth-sizeWidth-usageWidth-attachedWidth-labelsWidth-31)
	listRows := maxInt(4, height-7)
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
		fit("MOUNTPOINT", mountWidth),
		fit("ATTACHED", attachedWidth),
		fit("LABELS", labelsWidth),
		fit("USAGE SOURCE", usageWidth),
		fit("SIZE", sizeWidth),
	}
	rows := make([][]string, 0, listEnd-listStart)
	if listStart > 0 {
		b.WriteString("... more above ...\n")
	}

	for i := listStart; i < listEnd; i++ {
		volume := snapshot.Volumes[i]
		pointer := "  "
		if i == selectedIndex {
			pointer = "> "
		}

		rows = append(rows, []string{
			fit(pointer, 2),
			fit(volume.Name, nameWidth),
			fit(volume.Driver, driverWidth),
			fit(volume.Scope, scopeWidth),
			fit(fallbackText(volume.CreatedAt, "-"), createdWidth),
			fit(fallbackText(volume.Mountpoint, "-"), mountWidth),
			fit(fallbackText(volume.AttachedContainers, "-"), attachedWidth),
			fit(fallbackText(volume.Labels, "-"), labelsWidth),
			fit(fallbackText(volume.UsageSource, "-"), usageWidth),
			fit(fallbackText(volume.Size, "-"), sizeWidth),
		})
	}
	writeTable(&b, innerWidth, headerCells, rows)

	if listEnd < len(snapshot.Volumes) {
		b.WriteString("... more below ...\n")
	}

	if state.Volumes.PendingRemove {
		b.WriteString("\n")
		b.WriteString(clipLine(fmt.Sprintf("Delete %s? Press y to confirm or esc to cancel.", selected.Name), innerWidth))
		b.WriteString("\n")
	}

	bottom := renderBottomErrorArea(innerWidth, height, "Volume Error", state.Volumes.LastError, volumeError)
	if bottom == "" {
		return trimBlock(b.String(), height)
	}

	topBlock := trimBlock(b.String(), maxInt(1, (height*3)/4))
	return trimBlock(topBlock+"\n"+bottom, height)
}
