package network

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func Render(width int, snapshot docker.Snapshot) string {
	var b strings.Builder
	innerWidth := components.MaxInt(24, width-4)

	nameWidth := 24
	driverWidth := 18
	scopeWidth := components.MaxInt(8, innerWidth-nameWidth-driverWidth-8)

	b.WriteString(components.Section("Networks", innerWidth))
	b.WriteString(fmt.Sprintf("Total Networks: %d\n\n", len(snapshot.Networks)))
	headers := []string{
		components.Fit("NAME", nameWidth),
		components.Fit("DRIVER", driverWidth),
		components.Fit("SCOPE", scopeWidth),
	}
	rows := make([][]string, 0, len(snapshot.Networks))
	for _, item := range snapshot.Networks {
		rows = append(rows, []string{
			components.Fit(components.FallbackText(item.Name, "-"), nameWidth),
			components.Fit(components.FallbackText(item.Driver, "-"), driverWidth),
			components.Fit(components.FallbackText(item.Scope, "-"), scopeWidth),
		})
	}
	components.WriteTable(&b, innerWidth, headers, rows)

	return b.String()
}
