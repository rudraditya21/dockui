package pages

import (
	"strings"
)

type Containers struct{}

func (Containers) Render(width, height int) string {
	var b strings.Builder

	b.WriteString("Containers\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("Running Containers: 5\n\n")

	b.WriteString("NAME              STATUS\n")
	b.WriteString("------------------------------\n")
	b.WriteString("nginx             Running\n")
	b.WriteString("redis             Running\n")
	b.WriteString("postgres          Running\n")
	b.WriteString("backend           Running\n")
	b.WriteString("frontend          Running\n")

	return b.String()
}
