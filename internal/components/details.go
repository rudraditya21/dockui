package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type DetailSection struct {
	Key   string
	Title string
	Lines []string
}

type DetailLine struct {
	Text      string
	Header    bool
	Selected  bool
	Collapsed bool
}

func FlattenDetailSections(sections []DetailSection, selected int, collapsed map[string]bool) []DetailLine {
	selected = clampDetailSection(selected, len(sections))
	lines := make([]DetailLine, 0, len(sections)*4)
	for i, section := range sections {
		isCollapsed := collapsed != nil && collapsed[section.Key]
		lines = append(lines, DetailLine{
			Text:      fmt.Sprintf("%s%s %s", sectionPointer(i == selected), sectionMarker(isCollapsed), section.Title),
			Header:    true,
			Selected:  i == selected,
			Collapsed: isCollapsed,
		})
		if isCollapsed {
			continue
		}
		if len(section.Lines) == 0 {
			lines = append(lines, DetailLine{Text: "    -"})
			continue
		}
		for _, line := range section.Lines {
			if strings.TrimSpace(line) == "" {
				lines = append(lines, DetailLine{Text: ""})
				continue
			}
			lines = append(lines, DetailLine{Text: "    " + line})
		}
	}

	return lines
}

func SelectedDetailSectionTitle(sections []DetailSection, selected int) string {
	if len(sections) == 0 {
		return "-"
	}

	return sections[clampDetailSection(selected, len(sections))].Title
}

func SelectedDetailSectionKey(sections []DetailSection, selected int) string {
	if len(sections) == 0 {
		return ""
	}

	return sections[clampDetailSection(selected, len(sections))].Key
}

func RenderDetailLines(title, meta string, width, height, scroll int, lines []DetailLine) string {
	innerWidth := MaxInt(12, width-4)
	visible := MaxInt(6, height-8)
	start, end := DetailWindow(len(lines), scroll, visible)

	var content strings.Builder
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	hintStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	headerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0")).Bold(true)
	selectedHeaderStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E")).Bold(true)
	collapsedHeaderStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Bold(true)

	content.WriteString(titleStyle.Render(title))
	content.WriteString("\n")
	content.WriteString(hintStyle.Render(strings.Repeat("-", MaxInt(12, width-6))))
	content.WriteString("\n")
	content.WriteString(metaStyle.Render(ClipLine(meta, innerWidth)))
	content.WriteString("\n\n")

	if start > 0 {
		content.WriteString(hintStyle.Render("... more above ..."))
		content.WriteString("\n")
	}
	for _, line := range lines[start:end] {
		rendered := line.Text
		if line.Header {
			switch {
			case line.Selected && line.Collapsed:
				rendered = collapsedHeaderStyle.Render(rendered)
			case line.Selected:
				rendered = selectedHeaderStyle.Render(rendered)
			case line.Collapsed:
				rendered = collapsedHeaderStyle.Render(rendered)
			default:
				rendered = headerStyle.Render(rendered)
			}
		}
		content.WriteString(ClipLine(rendered, innerWidth))
		content.WriteString("\n")
	}
	if end < len(lines) {
		content.WriteString(hintStyle.Render("... more below ..."))
		content.WriteString("\n")
	}

	return TrimBlock(content.String(), height)
}

func DetailWindow(total, offset, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible <= 0 || visible >= total {
		return 0, total
	}
	if offset < 0 {
		offset = 0
	}
	maxStart := total - visible
	if offset > maxStart {
		offset = maxStart
	}

	return offset, offset + visible
}

func clampDetailSection(selected, count int) int {
	if count <= 0 {
		return 0
	}
	if selected < 0 {
		return 0
	}
	if selected >= count {
		return count - 1
	}

	return selected
}

func sectionPointer(selected bool) string {
	if selected {
		return "> "
	}

	return "  "
}

func sectionMarker(collapsed bool) string {
	if collapsed {
		return "[+]"
	}

	return "[-]"
}
