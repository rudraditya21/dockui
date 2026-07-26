package components

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func Section(title string, width int) string {
	lineWidth := width - 6
	if lineWidth < 12 {
		lineWidth = 12
	}

	return title + "\n" + strings.Repeat("-", lineWidth) + "\n\n"
}

func Fit(value string, width int) string {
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

func MaxInt(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func MinInt(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func FallbackText(value, fallback string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || strings.EqualFold(trimmed, "null") {
		return fallback
	}

	return trimmed
}

func TrimBlock(value string, maxLines int) string {
	if maxLines <= 0 {
		return ""
	}

	lines := strings.Split(strings.TrimRight(value, "\n"), "\n")
	if len(lines) <= maxLines {
		return strings.Join(lines, "\n")
	}

	return strings.Join(lines[:maxLines], "\n")
}

func ClipLine(value string, width int) string {
	if width <= 0 {
		return ""
	}

	return ansi.Truncate(value, width, "")
}
