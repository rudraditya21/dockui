package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderBottomErrorArea(width, height int, title, primaryMessage, fallbackMessage string) string {
	message := strings.TrimSpace(primaryMessage)
	if message == "" {
		message = strings.TrimSpace(fallbackMessage)
	}
	if message == "" {
		return ""
	}

	availableLines := MaxInt(3, height-(height*3)/4)
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Bold(true)
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FCA5A5"))

	lines := []string{
		errorStyle.Render(title),
		errorStyle.Render(strings.Repeat("-", MinInt(width, 24))),
	}

	for _, line := range strings.Split(strings.TrimSpace(message), "\n") {
		lines = append(lines, textStyle.Render(ClipLine(line, width)))
	}

	return TrimBlock(strings.Join(lines, "\n"), availableLines)
}
