package navigation

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/constants"
	"github.com/rudraditya21/dockui/internal/styles"
)

func (n Navigation) View(height int, details string) string {

	var b strings.Builder

	b.WriteString("Navigation\n\n")

	for i, item := range n.Items {

		if i == n.Selected {
			b.WriteString(
				styles.SelectedItem.Render("> " + item.Title),
			)
		} else {
			b.WriteString(
				styles.Item.Render("  " + item.Title),
			)
		}

		b.WriteRune('\n')
	}

	if strings.TrimSpace(details) != "" {
		b.WriteString("\n")
		b.WriteString(strings.Repeat("-", constants.SidebarWidth-4))
		b.WriteString("\n")
		b.WriteString(details)
	}

	return styles.Sidebar.
		Width(constants.SidebarWidth).
		Height(height).
		Render(b.String())
}
