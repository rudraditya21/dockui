package pages

import "strings"

type Compose struct{}

func (Compose) Render(width, height int) string {

	var b strings.Builder

	b.WriteString("Docker Compose\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("Projects\n\n")
	b.WriteString("web-app\n")
	b.WriteString("monitoring\n")
	b.WriteString("redis-cluster\n")

	return b.String()
}
