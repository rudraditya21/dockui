package pages

import (
	"github.com/rudraditya21/dockui/internal/docker"
	composepage "github.com/rudraditya21/dockui/internal/pages/compose"
	containerpage "github.com/rudraditya21/dockui/internal/pages/container"
	imagepage "github.com/rudraditya21/dockui/internal/pages/image"
	networkpage "github.com/rudraditya21/dockui/internal/pages/network"
	settingspage "github.com/rudraditya21/dockui/internal/pages/settings"
	volumepage "github.com/rudraditya21/dockui/internal/pages/volume"
)

type pageRenderer func(width, height int, snapshot docker.Snapshot, state State) string

var registry = map[ID]pageRenderer{
	ContainersPage: renderContainersPage,
	ImagesPage:     renderImagesPage,
	VolumesPage:    renderVolumesPage,
	NetworksPage:   renderNetworksPage,
	ComposePage:    renderComposePage,
	SettingsPage:   renderSettingsPage,
}

func Render(id ID, width, height int, snapshot docker.Snapshot, state State) string {
	if render, ok := registry[id]; ok {
		return render(width, height, snapshot, state)
	}

	return "Unknown page"
}

func renderContainersPage(width, height int, snapshot docker.Snapshot, state State) string {
	containerError := firstError(snapshot.Errors.Containers, snapshot.Errors.General)
	if view, handled := collectionPageState("Containers", "Containers", width, state, snapshot, len(snapshot.Containers), containerError); handled {
		return view
	}

	return containerpage.Render(width, height, snapshot, state.Containers)
}

func renderImagesPage(width, height int, snapshot docker.Snapshot, state State) string {
	imageError := firstError(snapshot.Errors.Images, snapshot.Errors.General)
	if view, handled := collectionPageState("Images", "Images", width, state, snapshot, len(snapshot.Images), imageError); handled {
		return view
	}

	return imagepage.Render(width, height, snapshot, state.Images)
}

func renderVolumesPage(width, height int, snapshot docker.Snapshot, state State) string {
	volumeError := firstError(snapshot.Errors.Volumes, snapshot.Errors.General)
	if view, handled := collectionPageState("Volumes", "Volumes", width, state, snapshot, len(snapshot.Volumes), volumeError); handled {
		return view
	}

	return volumepage.Render(width, height, snapshot, state.Volumes, volumeError)
}

func renderNetworksPage(width, height int, snapshot docker.Snapshot, state State) string {
	networkError := firstError(snapshot.Errors.Networks, snapshot.Errors.General)
	if view, handled := collectionPageState("Networks", "Networks", width, state, snapshot, len(snapshot.Networks), networkError); handled {
		return view
	}

	return networkpage.Render(width, snapshot)
}

func renderComposePage(width, height int, snapshot docker.Snapshot, state State) string {
	projectError := firstError(snapshot.Errors.Projects, snapshot.Errors.General)
	if view, handled := collectionPageState("Docker Compose", "Compose Projects", width, state, snapshot, len(snapshot.Projects), projectError); handled {
		return view
	}

	return composepage.Render(width, snapshot)
}

func renderSettingsPage(width, height int, snapshot docker.Snapshot, state State) string {
	return settingspage.Render(width, height, snapshot, state.System.DockerLoaded)
}
