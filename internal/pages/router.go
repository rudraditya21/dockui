package pages

var registry = map[ID]Page{
	ContainersPage: Containers{},
	ImagesPage:     Images{},
	VolumesPage:    Volumes{},
	NetworksPage:   Networks{},
	ComposePage:    Compose{},
	SettingsPage:   Settings{},
}

func Render(id ID, width, height int) string {
	if page, ok := registry[id]; ok {
		return page.Render(width, height)
	}

	return "Unknown page"
}
