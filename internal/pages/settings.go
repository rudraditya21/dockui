package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Settings struct{}

func (Settings) Render(width, height int, snapshot docker.Snapshot, state State) string {
	if !state.System.DockerLoaded {
		return renderStatePage(
			"Settings",
			"Connecting to Docker",
			"Waiting for Docker connection details and daemon status.",
			width,
		)
	}

	var b strings.Builder

	b.WriteString(section("Settings", width))
	b.WriteString(fmt.Sprintf("Docker Engine : %s\n", connectionStatus(snapshot.Info.Connected)))
	b.WriteString(fmt.Sprintf("Context       : %s\n", fallbackText(snapshot.Info.Context, "unknown")))
	b.WriteString(fmt.Sprintf("Client        : %s\n", fallbackText(snapshot.Info.ClientVersion, "unknown")))
	b.WriteString(fmt.Sprintf("Server        : %s\n", fallbackText(snapshot.Info.ServerVersion, "unavailable")))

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
