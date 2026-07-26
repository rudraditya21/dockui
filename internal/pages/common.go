package pages

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/rudraditya21/dockui/internal/docker"
)

func section(title string, width int) string {
	lineWidth := width - 6
	if lineWidth < 12 {
		lineWidth = 12
	}

	return title + "\n" + strings.Repeat("-", lineWidth) + "\n\n"
}

func fit(value string, width int) string {
	if width <= 0 {
		return ""
	}

	runes := []rune(value)
	if len(runes) > width {
		if width == 1 {
			return "…"
		}
		return string(runes[:width-1]) + "…"
	}

	return value + strings.Repeat(" ", width-len(runes))
}

func pageError(title, message string, width int) string {
	var b strings.Builder

	b.WriteString(section(title, width))
	b.WriteString(message)

	return b.String()
}

func pageEmpty(title, message string, width int) string {
	var b strings.Builder

	b.WriteString(section(title, width))
	b.WriteString(message)

	return b.String()
}

func firstError(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}

	return strings.TrimSpace(fallback)
}

func disconnected(snapshot docker.Snapshot) bool {
	return !snapshot.Info.Connected && strings.TrimSpace(snapshot.Errors.General) != ""
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func fallbackText(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}

func limitLines(value string, maxLines int) string {
	if maxLines <= 0 {
		return ""
	}

	lines := strings.Split(strings.TrimRight(value, "\n"), "\n")
	if len(lines) <= maxLines {
		return strings.Join(lines, "\n")
	}

	return strings.Join(lines[len(lines)-maxLines:], "\n")
}

func accordionLabel(title string, closed bool, hint string) string {
	marker := "[-]"
	if closed {
		marker = "[+]"
	}

	if strings.TrimSpace(hint) == "" {
		return marker + " " + title
	}

	return marker + " " + title + "  " + hint
}

func trimBlock(value string, maxLines int) string {
	if maxLines <= 0 {
		return ""
	}

	lines := strings.Split(strings.TrimRight(value, "\n"), "\n")
	if len(lines) <= maxLines {
		return strings.Join(lines, "\n")
	}

	return strings.Join(lines[:maxLines], "\n")
}

func clipLine(value string, width int) string {
	if width <= 0 {
		return ""
	}

	return ansi.Truncate(value, width, "")
}
