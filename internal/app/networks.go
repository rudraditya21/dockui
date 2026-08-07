package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/docker/network"
	networkpage "github.com/rudraditya21/dockui/internal/pages/network"
	"github.com/rudraditya21/dockui/internal/types"
)

func (m *Model) handleNetworksKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.Pages.Networks.InspectOpen {
		sections := networkpage.InspectSections(m.Pages.Networks.Details)
		switch msg.String() {
		case "j":
			m.Pages.Networks.InspectSection = moveSelection(m.Pages.Networks.InspectSection, len(sections), 1)
			return nil, true
		case "k":
			m.Pages.Networks.InspectSection = moveSelection(m.Pages.Networks.InspectSection, len(sections), -1)
			return nil, true
		case "enter", " ":
			key := components.SelectedDetailSectionKey(sections, m.Pages.Networks.InspectSection)
			m.Pages.Networks.InspectCollapsed = toggleCollapsedSection(m.Pages.Networks.InspectCollapsed, key)
			return nil, true
		case "w":
			if m.Pages.Networks.InspectScroll > 0 {
				m.Pages.Networks.InspectScroll--
			}
			return nil, true
		case "s":
			m.Pages.Networks.InspectScroll++
			return nil, true
		case "i":
			return m.runNetworkAction(network.InspectNetworkAction, ""), true
		case "esc":
			m.clearNetworkInspect()
			return nil, true
		}

		return nil, false
	}

	if m.Pages.Networks.Search.Active {
		m.handleNetworkSearchInput(msg)
		return nil, true
	}

	if m.Pages.Networks.Prompt.Active {
		return m.handleNetworkPromptInput(msg), true
	}

	switch msg.String() {
	case "/":
		m.Pages.Networks.Search.Active = true
		m.clearNetworkFeedback()
		m.clearNetworkInspect()
		m.Pages.Networks.Prompt = networkpage.PromptState{}
		return nil, true
	case "j":
		m.moveNetworkSelection(1)
		return nil, true
	case "k":
		m.moveNetworkSelection(-1)
		return nil, true
	case "n":
		m.startNetworkPrompt(network.CreateNetworkAction)
		return nil, true
	case "f":
		m.Pages.Networks.TypeFilter = networkpage.NextTypeFilter(m.Pages.Networks.TypeFilter)
		m.clearNetworkFeedback()
		m.clearNetworkInspect()
		m.Pages.Networks.Prompt = networkpage.PromptState{}
		m.clampNetworkState()
		return nil, true
	case "o":
		m.Pages.Networks.SortMode = networkpage.NextSortMode(m.Pages.Networks.SortMode)
		m.clearNetworkFeedback()
		m.clearNetworkInspect()
		m.Pages.Networks.Prompt = networkpage.PromptState{}
		m.clampNetworkState()
		return nil, true
	case "c":
		if m.selectedNetworkIsSystem() {
			m.setNetworkActionError("system networks are inspect-only")
			return nil, true
		}
		m.startNetworkPrompt(network.ConnectNetworkAction)
		return nil, true
	case "x":
		if m.selectedNetworkIsSystem() {
			m.setNetworkActionError("system networks are inspect-only")
			return nil, true
		}
		m.startNetworkPrompt(network.DisconnectNetworkAction)
		return nil, true
	case "i":
		return m.runNetworkAction(network.InspectNetworkAction, ""), true
	case "d":
		if m.selectedNetwork() == nil {
			return nil, true
		}
		if m.selectedNetworkIsSystem() {
			m.setNetworkActionError("system networks cannot be removed")
			return nil, true
		}
		m.clearNetworkFeedback()
		m.Pages.Networks.PendingRemove = true
		return nil, true
	case "y":
		if !m.Pages.Networks.PendingRemove {
			return nil, true
		}
		m.Pages.Networks.PendingRemove = false
		return m.runNetworkAction(network.RemoveNetworkAction, ""), true
	case "esc":
		m.clearNetworkFeedback()
		m.clearNetworkInspect()
		m.Pages.Networks.Search.Query = ""
		m.Pages.Networks.TypeFilter = ""
		m.Pages.Networks.Prompt = networkpage.PromptState{}
		m.clampNetworkState()
		return nil, true
	}

	return nil, false
}

func (m *Model) handleNetworkSearchInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Networks.Search.Active = false
		m.Pages.Networks.Search.Query = ""
		m.clearNetworkFeedback()
		m.clearNetworkInspect()
		m.clampNetworkState()
	case tea.KeyEnter:
		m.Pages.Networks.Search.Active = false
		m.clampNetworkState()
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Networks.Search.Query)
		if len(query) > 0 {
			m.Pages.Networks.Search.Query = string(query[:len(query)-1])
		}
		m.clearNetworkFeedback()
		m.clearNetworkInspect()
		m.clampNetworkState()
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Networks.Search.Query += searchInputText(msg)
		m.clearNetworkFeedback()
		m.clearNetworkInspect()
		m.clampNetworkState()
	}
}

