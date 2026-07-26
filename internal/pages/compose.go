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
	b.WriteString(
		fmt.Sprintf(
			"%s %s %s\n",
			fit("NAME", nameWidth),
			fit("STATUS", statusWidth),
			fit("CONFIG FILES", configWidth),
		),
	)
	b.WriteString(strings.Repeat("-", minInt(width-2, nameWidth+statusWidth+configWidth+2)))
	b.WriteString("\n")

	for _, project := range snapshot.Projects {
		b.WriteString(
			fmt.Sprintf(
				"%s %s %s\n",
				fit(project.Name, nameWidth),
				fit(project.Status, statusWidth),
				fit(project.ConfigFiles, configWidth),
			),
		)
	}

	return b.String()
}
