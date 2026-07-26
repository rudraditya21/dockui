package ui

import "github.com/rudraditya21/dockui/internal/styles"

func Footer(width int, text string) string {

	return styles.Footer.
		Width(width).
		Render(
			text,
		)
}
