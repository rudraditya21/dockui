package volume

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderInspect(width, height int, selected docker.Volume, state State) string {
	sections := InspectSections(state.Details)
	lines := components.FlattenDetailSections(sections, state.InspectSection, state.InspectCollapsed)
	start, end := components.DetailWindow(len(lines), state.InspectScroll, components.MaxInt(6, height-8))
	meta := volumeDetailsMeta(selected, sections, state.InspectSection, start, end, len(lines))
	return components.RenderDetailLines("Volume Details", meta, width, height, state.InspectScroll, lines)
}

func volumeDetailsMeta(selected docker.Volume, sections []components.DetailSection, section, start, end, total int) string {
	rangeText := "no details"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}

	return fmt.Sprintf(
		"%s | driver=%s | section=%s | [j/k] section [enter] toggle [w/s] scroll [i] reload [esc] close | %s",
		selected.Name,
		selected.Driver,
		components.SelectedDetailSectionTitle(sections, section),
		rangeText,
	)
}

func InspectSections(details docker.VolumeDetails) []components.DetailSection {
	return []components.DetailSection{
		{
			Key:   "overview",
			Title: "Overview",
			Lines: []string{
				"Name: " + fallbackDetail(details.Name),
				"Driver: " + fallbackDetail(details.Driver),
				"Scope: " + fallbackDetail(details.Scope),
				"Created: " + fallbackDetail(details.CreatedAt),
				"Mountpoint: " + fallbackDetail(details.Mountpoint),
				"Size: " + fallbackDetail(details.Size),
				"Usage Source: " + fallbackDetail(details.UsageSource),
			},
		},
		section("attached", "Attached Containers", details.AttachedContainers),
		section("labels", "Labels", details.Labels),
		section("options", "Options", details.Options),
	}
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
