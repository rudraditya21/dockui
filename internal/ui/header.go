package ui

import (
	"fmt"

	"github.com/rudraditya21/dockui/internal/metrics"
	"github.com/rudraditya21/dockui/internal/styles"
)

func Header(width int, stats metrics.Stats, refresh string) string {
	label := fmt.Sprintf(
		"DockUI | Docker Dashboard    CPU %.1f%%   RAM %.1f/%.1f GB",
		stats.CPU,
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
