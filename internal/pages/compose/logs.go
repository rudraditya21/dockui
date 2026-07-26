package compose

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderLogs(width, height int, selected docker.Project, state State) string {
	logLines := composeLogLines(state.LogsOutput)
	innerWidth := components.MaxInt(12, width-4)
	visible := components.MaxInt(6, height-8)
	logStart, logEnd := composeLogWindow(len(logLines), state.LogScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Compose Logs"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", components.MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(components.ClipLine(composeLogsMeta(selected, logStart, logEnd, len(logLines), state), innerWidth)))
	content.WriteString("\n\n")

	if len(logLines) == 0 {
		content.WriteString("No log output.\n")
	} else {
		if logStart > 0 {
			content.WriteString(hintStyle.Render("... older above ..."))
			content.WriteString("\n")
		}
		for _, line := range logLines[logStart:logEnd] {
			content.WriteString(components.ClipLine(line, innerWidth))
			content.WriteString("\n")
		}
		if logEnd < len(logLines) {
			content.WriteString(hintStyle.Render("... newer below ..."))
			content.WriteString("\n")
		}
	}

	return components.TrimBlock(content.String(), height)
}

func composeLogLines(output string) []string {
	if strings.TrimSpace(output) == "" {
		return nil
	}

	return strings.Split(strings.TrimRight(output, "\n"), "\n")
}

func composeLogWindow(total, offset, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible <= 0 || visible >= total {
		return 0, total
	}

	maxStart := total - visible
	start := offset
	if start < 0 {
		start = 0
	}
	if start > maxStart {
		start = maxStart
	}

	return start, start + visible
}

func composeLogsMeta(selected docker.Project, logStart, logEnd, total int, state State) string {
	rangeText := "no output"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", logStart+1, logEnd, total)
	}

	return fmt.Sprintf(
		"%s | status=%s | tail=%d | %s",
		selected.Name,
		components.FallbackText(selected.Status, "-"),
		logTailSize(state),
		rangeText,
	)
}

func logTailSize(state State) int {
	if state.LogTailLines > 0 {
		return state.LogTailLines
	}

	return 200
}
