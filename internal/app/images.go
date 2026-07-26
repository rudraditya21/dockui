package app

import (
	tea "github.com/charmbracelet/bubbletea"

	imagepage "github.com/rudraditya21/dockui/internal/pages/image"
)

func (m *Model) handleImagesKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Images.Search.Active {
		m.handleImageSearchInput(msg)
		return nil, true
	}

	switch msg.String() {
	case "/":
		m.Pages.Images.Search.Active = true
		return nil, true
	case "j":
		m.moveImageSelection(1)
		return nil, true
	case "k":
		m.moveImageSelection(-1)
		return nil, true
	case "esc":
		m.Pages.Images.Search.Query = ""
		return nil, true
	}

	return nil, false
}

func (m *Model) handleImageSearchInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Images.Search.Active = false
		m.Pages.Images.Search.Query = ""
		m.clampImageState()
	case tea.KeyEnter:
		m.Pages.Images.Search.Active = false
		m.clampImageState()
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Images.Search.Query)
		if len(query) > 0 {
			m.Pages.Images.Search.Query = string(query[:len(query)-1])
		}
		m.clampImageState()
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Images.Search.Query += searchInputText(msg)
		m.clampImageState()
	}
}

func (m *Model) moveImageSelection(delta int) {
	count := len(imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images))
	m.Pages.Images.Selected = moveSelection(m.Pages.Images.Selected, count, delta)
}

func (m *Model) clampImageState() {
	count := len(imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images))
	m.Pages.Images.Selected = clampSelection(m.Pages.Images.Selected, count)
}
