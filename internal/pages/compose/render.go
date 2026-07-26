package compose

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func Render(width int, snapshot docker.Snapshot) string {
	var b strings.Builder

	nameWidth := 20
	statusWidth := 20
	configWidth := components.MaxInt(12, width-nameWidth-statusWidth-8)

	b.WriteString(components.Section("Docker Compose", width))
	b.WriteString(fmt.Sprintf("Total Projects: %d\n\n", len(snapshot.Projects)))
	headers := []string{
		components.Fit("NAME", nameWidth),
		components.Fit("STATUS", statusWidth),
		components.Fit("CONFIG FILES", configWidth),
	}
	rows := make([][]string, 0, len(snapshot.Projects))
	for _, project := range snapshot.Projects {
		rows = append(rows, []string{
			components.Fit(project.Name, nameWidth),
			components.Fit(project.Status, statusWidth),
			components.Fit(project.ConfigFiles, configWidth),
		})
	}
	components.WriteTable(&b, width, headers, rows)

	return b.String()
}
