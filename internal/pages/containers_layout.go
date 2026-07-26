package pages

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func shortID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}

func formatContainerPID(pid int) string {
	if pid <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", pid)
}

func containerWindow(total, selected, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible <= 0 || visible >= total {
		return 0, total
	}

	start := selected - visible/2
	if start < 0 {
		start = 0
	}

	end := start + visible
	if end > total {
		end = total
		start = end - visible
	}

	return start, end
}

func containerListRows(height, total int) int {
	rows := (height*3)/4 - 7
	if rows < 4 {
		rows = 4
	}
	if rows > total {
		rows = total
	}

	return rows
}

func renderContainerBottomArea(width, height int, containerError, actionError string) string {
	message := strings.TrimSpace(actionError)
	if message == "" {
		message = strings.TrimSpace(containerError)
	}
	if message == "" {
		return ""
	}

	availableLines := maxInt(3, height-(height*3)/4)
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Bold(true)
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FCA5A5"))

	lines := []string{
		errorStyle.Render("Container Error"),
		errorStyle.Render(strings.Repeat("-", minInt(width, 24))),
	}

	for _, line := range strings.Split(strings.TrimSpace(message), "\n") {
		lines = append(lines, textStyle.Render(clipLine(line, width)))
	}

	return trimBlock(strings.Join(lines, "\n"), availableLines)
}
