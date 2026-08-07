package image

import (
	"github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

func (s *Service) List() ([]types.Image, string) {
	type imageRow struct {
		ID         string `json:"ID"`
		Repository string `json:"Repository"`
		Tag        string `json:"Tag"`
		Size       string `json:"Size"`
	}

	rows, err := shared.DecodeJSONLines[imageRow]("image", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	images := make([]types.Image, 0, len(rows))
	for _, row := range rows {
		images = append(images, types.Image{
			ID:         row.ID,
			Repository: row.Repository,
			Tag:        row.Tag,
			Size:       row.Size,
		})
	}

	return images, ""
}
