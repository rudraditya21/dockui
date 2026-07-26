package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Containers struct{}

func (Containers) Render(width, height int, snapshot docker.Snapshot) string {
	if err := firstError(snapshot.Errors.Containers, snapshot.Errors.General); err != "" {
		return pageError("Containers", err, width)
	}

	if len(snapshot.Containers) == 0 {
		return pageEmpty("Containers", "No containers found.", width)
	}

	var b strings.Builder

	nameWidth := 20
	imageWidth := 24
	statusWidth := maxInt(18, width-nameWidth-imageWidth-8)

	b.WriteString(section("Containers", width))
	b.WriteString(fmt.Sprintf("Total Containers: %d\n\n", len(snapshot.Containers)))

	b.WriteString(
		fmt.Sprintf(
			"%s %s %s\n",
			fit("NAME", nameWidth),
			fit("IMAGE", imageWidth),
			fit("STATUS", statusWidth),
		),
	)
	b.WriteString(strings.Repeat("-", minInt(width-2, nameWidth+imageWidth+statusWidth+2)))
	b.WriteString("\n")

	for _, container := range snapshot.Containers {
		status := container.Status
		if status == "" {
			status = container.State
		}

		b.WriteString(
			fmt.Sprintf(
				"%s %s %s\n",
				fit(container.Name, nameWidth),
				fit(container.Image, imageWidth),
				fit(status, statusWidth),
			),
		)
	}

	return b.String()
}
