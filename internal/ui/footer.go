package ui

import "github.com/rudraditya21/dockui/internal/styles"

func Footer(width int) string {

	return styles.Footer.
		Width(width).
		Render(
			"↑/↓ Navigate | q Quit",
		)
}
