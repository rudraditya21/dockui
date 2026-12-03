package components

import (
	"fmt"
	"strings"
)

func ConfirmationPrompt(width int, action string, targets []string, impact string) string {
	lines := make([]string, 0, 8)
	lines = appendWrappedConfirmation(lines, "Confirm: "+action, width)
	switch len(targets) {
	case 0:
		lines = appendWrappedConfirmation(lines, "Target: Docker resources in this context", width)
	case 1:
		lines = appendWrappedConfirmation(lines, "Target: "+targets[0], width)
	default:
		lines = append(lines, fmt.Sprintf("Targets (%d):", len(targets)))
		visible := MinInt(len(targets), 3)
		for _, target := range targets[:visible] {
			lines = appendWrappedConfirmation(lines, "  - "+target, width)
		}
		if remaining := len(targets) - visible; remaining > 0 {
			lines = appendWrappedConfirmation(lines, fmt.Sprintf("  ... and %d more marked", remaining), width)
		}
	}
	if strings.TrimSpace(impact) != "" {
		lines = appendWrappedConfirmation(lines, "Impact: "+strings.TrimSpace(impact), width)
	}
	lines = appendWrappedConfirmation(lines, "y confirm | esc cancel", width)

	return strings.Join(lines, "\n")
}

func appendWrappedConfirmation(lines []string, value string, width int) []string {
	if width <= 0 {
		return lines
	}
	line := ""
	for _, word := range strings.Fields(value) {
		if len([]rune(word)) > width {
			if line != "" {
				lines = append(lines, line)
				line = ""
			}
			runes := []rune(word)
			for len(runes) > width {
				lines = append(lines, string(runes[:width]))
				runes = runes[width:]
			}
			line = string(runes)
			continue
		}
		if line == "" {
			line = word
		} else if len([]rune(line))+1+len([]rune(word)) <= width {
			line += " " + word
		} else {
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
