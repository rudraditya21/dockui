package compose

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderDetails(width, height int, selected docker.Project, state State) string {
	sections := DetailsSections(state.Details)
	lines := components.FlattenDetailSections(sections, state.DetailsSection, state.DetailsCollapsed)
	start, end := components.DetailWindow(len(lines), state.DetailsScroll, components.MaxInt(6, height-8))
	meta := composeDetailsMeta(selected, state.Details, sections, state.DetailsSection, start, end, len(lines))
	return components.RenderDetailLines("Compose Details", meta, width, height, state.DetailsScroll, lines)
}

func composeDetailsMeta(selected docker.Project, details docker.ComposeDetails, sections []components.DetailSection, section, start, end, total int) string {
	rangeText := "no details"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}

	return fmt.Sprintf(
		"%s | services=%d | running=%d | stopped=%d | section=%s | [j/k] section [enter] toggle [w/s] scroll [i] reload [esc] close | %s",
		selected.Name,
		len(details.Services),
		details.RunningCount,
		details.StoppedCount,
		components.SelectedDetailSectionTitle(sections, section),
		rangeText,
	)
}

func DetailsSections(details docker.ComposeDetails) []components.DetailSection {
	return []components.DetailSection{
		{
			Key:   "overview",
			Title: "Overview",
			Lines: []string{
				"Name: " + fallbackComposeDetail(details.Name),
				"Status: " + fallbackComposeDetail(details.Status),
				fmt.Sprintf("Running: %d", details.RunningCount),
				fmt.Sprintf("Stopped: %d", details.StoppedCount),
				fmt.Sprintf("Services: %d", len(details.Services)),
			},
		},
		section("config", "Config Files", details.ConfigFiles),
		{
			Key:   "services",
			Title: "Services",
			Lines: composeServiceLines(details.Services),
		},
	}
}

func composeServiceLines(services []docker.ComposeService) []string {
	serviceWidth := 18
	containerWidth := 20
	stateWidth := 10
	healthWidth := 11
	exitWidth := 6
	portsWidth := 28

	header := strings.Join([]string{
		components.Fit("SERVICE", serviceWidth),
		components.Fit("CONTAINER", containerWidth),
		components.Fit("STATE", stateWidth),
		components.Fit("HEALTH", healthWidth),
		components.Fit("EXIT", exitWidth),
		components.Fit("PORTS", portsWidth),
	}, " | ")

	lines := []string{header, strings.Repeat("-", len([]rune(header)))}
	if len(services) == 0 {
		return append(lines, "No Compose services found for this project.")
	}

	for _, service := range services {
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

func section(key, title string, values []string) components.DetailSection {
	return components.DetailSection{
		Key:   key,
		Title: title,
		Lines: append([]string(nil), values...),
	}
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
