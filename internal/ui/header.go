package ui

import (
	"fmt"

	"github.com/rudraditya21/dockui/internal/metrics"
	"github.com/rudraditya21/dockui/internal/styles"
)

func Header(width int, stats metrics.Stats, refresh string) string {
	cpu := "--"
	if stats.CPUAvailable {
		cpu = fmt.Sprintf("%.1f%%", stats.CPU)
	}

	label := fmt.Sprintf(
		"DockUI | Docker Dashboard    CPU %s   RAM %.1f/%.1f GB",
		cpu,
		stats.Memory.UsedGB(),
		stats.Memory.TotalGB(),
	)
	if refresh != "" {
		label += "   " + refresh
	}

	return styles.Header.
		Width(width).
		Render(
			label,
		)
}
