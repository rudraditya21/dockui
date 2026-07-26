package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Networks struct{}

func (Networks) Render(width, height int, snapshot docker.Snapshot, state State) string {
	if view, handled := collectionPageState("Networks", "Networks", width, state, snapshot, len(snapshot.Networks), firstError(snapshot.Errors.Networks, snapshot.Errors.General)); handled {
		return view
	}

	var b strings.Builder
	innerWidth := maxInt(24, width-4)

	nameWidth := 24
	driverWidth := 18
	scopeWidth := maxInt(8, innerWidth-nameWidth-driverWidth-8)

	b.WriteString(section("Networks", innerWidth))
	b.WriteString(fmt.Sprintf("Total Networks: %d\n\n", len(snapshot.Networks)))
	headers := []string{
		fit("NAME", nameWidth),
		fit("DRIVER", driverWidth),
		fit("SCOPE", scopeWidth),
	}
	rows := make([][]string, 0, len(snapshot.Networks))
	for _, network := range snapshot.Networks {
		rows = append(rows, []string{
			fit(fallbackText(network.Name, "-"), nameWidth),
			fit(fallbackText(network.Driver, "-"), driverWidth),
			fit(fallbackText(network.Scope, "-"), scopeWidth),
		})
	}
	writeTable(&b, innerWidth, headers, rows)

	return b.String()
}
