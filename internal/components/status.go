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

	availableLines := MaxInt(4, height-(height*3)/4)
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Bold(true)
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FCA5A5"))

	lines := []string{
		errorStyle.Render(title),
		errorStyle.Render(strings.Repeat("-", MaxInt(0, MinInt(width, 24)))),
	}

	messageLines := strings.Split(strings.TrimSpace(message), "\n")
	messageSlots := availableLines - len(lines)
	if len(messageLines) > messageSlots {
		messageSlots--
	}
	for _, line := range messageLines[:MinInt(len(messageLines), messageSlots)] {
		lines = append(lines, textStyle.Render(ClipLine(line, width)))
	}
	if len(messageLines) > messageSlots {
		lines = append(lines, textStyle.Render(ClipLine("... more error details ...", width)))
	}

	return TrimBlock(strings.Join(lines, "\n"), availableLines)
}
