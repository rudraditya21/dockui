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
	return appimage.ApplyAction(&m.Pages.Images, m.Docker, msg)
}
