package pages

import "strings"

type Volumes struct{}

func (Volumes) Render(width, height int) string {
	var b strings.Builder

	b.WriteString("Volumes\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("postgres-data\n")
	b.WriteString("redis-data\n")
	b.WriteString("application-storage\n")

	return b.String()
}
