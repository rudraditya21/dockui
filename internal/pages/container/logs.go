package container

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderLogs(width, height int, selected docker.Container, state State) string {
	logLines := []string{}
	if strings.TrimSpace(state.LogsOutput) != "" {
		logLines = strings.Split(strings.TrimRight(state.LogsOutput, "\n"), "\n")
	}

	innerWidth := components.MaxInt(12, width-4)
	visible := components.MaxInt(6, height-8)
	logStart, logEnd := logWindow(len(logLines), state.LogScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Container Logs"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", components.MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(truncateLine(logsMeta(selected, logStart, logEnd, len(logLines)), innerWidth)))
	content.WriteString("\n\n")

	if len(logLines) == 0 {
		content.WriteString("No log output.\n")
	} else {
		if logStart > 0 {
			content.WriteString(hintStyle.Render("... older above ..."))
			content.WriteString("\n")
		}
		for _, line := range logLines[logStart:logEnd] {
			content.WriteString(truncateLine(line, innerWidth))
			content.WriteString("\n")
		}
		if logEnd < len(logLines) {
			content.WriteString(hintStyle.Render("... newer below ..."))
			content.WriteString("\n")
		}
	}

	return components.TrimBlock(content.String(), height)
}

func truncateLine(value string, width int) string {
	value = strings.TrimSpace(value)
	if width <= 0 {
		return ""
	}

	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width == 1 {
		return "…"
	}

	return string(runes[:width-1]) + "…"
}

func logsMeta(selected docker.Container, logStart, logEnd, total int) string {
	rangeText := "no output"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", logStart+1, logEnd, total)
	}

	return fmt.Sprintf(
		"%s | id=%s | state=%s | image=%s | [w] up [s] down [l] reload [esc] close | %s",
		selected.Name,
		ShortID(selected.ID),
		StateLabel(selected),
		selected.Image,
		rangeText,
	)
}

func logWindow(total, offset, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible <= 0 || visible >= total {
		return 0, total
	}

	maxStart := total - visible
	start := offset
	if start > maxStart {
		start = maxStart
	}
	if start < 0 {
		start = 0
	}

	return start, start + visible
}
