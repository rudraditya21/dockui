package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/pages"
)

func (m *Model) handleContainersKey(key string) tea.Cmd {
	switch key {
	case "j":
		m.moveContainerSelection(1)
	case "k":
		m.moveContainerSelection(-1)
	case "pgup":
		m.Pages.Containers.LogScroll -= 8
		if m.Pages.Containers.LogScroll < 0 {
			m.Pages.Containers.LogScroll = 0
		}
	case "pgdown":
		m.Pages.Containers.LogScroll += 8
	case "s":
		return m.runContainerAction(docker.StartContainerAction)
	case "x":
		return m.runContainerAction(docker.StopContainerAction)
	case "r":
		return m.runContainerAction(docker.RestartContainerAction)
	case "d":
		if m.selectedContainer() == nil {
			return nil
		}
		m.Pages.Containers.PendingRemove = true
		m.Pages.Containers.LastAction = ""
		m.Pages.Containers.LastError = ""
	case "y":
		if !m.Pages.Containers.PendingRemove {
			return nil
		}
		m.Pages.Containers.PendingRemove = false
		return m.runContainerAction(docker.RemoveContainerAction)
	case "l":
		if m.Pages.Containers.LogsOpen {
			m.Pages.Containers.LogsOpen = false
			m.Pages.Containers.LogsOutput = ""
			m.Pages.Containers.LogsContainer = ""
			m.Pages.Containers.LogScroll = 0
			return nil
		}
		return m.runContainerAction(docker.LogsContainerAction)
	case "esc":
		m.Pages.Containers.PendingRemove = false
		m.Pages.Containers.LogsOpen = false
		m.Pages.Containers.LogsOutput = ""
		m.Pages.Containers.LogsContainer = ""
		m.Pages.Containers.LogScroll = 0
		m.Pages.Containers.LastAction = ""
		m.Pages.Containers.LastError = ""
	}

	return nil
}

func (m *Model) moveContainerSelection(delta int) {
	count := len(m.Snapshot.Containers)
	if count == 0 {
		m.Pages.Containers.Selected = 0
		return
	}

	next := m.Pages.Containers.Selected + delta
	if next < 0 {
		next = 0
	}
	if next >= count {
		next = count - 1
	}

	m.Pages.Containers.Selected = next
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LogsOpen = false
	m.Pages.Containers.LogsOutput = ""
	m.Pages.Containers.LogsContainer = ""
	m.Pages.Containers.LogScroll = 0
}

func (m *Model) runContainerAction(action docker.ContainerAction) tea.Cmd {
	if m.Pages.Containers.Busy {
		return nil
	}

	container := m.selectedContainer()
	if container == nil {
		m.Pages.Containers.LastError = "no container selected"
		m.Pages.Containers.LastAction = ""
		return nil
	}

	m.Pages.Containers.Busy = true
	m.Pages.Containers.PendingRemove = false
	m.Pages.Containers.LastAction = ""
	m.Pages.Containers.LastError = ""

	return docker.RunContainerAction(m.Docker, container.Name, action)
}

func (m *Model) selectedContainer() *docker.Container {
	if len(m.Snapshot.Containers) == 0 {
		return nil
	}

	m.clampContainerState()

	return &m.Snapshot.Containers[m.Pages.Containers.Selected]
}

func (m *Model) clampContainerState() {
	count := len(m.Snapshot.Containers)
	if count == 0 {
		m.Pages.Containers.Selected = 0
		m.Pages.Containers.PendingRemove = false
		if m.Pages.Containers.LogsOpen {
			m.Pages.Containers.LogsOpen = false
			m.Pages.Containers.LogsOutput = ""
			m.Pages.Containers.LogsContainer = ""
		}
		return
	}

	if m.Pages.Containers.Selected >= count {
		m.Pages.Containers.Selected = count - 1
	}
	if m.Pages.Containers.Selected < 0 {
		m.Pages.Containers.Selected = 0
	}

	if m.Pages.Containers.LogsOpen && m.Pages.Containers.LogsContainer != "" {
		found := false
		for _, container := range m.Snapshot.Containers {
			if container.Name == m.Pages.Containers.LogsContainer {
				found = true
				break
			}
		}
		if !found {
			m.Pages.Containers.LogsOpen = false
			m.Pages.Containers.LogsOutput = ""
			m.Pages.Containers.LogsContainer = ""
			m.Pages.Containers.LogScroll = 0
		}
	}
}

func (m *Model) applyContainerAction(msg docker.ContainerActionMsg) tea.Cmd {
	m.Pages.Containers.Busy = false

	if msg.Err != "" {
		m.Pages.Containers.LastError = msg.Err
		m.Pages.Containers.LastAction = ""
		return nil
	}

	m.Pages.Containers.LastError = ""

	switch msg.Action {
	case docker.LogsContainerAction:
		m.Pages.Containers.LogsOpen = true
		m.Pages.Containers.LogsContainer = msg.Container
		m.Pages.Containers.LogsOutput = msg.Output
		m.Pages.Containers.LogScroll = 1 << 30
		m.Pages.Containers.LastAction = fmt.Sprintf("loaded logs for %s", msg.Container)
		return nil
	default:
		m.Pages.Containers.LogsOpen = false
		m.Pages.Containers.LogsOutput = ""
		m.Pages.Containers.LogsContainer = ""
		m.Pages.Containers.LogScroll = 0
		m.Pages.Containers.LastAction = fmt.Sprintf("%s %s", msg.Action, msg.Container)
		return docker.Fetch(m.Docker)
	}
}

func footerHelp(m Model) string {
	base := "↑/↓ Pages | q Quit"
	if m.Navigation.CurrentPage() != pages.ContainersPage {
		return base
	}

	help := "↑/↓ Pages | j/k Select | pgup/pgdn Scroll logs | s Start | x Stop | r Restart | d Remove | l Logs | q Quit"

	if m.Pages.Containers.PendingRemove {
		help = "↑/↓ Pages | j/k Select | pgup/pgdn Scroll logs | y Confirm remove | esc Cancel | q Quit"
	}

	if m.Pages.Containers.LogsOpen {
		help = "↑/↓ Pages | j/k Select | pgup/pgdn Scroll logs | s Start | x Stop | r Restart | d Remove | l Reload logs | esc Close logs | q Quit"
	}

	status := containerFooterStatus(m)
	if status == "" {
		return help
	}

	return help + " | " + status
}

func containerFooterStatus(m Model) string {
	if m.Pages.Containers.Busy {
		container := m.selectedContainer()
		if container != nil {
			return "Running container action on " + container.Name
		}

		return "Running container action"
	}

	if m.Pages.Containers.LastError != "" {
		return "Error: " + singleLine(m.Pages.Containers.LastError)
	}

	if m.Pages.Containers.LastAction != "" {
		return "Status: " + m.Pages.Containers.LastAction
	}

	return ""
}

func singleLine(value string) string {
	value = fmt.Sprint(value)
	for i, r := range value {
		if r == '\n' || r == '\r' {
			return value[:i]
		}
	}

	return value
}

func truncateStatus(value string, maxLen int) string {
	value = singleLine(value)
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= maxLen {
		return string(runes)
	}
	if maxLen <= 1 {
		return "…"
	}

	return string(runes[:maxLen-1]) + "…"
}
