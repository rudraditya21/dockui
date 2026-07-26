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
	headers := []string{
		fit("REPOSITORY", repoWidth),
		fit("TAG", tagWidth),
		fit("SIZE", sizeWidth),
	}
	rows := make([][]string, 0, len(snapshot.Images))
	for _, image := range snapshot.Images {
		rows = append(rows, []string{
			fit(image.Repository, repoWidth),
			fit(image.Tag, tagWidth),
			fit(image.Size, sizeWidth),
		})
	}
	writeTable(&b, width, headers, rows)

	return b.String()
}
