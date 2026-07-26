package pages

import "strings"

type Settings struct{}

func (Settings) Render(width, height int) string {
	var b strings.Builder

	b.WriteString("Settings\n")
	b.WriteString(strings.Repeat("-", width-6))
	b.WriteString("\n\n")

	b.WriteString("Docker Engine : Connected\n")
	b.WriteString("Context       : default\n")
	b.WriteString("Version       : 28.x\n")
	b.WriteString("Theme         : Dark\n")

	return b.String()
}
