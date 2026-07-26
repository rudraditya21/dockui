package navigation

import "github.com/rudraditya21/dockui/internal/pages"

type Navigation struct {
	Items    []Item
	Selected int
}

func New() Navigation {
	return Navigation{
		Items: []Item{
			{
				Title: "Containers",
				Page:  pages.ContainersPage,
			},
			{
				Title: "Images",
				Page:  pages.ImagesPage,
			},
			{
				Title: "Volumes",
				Page:  pages.VolumesPage,
			},
			{
				Title: "Networks",
				Page:  pages.NetworksPage,
			},
			{
				Title: "Compose",
				Page:  pages.ComposePage,
			},
			{
				Title: "Settings",
				Page:  pages.SettingsPage,
			},
		},
	}
}

func (n Navigation) CurrentPage() pages.ID {
	return n.Items[n.Selected].Page
}

func (n *Navigation) MoveUp() {
	if n.Selected > 0 {
		n.Selected--
	}
}

func (n *Navigation) MoveDown() {
	if n.Selected < len(n.Items)-1 {
		n.Selected++
	}
}

func (n *Navigation) Home() {
	n.Selected = 0
}
