package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Volumes struct{}

func (Volumes) Render(width, height int, snapshot docker.Snapshot, state State) string {
	if err := firstError(snapshot.Errors.Volumes, snapshot.Errors.General); err != "" {
		return pageError("Volumes", err, width)
	}

	if len(snapshot.Volumes) == 0 {
		return pageEmpty("Volumes", "No volumes found.", width)
	}

	var b strings.Builder

	nameWidth := 28
	driverWidth := 16
	scopeWidth := maxInt(8, width-nameWidth-driverWidth-8)

	b.WriteString(section("Volumes", width))
	b.WriteString(fmt.Sprintf("Total Volumes: %d\n\n", len(snapshot.Volumes)))
	b.WriteString(
		fmt.Sprintf(
			"%s %s %s\n",
			fit("NAME", nameWidth),
			fit("DRIVER", driverWidth),
			fit("SCOPE", scopeWidth),
		),
	)
	b.WriteString(strings.Repeat("-", minInt(width-2, nameWidth+driverWidth+scopeWidth+2)))
	b.WriteString("\n")

	for _, volume := range snapshot.Volumes {
		b.WriteString(
			fmt.Sprintf(
				"%s %s %s\n",
				fit(volume.Name, nameWidth),
				fit(volume.Driver, driverWidth),
				fit(volume.Scope, scopeWidth),
			),
		)
	}

	return b.String()
}
