package pages

type Page interface {
	Render(width, height int) string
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
