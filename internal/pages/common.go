package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/types"
)

func firstError(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}

	return strings.TrimSpace(fallback)
}

func disconnected(snapshot types.Snapshot) bool {
	return !snapshot.Info.Connected && strings.TrimSpace(snapshot.Errors.General) != ""
}

func dockerUnavailableMessage(snapshot types.Snapshot) string {
	message := "DockUI cannot connect to Docker. Start Docker Desktop or the Docker daemon, then use `docker context show` to check the current context points to a reachable engine."
	if strings.Contains(strings.ToLower(snapshot.Errors.General), "docker cli not found in path") {
		message = "The Docker CLI was not found in PATH. Install Docker Desktop or the Docker CLI, ensure `docker` is on PATH, and restart DockUI."
	}
	if err := strings.TrimSpace(snapshot.Errors.General); err != "" {
		message += "\n\nLast error:\n" + err
	}
	return message
}

func collectionPageState(
	title string,
	resourceLabel string,
	width int,
	state State,
	snapshot types.Snapshot,
	itemCount int,
	pageErr string,
) (string, bool) {
	if !state.System.DockerLoaded {
		return components.RenderStatePage(
			title,
			"Connecting to Docker",
			fmt.Sprintf("Waiting for the first %s snapshot from the Docker daemon.", strings.ToLower(resourceLabel)),
			width,
		), true
	}

	if disconnected(snapshot) {
		return components.RenderStatePage(title, "Docker Unavailable", dockerUnavailableMessage(snapshot), width), true
	}

	if strings.TrimSpace(pageErr) != "" && itemCount == 0 {
		return components.RenderStatePage(
			title,
			fmt.Sprintf("%s Unavailable", resourceLabel),
			fmt.Sprintf("Docker is connected, but %s could not be loaded right now.\n\nLast error:\n%s", strings.ToLower(resourceLabel), pageErr),
			width,
		), true
	}

	if itemCount == 0 {
		return components.RenderStatePage(
			title,
			fmt.Sprintf("No %s", resourceLabel),
			fmt.Sprintf("Docker is connected, but no %s were found in the current context.", strings.ToLower(resourceLabel)),
			width,
		), true
	}

	return "", false
}
