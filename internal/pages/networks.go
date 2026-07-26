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
	headers := []string{
		fit("NAME", nameWidth),
		fit("DRIVER", driverWidth),
		fit("SCOPE", scopeWidth),
	}
	rows := make([][]string, 0, len(snapshot.Networks))
	for _, network := range snapshot.Networks {
		rows = append(rows, []string{
			fit(network.Name, nameWidth),
			fit(network.Driver, driverWidth),
			fit(network.Scope, scopeWidth),
		})
	}
	writeTable(&b, width, headers, rows)

	return b.String()
}
