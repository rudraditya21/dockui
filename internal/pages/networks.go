package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Networks struct{}

func (Networks) Render(width, height int, snapshot docker.Snapshot, state State) string {
	if err := firstError(snapshot.Errors.Networks, snapshot.Errors.General); err != "" {
		return pageError("Networks", err, width)
	}

	if len(snapshot.Networks) == 0 {
		return pageEmpty("Networks", "No networks found.", width)
	}

	var b strings.Builder

	nameWidth := 24
	driverWidth := 18
	scopeWidth := maxInt(8, width-nameWidth-driverWidth-8)

	b.WriteString(section("Networks", width))
	b.WriteString(fmt.Sprintf("Total Networks: %d\n\n", len(snapshot.Networks)))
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

	for _, network := range snapshot.Networks {
		b.WriteString(
			fmt.Sprintf(
				"%s %s %s\n",
				fit(network.Name, nameWidth),
				fit(network.Driver, driverWidth),
				fit(network.Scope, scopeWidth),
			),
		)
	}

	return b.String()
}
