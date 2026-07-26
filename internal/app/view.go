package app

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/constants"
	"github.com/rudraditya21/dockui/internal/pages"
	"github.com/rudraditya21/dockui/internal/styles"
	"github.com/rudraditya21/dockui/internal/ui"
)

func (m Model) View() string {

	if m.Width == 0 || m.Height == 0 {
		return ""
	}

	header := ui.Header(
		m.Width,
		m.Stats,
		headerRefreshStatus(m),
	)

	footer := ui.Footer(
		m.Width,
		footerHelp(m),
	)

	bodyHeight :=
		m.Height -
			lipgloss.Height(header) -
			lipgloss.Height(footer)

	sidebar := m.Navigation.View(bodyHeight, "")

	contentWidth :=
		m.Width -
			constants.SidebarWidth

	page := pages.Render(
		m.Navigation.CurrentPage(),
		contentWidth,
		bodyHeight,
		m.Snapshot,
		m.Pages,
	)

	content := styles.Content.
		Width(contentWidth).
		Height(bodyHeight).
		Render(page)

	return ui.Layout(
		header,
		sidebar,
		content,
		footer,
	)
}
