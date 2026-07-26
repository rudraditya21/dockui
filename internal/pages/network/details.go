package network

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderInspect(width, height int, selected docker.Network, state State) string {
	sections := InspectSections(state.Details)
	lines := components.FlattenDetailSections(sections, state.InspectSection, state.InspectCollapsed)
	start, end := components.DetailWindow(len(lines), state.InspectScroll, components.MaxInt(6, height-8))
	meta := networkDetailsMeta(selected, sections, state.InspectSection, start, end, len(lines))
	return components.RenderDetailLines("Network Details", meta, width, height, state.InspectScroll, lines)
}

func networkDetailsMeta(selected docker.Network, sections []components.DetailSection, section, start, end, total int) string {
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

func InspectSections(details docker.NetworkDetails) []components.DetailSection {
	return []components.DetailSection{
		{
			Key:   "overview",
			Title: "Overview",
			Lines: []string{
				"Name: " + fallbackDetail(details.Name),
				"ID: " + fallbackDetail(details.ID),
				"Driver: " + fallbackDetail(details.Driver),
				"Scope: " + fallbackDetail(details.Scope),
				"Created: " + fallbackDetail(details.CreatedAt),
				"Internal: " + boolLabel(details.Internal),
				"Attachable: " + boolLabel(details.Attachable),
				"Ingress: " + boolLabel(details.Ingress),
				"IPv6 Enabled: " + boolLabel(details.EnableIPv6),
			},
		},
		section("subnets", "Subnets", details.Subnets),
		section("gateways", "Gateways", details.Gateways),
		section("containers", "Connected Containers", details.Containers),
		section("labels", "Labels", details.Labels),
		section("options", "Options", details.Options),
		section("peers", "Peers", details.Peers),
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

func boolLabel(value bool) string {
	if value {
		return "yes"
	}
	return "no"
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
