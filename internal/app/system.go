package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
	settingspage "github.com/rudraditya21/dockui/internal/pages/settings"
)

func (m *Model) handleSystemKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if !m.Pages.System.DockerLoaded || !m.Snapshot.Info.Connected {
		switch msg.String() {
		case "esc":
			m.clearSystemFeedback()
			return nil, true
		}
		return nil, false
	}

	if m.Pages.System.PendingAction != "" {
		switch msg.String() {
		case "y":
			action := m.Pages.System.PendingAction
			m.Pages.System.PendingAction = ""
			return m.runSystemCleanup(action), true
		case "esc":
			m.Pages.System.PendingAction = ""
			return nil, true
		}
		return nil, true
	}

	switch msg.String() {
	case "j":
		m.moveSystemSelection(1)
		return nil, true
	case "k":
		m.moveSystemSelection(-1)
		return nil, true
	case "p", "enter":
		item := m.selectedSystemCleanup()
		if item == nil {
			return nil, true
		}
		m.clearSystemFeedback()
		m.Pages.System.PendingAction = item.Action
		return nil, true
	case "esc":
		m.clearSystemFeedback()
		return nil, true
	}

	return nil, false
}

func (m *Model) moveSystemSelection(delta int) {
	count := len(settingspage.CleanupItems(m.Snapshot))
	m.Pages.System.Selected = moveSelection(m.Pages.System.Selected, count, delta)
	m.Pages.System.PendingAction = ""
}

func (m *Model) selectedSystemCleanup() *settingspage.CleanupItem {
	items := settingspage.CleanupItems(m.Snapshot)
	if len(items) == 0 {
		return nil
	}

	m.clampSystemState()
	return &items[m.Pages.System.Selected]
}

func (m *Model) selectedSystemCleanupName() string {
	item := m.selectedSystemCleanup()
	if item == nil {
		return ""
	}

	return item.Title
}

func (m *Model) clearSystemFeedback() {
	m.Pages.System.PendingAction = ""
	m.Pages.System.LastAction = ""
	m.Pages.System.LastError = ""
}

func (m *Model) setSystemActionError(message string) {
	m.Pages.System.LastError = message
	m.Pages.System.LastAction = ""
}

func (m *Model) clampSystemState() {
	count := len(settingspage.CleanupItems(m.Snapshot))
	m.Pages.System.Selected = clampSelection(m.Pages.System.Selected, count)
	if count == 0 || !m.Snapshot.Info.Connected {
		m.Pages.System.PendingAction = ""
	}
}

func (m *Model) runSystemCleanup(action docker.CleanupAction) tea.Cmd {
	if m.Pages.System.Busy {
		return nil
	}
	if !m.Snapshot.Info.Connected {
		m.setSystemActionError("docker daemon unavailable")
		return nil
	}

	m.Pages.System.Busy = true
	m.Pages.System.PendingAction = ""
	m.Pages.System.LastAction = ""
	m.Pages.System.LastError = ""

	return docker.RunCleanupAction(m.Docker, action)
}

func (m *Model) applySystemCleanup(msg docker.CleanupActionMsg) tea.Cmd {
	m.Pages.System.Busy = false

	if msg.Err != "" {
		m.setSystemActionError(msg.Err)
		if msg.Output != "" {
			m.Pages.System.LastAction = msg.Output
		}
		return nil
	}

	m.Pages.System.LastError = ""
	m.Pages.System.LastAction = actionSummary(msg.Output, string(msg.Action))
	return docker.Fetch(m.Docker)
}
