package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	"github.com/rudraditya21/dockui/internal/docker"
)

func firstError(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}

	return strings.TrimSpace(fallback)
}

func disconnected(snapshot docker.Snapshot) bool {
	return !snapshot.Info.Connected && strings.TrimSpace(snapshot.Errors.General) != ""
}

func collectionPageState(
	title string,
	resourceLabel string,
	width int,
	state State,
	snapshot docker.Snapshot,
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
		body := "Docker Desktop or the Docker daemon is not reachable in the current context."
		if err := strings.TrimSpace(snapshot.Errors.General); err != "" {
			body += "\n\nLast error:\n" + err
		}

		return components.RenderStatePage(title, "Docker Unavailable", body, width), true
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
