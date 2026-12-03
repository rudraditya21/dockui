package compose

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/types"
)

func Render(width, height int, snapshot types.Snapshot, state State, projectError string) string {
	projects := FilteredProjects(snapshot.Projects, state)
	innerWidth := components.MaxInt(24, width-4)

	if len(snapshot.Projects) == 0 {
		return components.RenderStatePage(
			"Docker Compose",
			"No Compose Projects",
			"Docker is connected, but no Compose projects were found in the current context.",
			innerWidth,
		)
	}

	selectedIndex := state.Selected
	if selectedIndex < 0 {
		selectedIndex = 0
	}
	if selectedIndex >= len(projects) {
		selectedIndex = len(projects) - 1
	}

	if len(projects) == 0 {
		var b strings.Builder
		b.WriteString(components.Section("Docker Compose", innerWidth))
		b.WriteString(fmt.Sprintf("Total Projects: %d | Visible: 0\n", len(snapshot.Projects)))
		b.WriteString(components.ClipLine(FilterSummary(state), innerWidth))
		b.WriteString("\n")
		if state.Search.Active {
			b.WriteString(components.ClipLine("Search: /"+state.Search.Query, innerWidth))
			b.WriteString("\n")
		}
		b.WriteString("\n")
		b.WriteString("No compose projects match the current search or status filter.")
		return renderWithComposeError(b.String(), innerWidth, height, state.LastError, projectError)
	}

	selected := projects[selectedIndex]
	if state.DetailsOpen {
		if project, ok := findProjectByName(projects, state.DetailsProject); ok {
			selected = project
		}

		return renderWithComposeError(RenderDetails(width, height, selected, state), innerWidth, height, state.LastError, projectError)
	}
	if state.LogsOpen {
		if project, ok := findProjectByName(projects, state.LogsProject); ok {
			selected = project
		}

		return renderWithComposeError(RenderLogs(width, height, selected, state), innerWidth, height, state.LastError, projectError)
	}

	var b strings.Builder
	nameWidth := 18
	statusWidth := 24
	configWidth := components.MaxInt(12, innerWidth-nameWidth-statusWidth-9)
	listRows := components.MaxInt(4, (height*3)/4-9)
	if listRows > len(projects) {
		listRows = len(projects)
	}
	listStart, listEnd := components.Window(len(projects), selectedIndex, listRows)

	b.WriteString(components.Section("Docker Compose", innerWidth))
	b.WriteString(fmt.Sprintf("Total Projects: %d | Visible: %d\n", len(snapshot.Projects), len(projects)))
	b.WriteString(components.ClipLine(FilterSummary(state), innerWidth))
	b.WriteString("\n")
	if state.Search.Active {
		b.WriteString(components.ClipLine("Search: /"+state.Search.Query, innerWidth))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(components.ClipLine(
		fmt.Sprintf(
			"Showing %d-%d of %d | Selected: %s | Status: %s | Actions: [i] details [u] up [d] down [r] restart [p] pull [l] logs",
			listStart+1,
			listEnd,
			len(projects),
			selected.Name,
			ProjectStatusGroup(selected),
		),
		innerWidth,
	))
	b.WriteString("\n\n")
	if state.PendingDown {
		b.WriteString(components.ConfirmationPrompt(
			innerWidth,
			"bring down Compose project",
			[]string{selected.Name},
			"Stops and removes this project's containers and networks; volumes are not removed by default.",
		))
		b.WriteString("\n\n")
	}

	headers := []string{
		components.Fit("", 2),
		components.Fit("NAME", nameWidth),
		components.Fit("STATUS", statusWidth),
		components.Fit("CONFIG FILES", configWidth),
	}
	rows := make([][]string, 0, listEnd-listStart)

	if listStart > 0 {
		b.WriteString("... more above ...\n")
	}

	for i := listStart; i < listEnd; i++ {
		project := projects[i]
		pointer := "  "
		if i == selectedIndex {
			pointer = "> "
		}

		rows = append(rows, []string{
			components.Fit(pointer, 2),
			components.Fit(project.Name, nameWidth),
			components.Fit(components.FallbackText(project.Status, "-"), statusWidth),
			components.Fit(components.FallbackText(project.ConfigFiles, "-"), configWidth),
		})
	}

	components.WriteTable(&b, innerWidth, headers, rows)

	if listEnd < len(projects) {
		b.WriteString("... more below ...\n")
	}

	return renderWithComposeError(b.String(), innerWidth, height, state.LastError, projectError)
}

func findProjectByName(projects []types.Project, name string) (types.Project, bool) {
	for _, project := range projects {
		if project.Name == name {
			return project, true
		}
	}

	return types.Project{}, false
}

func renderWithComposeError(top string, innerWidth, height int, actionError, pageError string) string {
	bottom := components.RenderBottomErrorArea(innerWidth, height, "Compose Error", actionError, pageError)
	if bottom == "" {
		return components.TrimBlock(top, height)
	}

	topBlock := components.TrimBlock(top, components.MaxInt(1, (height*3)/4))
	return components.TrimBlock(topBlock+"\n"+bottom, height)
}
