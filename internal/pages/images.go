package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Images struct{}

func (Images) Render(width, height int, snapshot docker.Snapshot, state State) string {
	imageError := firstError(snapshot.Errors.Images, snapshot.Errors.General)
	if view, handled := collectionPageState("Images", "Images", width, state, snapshot, len(snapshot.Images), imageError); handled {
		return view
	}

	images := FilteredImages(snapshot.Images, state.Images)
	innerWidth := maxInt(24, width-4)

	var b strings.Builder
	b.WriteString(section("Images", innerWidth))
	b.WriteString(fmt.Sprintf("Total Images: %d | Visible: %d\n", len(snapshot.Images), len(images)))
	b.WriteString(clipLine(ImageFilterSummary(state.Images), innerWidth))
	b.WriteString("\n")
	if state.Images.Search.Active {
		b.WriteString(clipLine("Search: /"+state.Images.Search.Query, innerWidth))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	if len(images) == 0 {
		b.WriteString("No images match the current search.")
		return trimBlock(b.String(), height)
	}

	selectedIndex := state.Images.Selected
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
	sizeWidth := maxInt(10, innerWidth-repoWidth-tagWidth-idWidth-14)
	listRows := maxInt(4, (height*3)/4-8)
	if listRows > len(images) {
		listRows = len(images)
	}
	listStart, listEnd := containerWindow(len(images), selectedIndex, listRows)

	b.WriteString(clipLine(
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
		fit("", 2),
		fit("REPOSITORY", repoWidth),
		fit("TAG", tagWidth),
		fit("ID", idWidth),
		fit("SIZE", sizeWidth),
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
			fit(pointer, 2),
			fit(image.Repository, repoWidth),
			fit(image.Tag, tagWidth),
			fit(shortID(image.ID), idWidth),
			fit(image.Size, sizeWidth),
		})
	}

	writeTable(&b, innerWidth, headerCells, rows)

	if listEnd < len(images) {
		b.WriteString("... more below ...\n")
	}

	return trimBlock(b.String(), height)
}
