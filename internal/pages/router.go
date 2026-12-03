package pages

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/components"
	composepage "github.com/rudraditya21/dockui/internal/pages/compose"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
	imagepage "github.com/rudraditya21/dockui/internal/pages/image"
	networkpage "github.com/rudraditya21/dockui/internal/pages/network"
	settingspage "github.com/rudraditya21/dockui/internal/pages/settings"
	volumepage "github.com/rudraditya21/dockui/internal/pages/volume"
	"github.com/rudraditya21/dockui/internal/types"
)

type pageRenderer func(width, height int, snapshot types.Snapshot, state State) string

var registry = map[ID]pageRenderer{
	ContainersPage: renderContainersPage,
	ImagesPage:     renderImagesPage,
	VolumesPage:    renderVolumesPage,
	NetworksPage:   renderNetworksPage,
	ComposePage:    renderComposePage,
	SettingsPage:   renderSettingsPage,
}

func Render(id ID, width, height int, snapshot types.Snapshot, state State) string {
	if render, ok := registry[id]; ok {
		return render(width, height, snapshot, state)
	}

	return "Unknown page"
}

func renderContainersPage(width, height int, snapshot types.Snapshot, state State) string {
	containerError := firstError(snapshot.Errors.Containers, snapshot.Errors.General)
	if view, handled := collectionPageState("Containers", "Containers", width, state, snapshot, len(snapshot.Containers), containerError); handled {
		return view
	}

	return containerpage.Render(width, height, snapshot, state.Containers)
}

func renderImagesPage(width, height int, snapshot types.Snapshot, state State) string {
	imageError := firstError(snapshot.Errors.Images, snapshot.Errors.General)
	if view, handled := collectionPageState("Images", "Images", width, state, snapshot, len(snapshot.Images), imageError); handled {
		return view
	}

	return imagepage.Render(width, height, snapshot, state.Images)
}

func renderVolumesPage(width, height int, snapshot types.Snapshot, state State) string {
	volumeError := firstError(snapshot.Errors.Volumes, snapshot.Errors.General)
	if view, handled := collectionPageState("Volumes", "Volumes", width, state, snapshot, len(snapshot.Volumes), volumeError); handled {
		return view
	}

	return volumepage.Render(width, height, snapshot, state.Volumes, volumeError)
}

func renderNetworksPage(width, height int, snapshot types.Snapshot, state State) string {
	networkError := firstError(snapshot.Errors.Networks, snapshot.Errors.General)
	if !state.System.DockerLoaded {
		return components.RenderStatePage(
			"Networks",
			"Connecting to Docker",
			"Waiting for the first networks snapshot from the Docker daemon.",
			width,
		)
	}

	if disconnected(snapshot) {
		return components.RenderStatePage("Networks", "Docker Unavailable", dockerUnavailableMessage(snapshot), width)
	}

	if strings.TrimSpace(networkError) != "" && len(snapshot.Networks) == 0 {
		return components.RenderStatePage(
			"Networks",
			"Networks Unavailable",
			"Docker is connected, but networks could not be loaded right now.\n\nLast error:\n"+networkError,
			width,
		)
	}

	return networkpage.Render(width, height, snapshot, state.Networks, networkError)
}

func renderComposePage(width, height int, snapshot types.Snapshot, state State) string {
	projectError := firstError(snapshot.Errors.Projects, snapshot.Errors.General)
	if !state.System.DockerLoaded || disconnected(snapshot) {
		if view, handled := collectionPageState("Docker Compose", "Compose Projects", width, state, snapshot, len(snapshot.Projects), projectError); handled {
			return view
		}
	}
	if len(snapshot.Projects) == 0 && strings.TrimSpace(snapshot.Errors.Projects) != "" {
		body := "Docker Compose projects could not be loaded."
		if detail := strings.TrimSpace(snapshot.System.Compose.Error); detail != "" {
			body += " Install or enable the Docker Compose v2 plugin; other Docker pages remain available without Compose."
			body += "\n\nCompose status:\n" + detail
		} else {
			body += " Check that the Docker Compose v2 plugin is installed and inspect the error below. Other Docker pages remain available without Compose."
		}
		body += "\n\nLast error:\n" + strings.TrimSpace(snapshot.Errors.Projects)
		return components.RenderStatePage("Docker Compose", "Compose Unavailable", body, width)
	}
	if view, handled := collectionPageState("Docker Compose", "Compose Projects", width, state, snapshot, len(snapshot.Projects), projectError); handled {
		return view
	}

	return composepage.Render(width, height, snapshot, state.Compose, projectError)
}

func renderSettingsPage(width, height int, snapshot types.Snapshot, state State) string {
	if !state.System.DockerLoaded {
		return components.RenderStatePage(
			"System",
			"Connecting to Docker",
			"Waiting for Docker daemon details, disk usage, and feature availability.",
			width,
		)
	}

	if disconnected(snapshot) {
		return components.RenderStatePage("System", "Docker Unavailable", dockerUnavailableMessage(snapshot), width)
	}

	return settingspage.Render(width, height, snapshot, state.System)
}
