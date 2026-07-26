package image

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/docker"
)

func FilteredImages(images []docker.Image, state State) []docker.Image {
	query := strings.ToLower(strings.TrimSpace(state.Search.Query))
	if query == "" {
		return images
	}

	filtered := make([]docker.Image, 0, len(images))
	for _, image := range images {
		if matchesQuery(image, query) {
			filtered = append(filtered, image)
		}
	}

	return filtered
}

func FilterSummary(state State) string {
	if query := strings.TrimSpace(state.Search.Query); query != "" {
		return "Search: " + query
	}

	return "Search: none"
}

func matchesQuery(image docker.Image, query string) bool {
	fields := []string{
		image.Repository,
		image.Tag,
		image.ID,
	}

	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}

	return false
}
