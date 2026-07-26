package pages

import "strings"

type Images struct{}

func (Images) Render(width, height int) string {
	var b strings.Builder

	b.WriteString("Images\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("ubuntu:22.04\n")
	b.WriteString("golang:1.24\n")
	b.WriteString("redis:latest\n")
	b.WriteString("nginx:latest\n")

	return b.String()
}
