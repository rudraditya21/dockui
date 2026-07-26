package pages

import "strings"

type Networks struct{}

func (Networks) Render(width, height int) string {
	var b strings.Builder

	b.WriteString("Networks\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("bridge\n")
	b.WriteString("host\n")
	b.WriteString("none\n")
	b.WriteString("backend-network\n")

	return b.String()
}
