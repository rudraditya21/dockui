package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Settings struct{}

func (Settings) Render(width, height int, snapshot docker.Snapshot) string {
	var b strings.Builder

	b.WriteString(section("Settings", width))
	b.WriteString(fmt.Sprintf("Docker Engine : %s\n", connectionStatus(snapshot.Info.Connected)))
	b.WriteString(fmt.Sprintf("Context       : %s\n", fallbackValue(snapshot.Info.Context, "unknown")))
	b.WriteString(fmt.Sprintf("Client        : %s\n", fallbackValue(snapshot.Info.ClientVersion, "unknown")))
	b.WriteString(fmt.Sprintf("Server        : %s\n", fallbackValue(snapshot.Info.ServerVersion, "unavailable")))

	if err := strings.TrimSpace(snapshot.Errors.General); err != "" {
		b.WriteString("\n")
		b.WriteString("Last Error\n")
		b.WriteString(err)
	}

	return b.String()
}

func connectionStatus(connected bool) string {
	if connected {
		return "Connected"
	}

	return "Disconnected"
}

func fallbackValue(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}
