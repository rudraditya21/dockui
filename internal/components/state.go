package components

import "strings"

func RenderStatePage(title, heading, body string, width int) string {
	var b strings.Builder
	b.WriteString(Section(title, width))
	b.WriteString(heading)
	b.WriteString("\n\n")
	b.WriteString(body)
	return b.String()
}
