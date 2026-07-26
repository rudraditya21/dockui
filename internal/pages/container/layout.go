package container

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func StateLabel(container docker.Container) string {
	status := strings.ToLower(strings.TrimSpace(container.Status))
	state := strings.ToLower(strings.TrimSpace(container.State))

	switch {
	case strings.Contains(status, "unhealthy"):
		return "unhealthy"
	case strings.Contains(status, "healthy"):
		return "healthy"
	case state != "":
		return state
	case strings.Contains(status, "up"):
		return "running"
	case strings.Contains(status, "exited"):
		return "exited"
	case strings.Contains(status, "created"):
		return "created"
	case strings.Contains(status, "paused"):
		return "paused"
	case strings.Contains(status, "restarting"):
		return "restarting"
	default:
		return "unknown"
	}
}

func StateBadge(state string, width int) string {
	value := components.Fit(strings.ToUpper(state), width)

	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#22C55E")).
			Bold(true).
			Render(value)
	case "healthy":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#052E16")).
			Background(lipgloss.Color("#86EFAC")).
			Bold(true).
			Render(value)
	case "unhealthy":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF7ED")).
			Background(lipgloss.Color("#DC2626")).
			Bold(true).
			Render(value)
	case "exited", "stopped", "dead":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF7ED")).
			Background(lipgloss.Color("#EF4444")).
			Bold(true).
			Render(value)
	case "paused":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#451A03")).
			Background(lipgloss.Color("#F59E0B")).
			Bold(true).
			Render(value)
	case "restarting", "created":
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#082F49")).
			Background(lipgloss.Color("#38BDF8")).
			Bold(true).
			Render(value)
	default:
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			Background(lipgloss.Color("#475569")).
			Bold(true).
			Render(value)
	}
}

func ShortID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}

func FormatPID(pid int) string {
	if pid <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", pid)
}

func ListRows(height, total int) int {
	rows := (height*3)/4 - 7
	if rows < 4 {
		rows = 4
	}
	if rows > total {
		rows = total
	}

	return rows
}

func RenderBottomArea(width, height int, containerError, actionError string) string {
	return components.RenderBottomErrorArea(width, height, "Container Error", actionError, containerError)
}
