package network

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderInspect(width, height int, selected docker.Network, state State) string {
	lines := networkDetailLines(state.Details)
	innerWidth := components.MaxInt(12, width-4)
	visible := components.MaxInt(6, height-8)
	start, end := detailWindow(len(lines), state.InspectScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Network Details"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", components.MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(truncateLine(networkDetailsMeta(selected, start, end, len(lines)), innerWidth)))
	content.WriteString("\n\n")

	if start > 0 {
		content.WriteString(hintStyle.Render("... more above ..."))
		content.WriteString("\n")
	}
	for _, line := range lines[start:end] {
		content.WriteString(truncateLine(line, innerWidth))
		content.WriteString("\n")
	}
	if end < len(lines) {
		content.WriteString(hintStyle.Render("... more below ..."))
		content.WriteString("\n")
	}

	return components.TrimBlock(content.String(), height)
}

func networkDetailsMeta(selected docker.Network, start, end, total int) string {
	rangeText := "no details"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}
	return fmt.Sprintf("%s | driver=%s | [w] up [s] down [i] reload [esc] close | %s", selected.Name, selected.Driver, rangeText)
}

func networkDetailLines(details docker.NetworkDetails) []string {
	lines := []string{
		"Overview",
		"--------",
		"Name: " + fallbackDetail(details.Name),
		"ID: " + fallbackDetail(details.ID),
		"Driver: " + fallbackDetail(details.Driver),
		"Scope: " + fallbackDetail(details.Scope),
		"Created: " + fallbackDetail(details.CreatedAt),
		"Internal: " + boolLabel(details.Internal),
		"Attachable: " + boolLabel(details.Attachable),
		"Ingress: " + boolLabel(details.Ingress),
		"IPv6 Enabled: " + boolLabel(details.EnableIPv6),
		"",
	}

	lines = appendSection(lines, "Subnets", details.Subnets)
	lines = appendSection(lines, "Gateways", details.Gateways)
	lines = appendSection(lines, "Connected Containers", details.Containers)
	lines = appendSection(lines, "Labels", details.Labels)
	lines = appendSection(lines, "Options", details.Options)
	lines = appendSection(lines, "Peers", details.Peers)
	return lines
}

func appendSection(lines []string, title string, values []string) []string {
	lines = append(lines, title)
	lines = append(lines, strings.Repeat("-", len(title)))
	if len(values) == 0 {
		lines = append(lines, "-")
		lines = append(lines, "")
		return lines
	}
	lines = append(lines, values...)
	lines = append(lines, "")
	return lines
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

func detailWindow(total, offset, visible int) (int, int) {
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
