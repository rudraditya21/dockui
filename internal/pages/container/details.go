package container

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderDetails(width, height int, selected docker.Container, state State) string {
	lines := detailLines(state.Details)
	innerWidth := components.MaxInt(12, width-4)
	visible := components.MaxInt(6, height-8)
	start, end := detailWindow(len(lines), state.DetailsScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Container Details"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", components.MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(truncateLine(detailsMeta(selected, start, end, len(lines)), innerWidth)))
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

func detailsMeta(selected docker.Container, start, end, total int) string {
	rangeText := "no details"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}

	return fmt.Sprintf(
		"%s | id=%s | state=%s | image=%s | [w] up [s] down [i] reload [esc] close | %s",
		selected.Name,
		ShortID(selected.ID),
		StateLabel(selected),
		selected.Image,
		rangeText,
	)
}

func detailLines(details docker.ContainerDetails) []string {
	lines := make([]string, 0, 64)

	lines = append(lines, "Overview")
	lines = append(lines, "--------")
	lines = append(lines, "Name: "+fallbackDetail(details.Name))
	lines = append(lines, "ID: "+fallbackDetail(details.ID))
	lines = append(lines, "Image: "+fallbackDetail(details.Image))
	lines = append(lines, "State: "+fallbackDetail(details.State))
	lines = append(lines, "Status: "+fallbackDetail(details.Status))
	lines = append(lines, "Created: "+fallbackDetail(details.CreatedAt))
	lines = append(lines, "User: "+fallbackDetail(details.User))
	lines = append(lines, "Working Dir: "+fallbackDetail(details.WorkingDir))
	lines = append(lines, "Restart Policy: "+fallbackDetail(details.RestartPolicy))
	lines = append(lines, "Health Status: "+fallbackDetail(details.HealthStatus))
	lines = append(lines, "Healthcheck: "+fallbackDetail(details.Healthcheck))
	lines = append(lines, "Entrypoint: "+fallbackDetail(details.Entrypoint))
	lines = append(lines, "Command: "+fallbackDetail(details.Command))
	lines = append(lines, "")

	lines = appendSection(lines, "Linked Networks", details.Networks)
	lines = appendSection(lines, "IP Addresses", details.IPs)
	lines = appendSection(lines, "Bind Mounts", details.BindMounts)
	lines = appendSection(lines, "All Mounts", details.Mounts)
	lines = appendSection(lines, "Environment Variables", details.Env)
	lines = appendSection(lines, "Labels", details.Labels)

	if len(lines) == 0 {
		return []string{"No container details available."}
	}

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

	for _, value := range values {
		lines = append(lines, value)
	}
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

func detailWindow(total, offset, visible int) (int, int) {
	return logWindow(total, offset, visible)
}
