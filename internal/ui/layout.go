package ui

import "github.com/charmbracelet/lipgloss"

func Layout(header, sidebar, content, footer string) string {

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		content,
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		body,
		footer,
	)
}
