package app

import (
	tea "github.com/charmbracelet/bubbletea"

	appimage "github.com/rudraditya21/dockui/internal/app/image"
	dockerimage "github.com/rudraditya21/dockui/internal/docker/image"
)

func (m *Model) handleImagesKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	return appimage.HandleKey(&m.Pages.Images, m.Snapshot, m.Docker, msg)
}

func (m *Model) clampImageState() {
	appimage.ClampState(&m.Pages.Images, m.Snapshot)
}

func (m *Model) applyImageAction(msg dockerimage.ImageActionMsg) tea.Cmd {
	if msg.Action == dockerimage.InspectImageAction || msg.Action == dockerimage.HistoryImageAction {
		selected := appimage.Selected(m.Snapshot, &m.Pages.Images)
		if selected == nil || selected.ID != msg.Image {
			m.Pages.Images.Busy = false
			return nil
		}
	}

	return appimage.ApplyAction(&m.Pages.Images, m.Docker, msg)
}