func (m *Model) handleNetworkPromptInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.Type {
	case tea.KeyEsc:
		m.Pages.Networks.Prompt = networkpage.PromptState{}
		return nil
	case tea.KeyEnter:
		value := strings.TrimSpace(m.Pages.Networks.Prompt.Value)
		action := m.Pages.Networks.Prompt.Action
		if value == "" {
			m.setNetworkActionError("input cannot be empty")
			return nil
		}

		m.Pages.Networks.Prompt = networkpage.PromptState{}
		return m.runNetworkAction(action, value)
	case tea.KeyBackspace, tea.KeyDelete:
		query := []rune(m.Pages.Networks.Prompt.Value)
		if len(query) > 0 {
			m.Pages.Networks.Prompt.Value = string(query[:len(query)-1])
		}
	case tea.KeyRunes, tea.KeySpace:
		m.Pages.Networks.Prompt.Value += searchInputText(msg)
	}

	return nil
}

func (m *Model) moveNetworkSelection(delta int) {
	count := len(networkpage.FilteredNetworks(m.Snapshot.Networks, m.Pages.Networks))
	m.Pages.Networks.Selected = moveSelection(m.Pages.Networks.Selected, count, delta)
	m.Pages.Networks.PendingRemove = false
	m.clearNetworkInspect()
}

func (m *Model) runNetworkAction(action network.NetworkAction, target string) tea.Cmd {
	if m.Pages.Networks.Busy {
		return nil
	}

	networkName := ""
	if action != network.CreateNetworkAction {
		selected := m.selectedNetwork()
		if selected == nil {
			m.setNetworkActionError("no network selected")
			return nil
		}
		networkName = selected.Name
	}

	m.Pages.Networks.Busy = true
	m.Pages.Networks.PendingRemove = false
	m.Pages.Networks.LastAction = ""
	m.Pages.Networks.LastError = ""

	if action == network.InspectNetworkAction {
		return network.RunNetworkInspect(m.Docker.Networks(), networkName)
	}

	return network.RunNetworkAction(m.Docker.Networks(), networkName, target, action)
}
func (m *Model) selectedNetwork() *types.Network {
	networks := networkpage.FilteredNetworks(m.Snapshot.Networks, m.Pages.Networks)
	if len(networks) == 0 {
		return nil
	}

	m.clampNetworkState()
	return &networks[m.Pages.Networks.Selected]
}

func (m *Model) clampNetworkState() {
	networks := networkpage.FilteredNetworks(m.Snapshot.Networks, m.Pages.Networks)
	count := len(networks)
	m.Pages.Networks.Selected = clampSelection(m.Pages.Networks.Selected, count)
	if count == 0 {
		m.Pages.Networks.PendingRemove = false
		if m.Pages.Networks.InspectOpen {
			m.clearNetworkInspect()
		}
		return
	}

	if m.Pages.Networks.InspectOpen && m.Pages.Networks.InspectNetwork != "" {
		found := false
		for _, network := range networks {
			if network.Name == m.Pages.Networks.InspectNetwork {
				found = true
				break
			}
		}
		if !found {
			m.clearNetworkInspect()
		}
	}
}

func (m *Model) applyNetworkAction(msg network.NetworkActionMsg) tea.Cmd {
	m.Pages.Networks.Busy = false

	if msg.Err != "" {
		m.setNetworkActionError(msg.Err)
		if msg.Action != network.InspectNetworkAction {
			return docker.Fetch(m.Docker)
		}
		return nil
	}

	m.applyNetworkActionSuccess(msg)
	if msg.Action != network.InspectNetworkAction {
		return docker.Fetch(m.Docker)
	}

	return nil
}

func (m *Model) startNetworkPrompt(action network.NetworkAction) {
	if action != network.CreateNetworkAction && m.selectedNetwork() == nil {
		m.setNetworkActionError("no network selected")
		return
	}

	m.clearNetworkFeedback()
	m.Pages.Networks.Search.Active = false
	m.Pages.Networks.Prompt = networkpage.PromptState{
		Active: true,
		Action: action,
	}
}

func (m *Model) selectedNetworkIsSystem() bool {
	network := m.selectedNetwork()
	if network == nil {
		return false
	}

	return networkpage.IsSystemNetwork(*network)
}
