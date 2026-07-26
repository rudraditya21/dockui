package pages

import "strings"

func writeTable(builder *strings.Builder, width int, headers []string, rows [][]string) {
	headerLine := strings.Join(headers, " | ")
	builder.WriteString(clipLine(headerLine, width))
	builder.WriteString("\n")
	builder.WriteString(strings.Repeat("-", minInt(width, len([]rune(headerLine)))))
	builder.WriteString("\n")

	for _, row := range rows {
		builder.WriteString(clipLine(strings.Join(row, " | "), width))
		builder.WriteString("\n")
	}
}

func writeWindowMarkers(builder *strings.Builder, width, start, end, total int) {
	if start > 0 {
		builder.WriteString(clipLine("... more above ...", width))
		builder.WriteString("\n")
	}
	if end < total {
		builder.WriteString(clipLine("... more below ...", width))
		builder.WriteString("\n")
	}
}
