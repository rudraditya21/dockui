package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	constants "github.com/rudraditya21/dockui/internal/contants"
	"github.com/rudraditya21/dockui/internal/metrics"
	"github.com/rudraditya21/dockui/internal/pages"
	"github.com/rudraditya21/dockui/internal/styles"
)

type SidebarItem struct {
	Title string
	Page  pages.ID
}

type model struct {
	width  int
	height int

	items    []SidebarItem
	selected int

	Metrics *metrics.Service
	Stats   metrics.Stats
}

func initialModel() model {
	return model{
		Metrics: metrics.NewService(),
		items: []SidebarItem{
			{"Containers", pages.ContainersPage},
			{"Images", pages.ImagesPage},
			{"Volumes", pages.VolumesPage},
			{"Networks", pages.NetworksPage},
			{"Compose", pages.ComposePage},
			{"Settings", pages.SettingsPage},
		},
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		metrics.Fetch(m.Metrics),
		metrics.Tick(m.Metrics, constants.RefreshInterval),
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case metrics.StatsMsg:
		if msg.Err == nil {
			m.Stats = msg.Stats
		}
		return m, metrics.Tick(m.Metrics, constants.RefreshInterval)

	case tea.KeyMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up":
			if m.selected > 0 {
				m.selected--
			}

		case "down":
			if m.selected < len(m.items)-1 {
				m.selected++
			}

		case "home":
			m.selected = 0

		case "end":
			m.selected = len(m.items) - 1
		}
	}

	return m, nil
}

func (m model) header() string {

	return styles.Header.
		Width(m.width).
		Render(
			fmt.Sprintf(
				"Docker Dashboard    CPU %.1f%%   RAM %.1f/%.1f GB",
				m.Stats.CPU,
				m.Stats.Memory.UsedGB(),
				m.Stats.Memory.TotalGB(),
			),
		)
}

func (m model) View() string {

	if m.width == 0 || m.height == 0 {
		return ""
	}

	header := m.header()

	footer := styles.Footer.
		Width(m.width).
		Render("↑/↓ Navigate | q Quit")

	headerHeight := lipgloss.Height(header)
	footerHeight := lipgloss.Height(footer)

	bodyHeight := m.height - headerHeight - footerHeight

	// Sidebar

	var sidebarBuilder strings.Builder

	sidebarBuilder.WriteString("Navigation\n\n")

	for i, item := range m.items {

		if i == m.selected {
			sidebarBuilder.WriteString(
				styles.SelectedItem.Render("> " + item.Title),
			)
		} else {
			sidebarBuilder.WriteString(
				styles.Item.Render("  " + item.Title),
			)
		}

		sidebarBuilder.WriteRune('\n')
	}

	sidebar := styles.Sidebar.
		Width(constants.SidebarWidth).
		Height(bodyHeight).
		Render(sidebarBuilder.String())

	// Main content

	contentWidth := m.width - constants.SidebarWidth

	page := pages.Render(
		m.items[m.selected].Page,
		contentWidth,
		bodyHeight,
	)

	content := styles.Content.
		Width(contentWidth).
		Height(bodyHeight).
		Render(page)

	body := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		content,
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		body,
		footer,
	)
}

func main() {

	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		panic(err)
	}
}
