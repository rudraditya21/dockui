package pages

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
)

func section(title string, width int) string {
	return components.Section(title, width)
}

func fit(value string, width int) string {
	return components.Fit(value, width)
}

func maxInt(a, b int) int {
	return components.MaxInt(a, b)
}

func minInt(a, b int) int {
	return components.MinInt(a, b)
}

func fallbackText(value, fallback string) string {
	return components.FallbackText(value, fallback)
}

func trimBlock(value string, maxLines int) string {
	return components.TrimBlock(value, maxLines)
}

func clipLine(value string, width int) string {
	return components.ClipLine(value, width)
}

func writeTable(builder *strings.Builder, width int, headers []string, rows [][]string) {
	components.WriteTable(builder, width, headers, rows)
}

func writeWindowMarkers(builder *strings.Builder, width, start, end, total int) {
	components.WriteWindowMarkers(builder, width, start, end, total)
}

func renderBottomErrorArea(width, height int, title, primaryMessage, fallbackMessage string) string {
	return components.RenderBottomErrorArea(width, height, title, primaryMessage, fallbackMessage)
}

func renderStatePage(title, heading, body string, width int) string {
	return components.RenderStatePage(title, heading, body, width)
}
