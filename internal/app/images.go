package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/docker/image"
	imagepage "github.com/rudraditya21/dockui/internal/pages/image"
	"github.com/rudraditya21/dockui/internal/types"
)

func (m *Model) handleImagesKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Images.InspectOpen {
		sections := imagepage.InspectSections(m.Pages.Images.Inspect)
		switch msg.String() {
		case "j":
			m.Pages.Images.InspectSection = moveSelection(m.Pages.Images.InspectSection, len(sections), 1)
			return nil, true
		case "k":
			m.Pages.Images.InspectSection = moveSelection(m.Pages.Images.InspectSection, len(sections), -1)
			return nil, true
		case "enter", " ":
			key := components.SelectedDetailSectionKey(sections, m.Pages.Images.InspectSection)
			m.Pages.Images.InspectCollapsed = toggleCollapsedSection(m.Pages.Images.InspectCollapsed, key)
			return nil, true
		case "w":
			if m.Pages.Images.InspectScroll > 0 {
				m.Pages.Images.InspectScroll--
			}
			return nil, true
		case "s":
			m.Pages.Images.InspectScroll++
			return nil, true
		case "i":
			return m.runImageInspectAction(), true
		case "esc":
			m.clearImageInspect()
			return nil, true
		}

		return nil, false
	}

	if m.Pages.Images.HistoryOpen {
		switch msg.String() {
		case "w":
			if m.Pages.Images.HistoryScroll > 0 {
				m.Pages.Images.HistoryScroll--
			}
			return nil, true
		case "s":
			m.Pages.Images.HistoryScroll++
			return nil, true
		case "h":
			return m.runImageHistoryAction(), true
		case "esc":
			m.clearImageHistory()
			return nil, true
		}

		return nil, false
	}

	if m.Pages.Images.Prompt.Active {
		return m.handleImagePromptInput(msg), true
	}

	if m.Pages.Images.Search.Active {
		m.handleImageSearchInput(msg)
		return nil, true
	}

	switch msg.String() {
	case "/":
		m.Pages.Images.Search.Active = true
		m.clearImageFeedback()
		m.clearImageInspect()
		m.clearImageHistory()
		m.Pages.Images.Prompt = imagepage.PromptState{}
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
		m.Pages.Images.PendingPruneUnused = false
		return nil, true
	case "i":
		return m.runImageInspectAction(), true
	case "h":
		return m.runImageHistoryAction(), true
	case "t":
		if m.selectedImage() == nil {
			return nil, true
		}
		m.clearImageFeedback()
		m.clearImageInspect()
		m.clearImageHistory()
		m.Pages.Images.Prompt = imagepage.PromptState{Active: true, Action: image.TagImageAction}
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
	case "u":
		m.clearImageFeedback()
		m.Pages.Images.PendingPruneUnused = true
		return nil, true
	case "y":
		switch {
		case m.Pages.Images.PendingBulkRemove:
			m.Pages.Images.PendingBulkRemove = false
			return m.runMarkedImageAction(image.RemoveImageAction), true
		case m.Pages.Images.PendingRemove:
			m.Pages.Images.PendingRemove = false
			return m.runImageAction(image.RemoveImageAction), true
		case m.Pages.Images.PendingPrune:
			m.Pages.Images.PendingPrune = false
			return m.runImagePruneAction(), true
		case m.Pages.Images.PendingPruneUnused:
			m.Pages.Images.PendingPruneUnused = false
			return m.runImagePruneUnusedAction(), true
		default:
			return nil, true
		}
	case "esc":
		m.clearImageFeedback()
		m.clearImageInspect()
		m.clearImageHistory()
		m.Pages.Images.Prompt = imagepage.PromptState{}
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

func (m *Model) handleImagePromptInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Images.Prompt = imagepage.PromptState{}
	case tea.KeyEnter:
		if m.Pages.Images.Prompt.Action == image.TagImageAction {
			target := m.Pages.Images.Prompt.Value
			m.Pages.Images.Prompt = imagepage.PromptState{}
			return m.runImageTagAction(target)
		}
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Images.Prompt.Value)
		if len(query) > 0 {
			m.Pages.Images.Prompt.Value = string(query[:len(query)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Images.Prompt.Value += searchInputText(msg)
	}

	return nil
}

func (m *Model) moveImageSelection(delta int) {
	count := len(imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images))
	m.Pages.Images.Selected = moveSelection(m.Pages.Images.Selected, count, delta)
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.PendingPruneUnused = false
	m.clearImageInspect()
	m.clearImageHistory()
	m.Pages.Images.Prompt = imagepage.PromptState{}
}

