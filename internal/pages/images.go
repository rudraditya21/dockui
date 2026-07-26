package pages

import (
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

type Images struct{}

func (Images) Render(width, height int, snapshot docker.Snapshot, state State) string {
	if err := firstError(snapshot.Errors.Images, snapshot.Errors.General); err != "" {
		return pageError("Images", err, width)
	}

	if len(snapshot.Images) == 0 {
		return pageEmpty("Images", "No images found.", width)
	}

	var b strings.Builder

	repoWidth := 24
	tagWidth := 18
	sizeWidth := maxInt(10, width-repoWidth-tagWidth-8)

	b.WriteString(section("Images", width))
	b.WriteString(fmt.Sprintf("Total Images: %d\n\n", len(snapshot.Images)))
	b.WriteString(
		fmt.Sprintf(
			"%s %s %s\n",
			fit("REPOSITORY", repoWidth),
			fit("TAG", tagWidth),
			fit("SIZE", sizeWidth),
		),
	)
	b.WriteString(strings.Repeat("-", minInt(width-2, repoWidth+tagWidth+sizeWidth+2)))
	b.WriteString("\n")

	for _, image := range snapshot.Images {
		b.WriteString(
			fmt.Sprintf(
				"%s %s %s\n",
				fit(image.Repository, repoWidth),
				fit(image.Tag, tagWidth),
				fit(image.Size, sizeWidth),
			),
		)
	}

	return b.String()
}
