package image

import (
	"fmt"
	"strings"

	dockershared "github.com/rudraditya21/dockui/internal/docker/shared"
)

type ImageAction string

const (
	RemoveImageAction      ImageAction = "remove"
	PruneImageAction       ImageAction = "prune"
	PruneUnusedImageAction ImageAction = "prune-unused"
	InspectImageAction     ImageAction = "inspect"
	HistoryImageAction     ImageAction = "history"
	TagImageAction         ImageAction = "tag"
)

func (s *Service) RunImageAction(image string, action ImageAction) (string, string) {
	return s.RunImageActionWithTarget(image, "", action)
}

func (s *Service) RunImageActionWithTarget(image, target string, action ImageAction) (string, string) {
	switch action {
	case RemoveImageAction:
		return dockershared.RunContainerMutation("rmi", "-f", image)
	case PruneImageAction:
		if _, err := dockershared.RunContainerMutation("image", "prune", "-f"); err != "" {
			return "", err
		}
		return "pruned dangling images", ""
	case PruneUnusedImageAction:
		if _, err := dockershared.RunContainerMutation("image", "prune", "-a", "-f"); err != "" {
			return "", err
		}
		return "pruned unused images", ""
	case TagImageAction:
		target = strings.TrimSpace(target)
		if target == "" {
			return "", "tag target cannot be empty"
		}
		return dockershared.RunContainerMutation("image", "tag", image, target)
	case InspectImageAction:
		details, err := s.RunImageInspect(image)
		if err != "" {
			return "", err
		}
		if len(details.RepoTags) > 0 {
			return fmt.Sprintf("loaded inspect for %s", details.RepoTags[0]), ""
		}
		return fmt.Sprintf("loaded inspect for %s", image), ""
	case HistoryImageAction:
		if _, err := s.RunImageHistory(image); err != "" {
			return "", err
		}
		return fmt.Sprintf("loaded history for %s", image), ""
	default:
		return "", fmt.Sprintf("unsupported image action: %s", action)
	}
}

func (s *Service) RunBulkImageAction(images []string, action ImageAction) (string, string) {
	switch action {
	case RemoveImageAction:
		return dockershared.RunBulkAction("image", images, string(action), func(image string) (string, string) {
			return s.RunImageAction(image, action)
		})
	default:
		return "", fmt.Sprintf("unsupported bulk image action: %s", action)
	}
}
