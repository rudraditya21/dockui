package image

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderInspect(width, height int, selected docker.Image, state State) string {
	sections := InspectSections(state.Inspect)
	lines := components.FlattenDetailSections(sections, state.InspectSection, state.InspectCollapsed)
	start, end := components.DetailWindow(len(lines), state.InspectScroll, components.MaxInt(6, height-8))
	meta := imageInspectMeta(selected, sections, state.InspectSection, start, end, len(lines))
	return components.RenderDetailLines("Image Inspect", meta, width, height, state.InspectScroll, lines)
}

func RenderHistory(width, height int, selected docker.Image, state State) string {
	lines := imageHistoryLines(state.History)
	innerWidth := components.MaxInt(12, width-4)
	visible := components.MaxInt(6, height-8)
	start, end := components.DetailWindow(len(lines), state.HistoryScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Image History"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", components.MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(truncateLine(imageHistoryMeta(selected, start, end, len(lines)), innerWidth)))
	content.WriteString("\n\n")

	if start > 0 {
		content.WriteString(hintStyle.Render("... older above ..."))
		content.WriteString("\n")
	}
	for _, line := range lines[start:end] {
		content.WriteString(truncateLine(line, innerWidth))
		content.WriteString("\n")
	}
	if end < len(lines) {
		content.WriteString(hintStyle.Render("... newer below ..."))
		content.WriteString("\n")
	}

	return components.TrimBlock(content.String(), height)
}

func imageInspectMeta(selected docker.Image, sections []components.DetailSection, section, start, end, total int) string {
	rangeText := "no details"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}
	return fmt.Sprintf(
		"%s | id=%s | section=%s | [j/k] section [enter] toggle [w/s] scroll [i] reload [esc] close | %s",
		imageLabel(selected),
		shortID(selected.ID),
		components.SelectedDetailSectionTitle(sections, section),
		rangeText,
	)
}

func imageHistoryMeta(selected docker.Image, start, end, total int) string {
	rangeText := "no history"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}
	return fmt.Sprintf("%s | id=%s | [w] up [s] down [h] reload [esc] close | %s", imageLabel(selected), shortID(selected.ID), rangeText)
}

func InspectSections(details docker.ImageDetails) []components.DetailSection {
	return []components.DetailSection{
		{
			Key:   "overview",
			Title: "Overview",
			Lines: []string{
				"ID: " + fallbackDetail(details.ID),
				"Created: " + fallbackDetail(details.CreatedAt),
				"Size: " + fallbackDetail(details.Size),
				"Virtual Size: " + fallbackDetail(details.VirtualSize),
				"Shared Size: " + fallbackDetail(details.SharedSize),
				"Unique Size: " + fallbackDetail(details.UniqueSize),
				"OS: " + fallbackDetail(details.OS),
				"Architecture: " + fallbackDetail(details.Architecture),
				"User: " + fallbackDetail(details.User),
				"Working Dir: " + fallbackDetail(details.WorkingDir),
				"Entrypoint: " + fallbackDetail(details.Entrypoint),
				"Command: " + fallbackDetail(details.Command),
			},
		},
		section("repo-tags", "Repo Tags", details.RepoTags),
		section("repo-digests", "Repo Digests", details.RepoDigests),
		section("exposed-ports", "Exposed Ports", details.ExposedPorts),
		section("environment", "Environment Variables", details.Env),
		section("labels", "Labels", details.Labels),
	}
}

func imageHistoryLines(history []docker.ImageHistoryEntry) []string {
	if len(history) == 0 {
		return []string{"No history entries available."}
	}

	lines := make([]string, 0, len(history)*5)
	for i, entry := range history {
		lines = append(lines, fmt.Sprintf("Layer %d", i+1))
		lines = append(lines, "-------")
		lines = append(lines, "ID: "+fallbackDetail(entry.ID))
		lines = append(lines, "Created: "+fallbackDetail(entry.CreatedSince))
		lines = append(lines, "Size: "+fallbackDetail(entry.Size))
		lines = append(lines, "Comment: "+fallbackDetail(entry.Comment))
		lines = append(lines, "Created By: "+fallbackDetail(entry.CreatedBy))
		lines = append(lines, "")
	}

	return lines
}

func section(key, title string, values []string) components.DetailSection {
	return components.DetailSection{
		Key:   key,
		Title: title,
		Lines: append([]string(nil), values...),
	}
}

func fallbackDetail(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}

	return value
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
