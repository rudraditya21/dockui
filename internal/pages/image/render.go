package image

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker/image"
	"github.com/rudraditya21/dockui/internal/types"
)

func Render(width, height int, snapshot types.Snapshot, state State) string {
	images := FilteredImages(snapshot.Images, state)
	innerWidth := components.MaxInt(24, width-4)
	markedCount := len(state.Marked)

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
		if state.PendingPrune {
			b.WriteString("\n\n")
			b.WriteString(components.ConfirmationPrompt(
				innerWidth,
				"prune dangling images",
				[]string{"dangling images in this Docker context"},
				"Deletes untagged images; containers and volumes are unchanged.",
			))
		} else if state.PendingPruneUnused {
			b.WriteString("\n\n")
			b.WriteString(components.ConfirmationPrompt(
				innerWidth,
				"prune unused images",
				[]string{"all images not used by a container in this Docker context"},
				"Removes daemon-wide unused images; future deployments may need to pull or rebuild them.",
			))
		}
		return renderWithImageError(b.String(), innerWidth, height, state.LastError, firstError(snapshot.Errors.Images, snapshot.Errors.General))
	}

	selectedIndex := state.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(images) {
		selectedIndex = len(images) - 1
	}

	selected := images[selectedIndex]
	if state.InspectOpen {
		return renderWithImageError(RenderInspect(width, height, selected, state), innerWidth, height, state.LastError, firstError(snapshot.Errors.Images, snapshot.Errors.General))
	}
	if state.HistoryOpen {
		return renderWithImageError(RenderHistory(width, height, selected, state), innerWidth, height, state.LastError, firstError(snapshot.Errors.Images, snapshot.Errors.General))
	}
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
			"Showing %d-%d of %d | Selected: %s | Marked: %d",
			listStart+1,
			listEnd,
			len(images),
			imageLabel(selected),
			markedCount,
		),
		innerWidth,
	))
	b.WriteString("\n\n")

	switch {
	case state.PendingBulkRemove:
		targets := make([]string, 0, markedCount)
		for _, item := range snapshot.Images {
			if state.Marked[item.ID] {
				targets = append(targets, imageLabel(item))
			}
		}
		b.WriteString(components.ConfirmationPrompt(
			innerWidth,
			fmt.Sprintf("remove %d marked images", len(targets)),
			targets,
			"Removes these image references; containers already using them keep their existing layers.",
		))
	case state.PendingRemove:
		b.WriteString(components.ConfirmationPrompt(
			innerWidth,
			"remove image",
			[]string{imageLabel(selected)},
			"Removes this image; containers already using it keep their existing layers.",
		))
	case state.PendingPrune:
		b.WriteString(components.ConfirmationPrompt(
			innerWidth,
			"prune dangling images",
			[]string{"dangling images in this Docker context"},
			"Deletes untagged images; containers and volumes are unchanged.",
		))
	case state.PendingPruneUnused:
		b.WriteString(components.ConfirmationPrompt(
			innerWidth,
			"prune unused images",
			[]string{"all images not used by a container in this Docker context"},
			"Removes daemon-wide unused images; future deployments may need to pull or rebuild them.",
		))
	}
	if state.PendingBulkRemove || state.PendingRemove || state.PendingPrune || state.PendingPruneUnused {
		b.WriteString("\n\n")
	}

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
		pointer := rowMarker(i == selectedIndex, state.Marked[image.ID])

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

	if state.Prompt.Active {
		b.WriteString("\n")
		b.WriteString(components.ClipLine(promptLabel(state.Prompt)+" "+state.Prompt.Value, innerWidth))
		b.WriteString("\n")
	}

	return renderWithImageError(b.String(), innerWidth, height, state.LastError, firstError(snapshot.Errors.Images, snapshot.Errors.General))
}

func shortID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}

func imageLabel(image types.Image) string {
	repository := strings.TrimSpace(image.Repository)
	tag := strings.TrimSpace(image.Tag)
	switch {
	case repository == "":
		return shortID(image.ID)
	case tag == "":
		return repository
	default:
		return repository + ":" + tag
	}
}

func renderWithImageError(top string, innerWidth, height int, actionError, pageError string) string {
	bottom := components.RenderBottomErrorArea(innerWidth, height, "Image Error", actionError, pageError)
	if bottom == "" {
		return components.TrimBlock(top, height)
	}

	topBlock := components.TrimBlock(top, components.MaxInt(1, (height*3)/4))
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

func promptLabel(prompt PromptState) string {
	switch prompt.Action {
	case image.TagImageAction:
		return "Tag image as:"
	default:
		return "Input:"
	}
}
