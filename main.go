package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

const sidebarWidth = 24

var (
	headerStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#2563EB")).
			Foreground(lipgloss.Color("#FFFFFF")).
			Bold(true).
			Padding(0, 1)

	sidebarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#1E293B")).
			Foreground(lipgloss.Color("#E2E8F0")).
			Padding(1, 1)

	contentStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#0F172A")).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(1, 2)

	footerStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#334155")).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color("#2563EB")).
				Bold(true).
				PaddingLeft(1)

	itemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CBD5E1")).
			PaddingLeft(1)
)

type SidebarItem struct {
	Title string
}

type model struct {
	width  int
	height int

	items    []SidebarItem
	selected int

	cpuUsage    float64
	memoryUsed  uint64
	memoryTotal uint64
}

type statsMsg struct {
	cpu      float64
	memUsed  uint64
	memTotal uint64
}

func fetchStats() tea.Cmd {
	return func() tea.Msg {
		cpu, _ := cpu.Percent(0, false)
		mem, _ := mem.VirtualMemory()
		return statsMsg{
			cpu:      cpu[0],
			memUsed:  mem.Used,
			memTotal: mem.Total,
		}
	}
}

func initialModel() model {
	return model{
		items: []SidebarItem{
			{"Containers"},
			{"Images"},
			{"Volumes"},
			{"Networks"},
			{"Compose"},
			{"Settings"},
		},
	}
}

func statsTick() tea.Cmd {
	return tea.Tick(
		time.Second*2,
		func(time.Time) tea.Msg {
			return fetchStats()()
		},
	)
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		fetchStats(), statsTick(),
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case statsMsg:
		m.cpuUsage = msg.cpu
		m.memoryUsed = msg.memUsed
		m.memoryTotal = msg.memTotal
		return m, statsTick()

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

	memUsedGB := float64(m.memoryUsed) / 1024 / 1024 / 1024
	memTotalGB := float64(m.memoryTotal) / 1024 / 1024 / 1024

	return headerStyle.
		Width(m.width).
		Render(
			fmt.Sprintf(
				"Docker Dashboard    CPU %.1f%%   RAM %.1f/%.1f GB",
				m.cpuUsage,
				memUsedGB,
				memTotalGB,
			),
		)
}

func (m model) View() string {

	if m.width == 0 || m.height == 0 {
		return ""
	}

	header := m.header()

	footer := footerStyle.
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
				selectedItemStyle.Render("> " + item.Title),
			)
		} else {
			sidebarBuilder.WriteString(
				itemStyle.Render("  " + item.Title),
			)
		}

		sidebarBuilder.WriteRune('\n')
	}

	sidebar := sidebarStyle.
		Width(sidebarWidth).
		Height(bodyHeight).
		Render(sidebarBuilder.String())

	// Main content

	contentWidth := m.width - sidebarWidth

	page := renderPage(
		m.items[m.selected].Title,
		contentWidth,
		bodyHeight,
	)

	content := contentStyle.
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

// Page router

func renderPage(page string, width, height int) string {

	switch page {

	case "Containers":
		return containersPage(width, height)

	case "Images":
		return imagesPage(width, height)

	case "Volumes":
		return volumesPage(width, height)

	case "Networks":
		return networksPage(width, height)

	case "Compose":
		return composePage(width, height)

	case "Settings":
		return settingsPage(width, height)

	default:
		return "Unknown page"
	}
}

// Individual page components

func containersPage(width, height int) string {

	var b strings.Builder

	b.WriteString("Containers\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("Running Containers: 5\n\n")

	b.WriteString("NAME              STATUS\n")
	b.WriteString("------------------------------\n")
	b.WriteString("nginx             Running\n")
	b.WriteString("redis             Running\n")
	b.WriteString("postgres          Running\n")
	b.WriteString("backend           Running\n")
	b.WriteString("frontend          Running\n")

	return b.String()
}

func imagesPage(width, height int) string {

	var b strings.Builder

	b.WriteString("Images\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("ubuntu:22.04\n")
	b.WriteString("golang:1.24\n")
	b.WriteString("redis:latest\n")
	b.WriteString("nginx:latest\n")

	return b.String()
}

func volumesPage(width, height int) string {

	var b strings.Builder

	b.WriteString("Volumes\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("postgres-data\n")
	b.WriteString("redis-data\n")
	b.WriteString("application-storage\n")

	return b.String()
}

func networksPage(width, height int) string {

	var b strings.Builder

	b.WriteString("Networks\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("bridge\n")
	b.WriteString("host\n")
	b.WriteString("none\n")
	b.WriteString("backend-network\n")

	return b.String()
}

func composePage(width, height int) string {

	var b strings.Builder

	b.WriteString("Docker Compose\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("Projects\n\n")
	b.WriteString("web-app\n")
	b.WriteString("monitoring\n")
	b.WriteString("redis-cluster\n")

	return b.String()
}

func settingsPage(width, height int) string {

	var b strings.Builder

	b.WriteString("Settings\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("Docker Engine : Connected\n")
	b.WriteString("Context       : default\n")
	b.WriteString("Version       : 28.x\n")
	b.WriteString("Theme         : Dark\n")

	return b.String()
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