func (m *Model) runImageAction(action image.ImageAction) tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	selected := m.selectedImage()
	if selected == nil {
		m.setImageActionError("no image selected")
		return nil
	}

	m.Pages.Images.Busy = true
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.LastAction = ""
	m.Pages.Images.LastError = ""
	m.clearImageInspect()
	m.clearImageHistory()
	m.Pages.Images.Prompt = imagepage.PromptState{}

	return image.RunImageAction(m.Docker.Images(), selected.ID, action)
}

func (m *Model) runMarkedImageAction(action image.ImageAction) tea.Cmd {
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
	m.clearImageInspect()
	m.clearImageHistory()
	m.Pages.Images.Prompt = imagepage.PromptState{}

	return image.RunBulkImageAction(m.Docker.Images(), targets, action)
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
	m.clearImageInspect()
	m.clearImageHistory()
	m.Pages.Images.Prompt = imagepage.PromptState{}

	return image.RunImageAction(m.Docker.Images(), "", image.PruneImageAction)
}

func (m *Model) runImagePruneUnusedAction() tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	m.Pages.Images.Busy = true
	m.Pages.Images.PendingRemove = false
	m.Pages.Images.PendingBulkRemove = false
	m.Pages.Images.PendingPrune = false
	m.Pages.Images.PendingPruneUnused = false
	m.Pages.Images.LastAction = ""
	m.Pages.Images.LastError = ""
	m.clearImageInspect()
	m.clearImageHistory()
	m.Pages.Images.Prompt = imagepage.PromptState{}

	return image.RunImageAction(m.Docker.Images(), "", image.PruneUnusedImageAction)
}

func (m *Model) runImageInspectAction() tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	selected := m.selectedImage()
	if selected == nil {
		m.setImageActionError("no image selected")
		return nil
	}

	m.Pages.Images.Busy = true
	m.clearImageFeedback()
	m.clearImageHistory()
	m.Pages.Images.Prompt = imagepage.PromptState{}

	return image.RunImageInspect(m.Docker.Images(), selected.ID)
}

func (m *Model) runImageHistoryAction() tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	selected := m.selectedImage()
	if selected == nil {
		m.setImageActionError("no image selected")
		return nil
	}

	m.Pages.Images.Busy = true
	m.clearImageFeedback()
	m.clearImageInspect()
	m.Pages.Images.Prompt = imagepage.PromptState{}

	return image.RunImageHistory(m.Docker.Images(), selected.ID)
}

func (m *Model) runImageTagAction(target string) tea.Cmd {
	if m.Pages.Images.Busy {
		return nil
	}

	selected := m.selectedImage()
	if selected == nil {
		m.setImageActionError("no image selected")
		return nil
	}

	m.Pages.Images.Busy = true
	m.clearImageFeedback()
	m.clearImageInspect()
	m.clearImageHistory()
	m.Pages.Images.Prompt = imagepage.PromptState{}

	return image.RunImageActionWithTarget(m.Docker.Images(), selected.ID, target, image.TagImageAction)
}

func (m *Model) selectedImage() *types.Image {
	images := imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images)
	if len(images) == 0 {
		return nil
	}

	m.clampImageState()

	return &images[m.Pages.Images.Selected]
}

func (m *Model) clampImageState() {
	m.Pages.Images.Marked = pruneMarked(m.Pages.Images.Marked, m.Snapshot.Images, func(image types.Image) string {
		return image.ID
	})

	count := len(imagepage.FilteredImages(m.Snapshot.Images, m.Pages.Images))
	m.Pages.Images.Selected = clampSelection(m.Pages.Images.Selected, count)
	if count == 0 {
		m.Pages.Images.PendingRemove = false
		m.clearImageInspect()
		m.clearImageHistory()
		m.Pages.Images.Prompt = imagepage.PromptState{}
	}
	if len(m.Pages.Images.Marked) == 0 {
		m.Pages.Images.PendingBulkRemove = false
	}
}

func (m *Model) applyImageAction(msg image.ImageActionMsg) tea.Cmd {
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
