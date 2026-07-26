package pages

import "github.com/rudraditya21/dockui/internal/docker"

var registry = map[ID]Page{
	ContainersPage: Containers{},
	ImagesPage:     Images{},
	VolumesPage:    Volumes{},
	NetworksPage:   Networks{},
	ComposePage:    Compose{},
	SettingsPage:   Settings{},
}

func Render(id ID, width, height int, snapshot docker.Snapshot, state State) string {
	if page, ok := registry[id]; ok {
		return page.Render(width, height, snapshot, state)
	}

	return "Unknown page"
}
