package compose

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderDetails(width, height int, selected docker.Project, state State) string {
	lines := composeDetailLines(state.Details, components.MaxInt(24, width-4))
	innerWidth := components.MaxInt(12, width-4)
	visible := components.MaxInt(6, height-8)
	start, end := composeLogWindow(len(lines), state.DetailsScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Compose Details"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", components.MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(components.ClipLine(composeDetailsMeta(selected, start, end, len(lines), state.Details), innerWidth)))
	content.WriteString("\n\n")

	if start > 0 {
		content.WriteString(hintStyle.Render("... more above ..."))
		content.WriteString("\n")
	}
	for _, line := range lines[start:end] {
		content.WriteString(components.ClipLine(line, innerWidth))
		content.WriteString("\n")
	}
	if end < len(lines) {
		content.WriteString(hintStyle.Render("... more below ..."))
		content.WriteString("\n")
	}

	return components.TrimBlock(content.String(), height)
}

func composeDetailsMeta(selected docker.Project, start, end, total int, details docker.ComposeDetails) string {
	rangeText := "no details"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}

	return fmt.Sprintf(
		"%s | services=%d | running=%d | stopped=%d | [w] up [s] down [i] reload [esc] close | %s",
		selected.Name,
		len(details.Services),
		details.RunningCount,
		details.StoppedCount,
		rangeText,
	)
}

func composeDetailLines(details docker.ComposeDetails, width int) []string {
	serviceWidth := 16
	containerWidth := 20
	stateWidth := 10
	healthWidth := 11
	exitWidth := 6
	portsWidth := components.MaxInt(12, width-serviceWidth-containerWidth-stateWidth-healthWidth-exitWidth-18)

	lines := []string{
		"Overview",
		"--------",
		"Name: " + fallbackComposeDetail(details.Name),
		"Status: " + fallbackComposeDetail(details.Status),
		fmt.Sprintf("Running: %d", details.RunningCount),
		fmt.Sprintf("Stopped: %d", details.StoppedCount),
		fmt.Sprintf("Services: %d", len(details.Services)),
		"",
		"Config Files",
		"------------",
	}

	if len(details.ConfigFiles) == 0 {
		lines = append(lines, "-")
	} else {
		lines = append(lines, details.ConfigFiles...)
	}

	lines = append(lines, "", "Services", "--------")
	header := strings.Join([]string{
		components.Fit("SERVICE", serviceWidth),
		components.Fit("CONTAINER", containerWidth),
		components.Fit("STATE", stateWidth),
		components.Fit("HEALTH", healthWidth),
		components.Fit("EXIT", exitWidth),
		components.Fit("PORTS", portsWidth),
	}, " | ")
	lines = append(lines, header, strings.Repeat("-", len([]rune(header))))

	if len(details.Services) == 0 {
		lines = append(lines, "No Compose services found for this project.")
		return lines
	}

	for _, service := range details.Services {
		lines = append(lines, strings.Join([]string{
			components.Fit(fallbackComposeDetail(service.Name), serviceWidth),
			components.Fit(fallbackComposeDetail(service.Container), containerWidth),
			components.Fit(fallbackComposeDetail(service.State), stateWidth),
			components.Fit(composeHealthLabel(service.Health), healthWidth),
			components.Fit(fmt.Sprintf("%d", service.ExitCode), exitWidth),
			components.Fit(fallbackComposeDetail(service.Ports), portsWidth),
		}, " | "))
	}

	return lines
}

func composeHealthLabel(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}

	return value
}

func fallbackComposeDetail(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}

	return value
}
