package navigation

import (
	"strings"

	constants "github.com/rudraditya21/dockui/internal/contants"
	"github.com/rudraditya21/dockui/internal/styles"
)

func (n Navigation) View(height int) string {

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

	return styles.Sidebar.
		Width(constants.SidebarWidth).
		Height(height).
		Render(b.String())
}
