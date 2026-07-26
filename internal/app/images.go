package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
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
		m.clearImageFeedback()
		return nil, true
	case "j":
		m.moveImageSelection(1)
		return nil, true
	case "k":
		m.moveImageSelection(-1)
		return nil, true
	case " ":
		m.toggleImageMark()
		return nil, true
	case "c":
		m.Pages.Images.Marked = nil
		m.Pages.Images.PendingBulkRemove = false
		m.Pages.Images.PendingPrune = false
		return nil, true
	case "d":
		if m.selectedImage() == nil {
			return nil, true
		}
		m.clearImageFeedback()
		m.Pages.Images.PendingRemove = true
		return nil, true
	case "D":
		if len(m.markedImageIDs()) == 0 {
			m.setImageActionError("no marked images")
			return nil, true
		}
		m.clearImageFeedback()
		m.Pages.Images.PendingBulkRemove = true
		return nil, true
	case "p":
		m.clearImageFeedback()
		m.Pages.Images.PendingPrune = true
		return nil, true
	case "y":
		switch {
		case m.Pages.Images.PendingBulkRemove:
			m.Pages.Images.PendingBulkRemove = false
			return m.runMarkedImageAction(docker.RemoveImageAction), true
		case m.Pages.Images.PendingRemove:
			m.Pages.Images.PendingRemove = false
			return m.runImageAction(docker.RemoveImageAction), true
		case m.Pages.Images.PendingPrune:
			m.Pages.Images.PendingPrune = false
			return m.runImagePruneAction(), true
		default:
			return nil, true
		}
	case "esc":
		m.clearImageFeedback()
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
		m.clearImageFeedback()
		m.clampImageState()
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Images.Search.Query += searchInputText(msg)
		m.clearImageFeedback()
		m.clampImageState()
	}
}

func (m *Model) moveImageSelection(delta int) {
	count := len(imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images))
	m.Pages.Images.Selected = moveSelection(m.Pages.Images.Selected, count, delta)
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
}

func (m *Model) runImageAction(action docker.ImageAction) tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	image := m.selectedImage()
	if image == nil {
		m.setImageActionError("no image selected")
		return nil
	}

	m.Pages.Images.Busy = true
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.LastAction = ""
	m.Pages.Images.LastError = ""

	return docker.RunImageAction(m.Docker, image.ID, action)
}

func (m *Model) runMarkedImageAction(action docker.ImageAction) tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	targets := m.markedImageIDs()
	if len(targets) == 0 {
		m.setImageActionError("no marked images")
		return nil
	}

	m.Pages.Images.Busy = true
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.LastAction = ""
	m.Pages.Images.LastError = ""

	return docker.RunBulkImageAction(m.Docker, targets, action)
}

func (m *Model) runImagePruneAction() tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	m.Pages.Images.Busy = true
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.LastAction = ""
	m.Pages.Images.LastError = ""

	return docker.RunImageAction(m.Docker, "", docker.PruneImageAction)
}

func (m *Model) selectedImage() *docker.Image {
	images := imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images)
	if len(images) == 0 {
		return nil
	}

	m.clampImageState()

	return &images[m.Pages.Images.Selected]
}

func (m *Model) clampImageState() {
	m.Pages.Images.Marked = pruneMarked(m.Pages.Images.Marked, m.Snapshot.Images, func(image docker.Image) string {
		return image.ID
	})

	count := len(imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images))
	m.Pages.Images.Selected = clampSelection(m.Pages.Images.Selected, count)
	if count == 0 {
		m.Pages.Images.PendingRemove = false
	}
	if len(m.Pages.Images.Marked) == 0 {
		m.Pages.Images.PendingBulkRemove = false
	}
}

func (m *Model) applyImageAction(msg docker.ImageActionMsg) tea.Cmd {
	m.Pages.Images.Busy = false

	if msg.Err != "" {
		m.setImageActionError(msg.Err)
		if msg.Output != "" {
			m.Pages.Images.LastAction = msg.Output
		}
		return docker.Fetch(m.Docker)
	}

	m.applyImageActionSuccess(msg)
	return docker.Fetch(m.Docker)
}
