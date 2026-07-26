package components

import "strings"

func WriteTable(builder *strings.Builder, width int, headers []string, rows [][]string) {
	headerLine := strings.Join(headers, " | ")
	builder.WriteString(ClipLine(headerLine, width))
	builder.WriteString("\n")
	builder.WriteString(strings.Repeat("-", MinInt(width, len([]rune(headerLine)))))
	builder.WriteString("\n")

	for _, row := range rows {
		builder.WriteString(ClipLine(strings.Join(row, " | "), width))
		builder.WriteString("\n")
	}
}

func WriteWindowMarkers(builder *strings.Builder, width, start, end, total int) {
	if start > 0 {
		builder.WriteString(ClipLine("... more above ...", width))
		builder.WriteString("\n")
	}
	if end < total {
		builder.WriteString(ClipLine("... more below ...", width))
		builder.WriteString("\n")
	}
}
