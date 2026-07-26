package pages

import (
	"fmt"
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
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || strings.EqualFold(trimmed, "null") {
		return fallback
	}

	return trimmed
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

func renderStatePage(title, heading, body string, width int) string {
	var b strings.Builder
	b.WriteString(section(title, width))
	b.WriteString(heading)
	b.WriteString("\n\n")
	b.WriteString(body)
	return b.String()
}

func collectionPageState(
	title string,
	resourceLabel string,
	width int,
	state State,
	snapshot docker.Snapshot,
	itemCount int,
	pageErr string,
) (string, bool) {
	if !state.System.DockerLoaded {
		return renderStatePage(
			title,
			"Connecting to Docker",
			fmt.Sprintf("Waiting for the first %s snapshot from the Docker daemon.", strings.ToLower(resourceLabel)),
			width,
		), true
	}

	if disconnected(snapshot) {
		body := "Docker Desktop or the Docker daemon is not reachable in the current context."
		if err := strings.TrimSpace(snapshot.Errors.General); err != "" {
			body += "\n\nLast error:\n" + err
		}

		return renderStatePage(title, "Docker Unavailable", body, width), true
	}

	if strings.TrimSpace(pageErr) != "" && itemCount == 0 {
		return renderStatePage(
			title,
			fmt.Sprintf("%s Unavailable", resourceLabel),
			fmt.Sprintf("Docker is connected, but %s could not be loaded right now.\n\nLast error:\n%s", strings.ToLower(resourceLabel), pageErr),
			width,
		), true
	}

	if itemCount == 0 {
		return renderStatePage(
			title,
			fmt.Sprintf("No %s", resourceLabel),
			fmt.Sprintf("Docker is connected, but no %s were found in the current context.", strings.ToLower(resourceLabel)),
			width,
		), true
	}

	return "", false
}
