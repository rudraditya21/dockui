package image

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func Render(width, height int, snapshot docker.Snapshot, state State) string {
	images := FilteredImages(snapshot.Images, state)
	innerWidth := components.MaxInt(24, width-4)

	var b strings.Builder
	b.WriteString(components.Section("Images", innerWidth))
	b.WriteString(fmt.Sprintf("Total Images: %d | Visible: %d\n", len(snapshot.Images), len(images)))
	b.WriteString(components.ClipLine(FilterSummary(state), innerWidth))
	b.WriteString("\n")
	if state.Search.Active {
		b.WriteString(components.ClipLine("Search: /"+state.Search.Query, innerWidth))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	if len(images) == 0 {
		b.WriteString("No images match the current search.")
		return components.TrimBlock(b.String(), height)
	}

	selectedIndex := state.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(images) {
		selectedIndex = len(images) - 1
	}

	selected := images[selectedIndex]
	repoWidth := 28
	tagWidth := 18
	idWidth := 12
	sizeWidth := components.MaxInt(10, innerWidth-repoWidth-tagWidth-idWidth-14)
	listRows := components.MaxInt(4, (height*3)/4-8)
	if listRows > len(images) {
		listRows = len(images)
	}
	listStart, listEnd := components.Window(len(images), selectedIndex, listRows)

	b.WriteString(components.ClipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s:%s",
			listStart+1,
			listEnd,
			len(images),
			selected.Repository,
			selected.Tag,
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	headerCells := []string{
		components.Fit("", 2),
		components.Fit("REPOSITORY", repoWidth),
		components.Fit("TAG", tagWidth),
		components.Fit("ID", idWidth),
		components.Fit("SIZE", sizeWidth),
	}
	rows := make([][]string, 0, listEnd-listStart)
	if listStart > 0 {
		b.WriteString("... more above ...\n")
	}

	for i := listStart; i < listEnd; i++ {
		image := images[i]
		pointer := "  "
		if i == selectedIndex {
			pointer = "> "
		}

		rows = append(rows, []string{
			components.Fit(pointer, 2),
			components.Fit(image.Repository, repoWidth),
			components.Fit(image.Tag, tagWidth),
			components.Fit(shortID(image.ID), idWidth),
			components.Fit(image.Size, sizeWidth),
		})
	}

	components.WriteTable(&b, innerWidth, headerCells, rows)

	if listEnd < len(images) {
		b.WriteString("... more below ...\n")
	}

	return components.TrimBlock(b.String(), height)
}

func shortID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}
