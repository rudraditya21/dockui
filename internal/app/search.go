package app

import tea "github.com/charmbracelet/bubbletea"

func searchInputText(msg tea.KeyMsg) string {
	if msg.Type == tea.KeySpace {
		return " "
	}

	return string(msg.Runes)
}
