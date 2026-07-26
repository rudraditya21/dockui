package container

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func RenderExec(width, height int, selected docker.Container, state State) string {
	lines := execLines(state.ExecOutput)
	innerWidth := components.MaxInt(12, width-4)
	visible := components.MaxInt(6, height-8)
	start, end := execWindow(len(lines), state.ExecScroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))

	content.WriteString(titleStyle.Render("Container Exec"))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", components.MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(truncateLine(execMeta(selected, start, end, len(lines), state), innerWidth)))
	content.WriteString("\n\n")
	content.WriteString(metaStyle.Render(truncateLine(execCommandLine(state), innerWidth)))
	content.WriteString("\n")
	if state.ExecPrompt.Active {
		content.WriteString(hintStyle.Render(truncateLine("Editing command. Press enter to run.", innerWidth)))
		content.WriteString("\n")
	}
	content.WriteString("\n")

	if len(lines) == 0 {
		if state.ExecPrompt.Active || strings.TrimSpace(state.ExecCommand) == "" {
			content.WriteString("Enter a command to run inside the selected container.\n")
		} else {
			content.WriteString("No command output.\n")
		}
	} else {
		if start > 0 {
			content.WriteString(hintStyle.Render("... more above ..."))
			content.WriteString("\n")
		}
		for _, line := range lines[start:end] {
			content.WriteString(truncateLine(line, innerWidth))
			content.WriteString("\n")
		}
		if end < len(lines) {
			content.WriteString(hintStyle.Render("... more below ..."))
			content.WriteString("\n")
		}
	}

	return components.TrimBlock(content.String(), height)
}

func execLines(output string) []string {
	if strings.TrimSpace(output) == "" {
		return nil
	}

	return strings.Split(strings.TrimRight(output, "\n"), "\n")
}

func execWindow(total, offset, visible int) (int, int) {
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

func execMeta(selected docker.Container, start, end, total int, state State) string {
	rangeText := "no output"
	if total > 0 {
		rangeText = fmt.Sprintf("%d-%d/%d", start+1, end, total)
	}

	editText := "off"
	if state.ExecPrompt.Active {
		editText = "on"
	}

	return fmt.Sprintf(
		"%s | id=%s | state=%s | edit=%s | [e] edit [enter] command [r] rerun [c] clear [w/s] scroll [esc] close | %s",
		selected.Name,
		ShortID(selected.ID),
		StateLabel(selected),
		editText,
		rangeText,
	)
}

func execCommandLine(state State) string {
	command := state.ExecCommand
	if state.ExecPrompt.Active {
		command = state.ExecPrompt.Value
	}
	command = strings.TrimSpace(command)
	if command == "" {
		command = "-"
	}

	return "Command: " + command
}
