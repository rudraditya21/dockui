package pages

type ID int

const (
	ContainersPage ID = iota
	ImagesPage
	VolumesPage
	NetworksPage
	ComposePage
	SettingsPage
)
