package pages

import "github.com/rudraditya21/dockui/internal/docker"

type Page interface {
	Render(width, height int, snapshot docker.Snapshot, state State) string
}

type ID int

const (
	ContainersPage ID = iota
	ImagesPage
	VolumesPage
	NetworksPage
	ComposePage
	SettingsPage
)
