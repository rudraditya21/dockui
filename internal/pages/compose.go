package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Compose struct{}

func (Compose) Render(width, height int, snapshot docker.Snapshot, state State) string {
	if err := firstError(snapshot.Errors.Projects, snapshot.Errors.General); err != "" {
		return pageError("Docker Compose", err, width)
	}

	if len(snapshot.Projects) == 0 {
		return pageEmpty("Docker Compose", "No compose projects found.", width)
	}

	var b strings.Builder

	nameWidth := 20
	statusWidth := 20
	configWidth := maxInt(12, width-nameWidth-statusWidth-8)

	b.WriteString(section("Docker Compose", width))
	b.WriteString(fmt.Sprintf("Total Projects: %d\n\n", len(snapshot.Projects)))
	headers := []string{
		fit("NAME", nameWidth),
		fit("STATUS", statusWidth),
		fit("CONFIG FILES", configWidth),
	}
	rows := make([][]string, 0, len(snapshot.Projects))
	for _, project := range snapshot.Projects {
		rows = append(rows, []string{
			fit(project.Name, nameWidth),
			fit(project.Status, statusWidth),
			fit(project.ConfigFiles, configWidth),
		})
	}
	writeTable(&b, width, headers, rows)

	return b.String()
}
