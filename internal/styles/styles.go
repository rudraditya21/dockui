package styles

import "github.com/charmbracelet/lipgloss"

var (
	Header = lipgloss.NewStyle().
		Background(lipgloss.Color("#2563EB")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1)

	Sidebar = lipgloss.NewStyle().
		Background(lipgloss.Color("#1E293B")).
		Foreground(lipgloss.Color("#E2E8F0")).
		Padding(1, 1)

	Content = lipgloss.NewStyle().
		Background(lipgloss.Color("#0F172A")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(1, 2)

	Footer = lipgloss.NewStyle().
		Background(lipgloss.Color("#334155")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1)

	SelectedItem = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#2563EB")).
			Bold(true).
			PaddingLeft(1)

	Item = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CBD5E1")).
		PaddingLeft(1)
)
