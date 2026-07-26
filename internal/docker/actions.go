package docker

import (
	"fmt"
	"strings"
)

func (s *Service) RunContainerAction(container string, action ContainerAction) (string, string) {
	switch action {
	case StartContainerAction:
		return runContainerMutation("start", container)
	case StopContainerAction:
		return runContainerMutation("stop", container)
	case RestartContainerAction:
		return runContainerMutation("restart", container)
	case RemoveContainerAction:
		return runContainerMutation("rm", "-f", container)
	case LogsContainerAction:
		stdout, stderr, err := runDocker("logs", "--tail", "200", container)
		if err != nil {
			return "", formatCommandError("docker logs", stderr, err)
		}

		return strings.TrimSpace(stdout), ""
	default:
		return "", fmt.Sprintf("unsupported container action: %s", action)
	}
}

func (s *Service) RunBulkContainerAction(containers []string, action ContainerAction) (string, string) {
	switch action {
	case StartContainerAction, StopContainerAction, RestartContainerAction, RemoveContainerAction:
		return runBulkAction("container", containers, string(action), func(container string) (string, string) {
			return s.RunContainerAction(container, action)
		})
	default:
		return "", fmt.Sprintf("unsupported bulk container action: %s", action)
	}
}

func (s *Service) RunImageAction(image string, action ImageAction) (string, string) {
	switch action {
	case RemoveImageAction:
		return runContainerMutation("rmi", "-f", image)
	case PruneImageAction:
		if _, err := runContainerMutation("image", "prune", "-f"); err != "" {
			return "", err
		}
		return "pruned dangling images", ""
	default:
		return "", fmt.Sprintf("unsupported image action: %s", action)
	}
}

func (s *Service) RunBulkImageAction(images []string, action ImageAction) (string, string) {
	switch action {
	case RemoveImageAction:
		return runBulkAction("image", images, string(action), func(image string) (string, string) {
			return s.RunImageAction(image, action)
		})
	default:
		return "", fmt.Sprintf("unsupported bulk image action: %s", action)
	}
}

func (s *Service) RunVolumeAction(volume string, action VolumeAction) (string, string) {
	switch action {
	case RemoveVolumeAction:
		return runContainerMutation("volume", "rm", volume)
	default:
		return "", fmt.Sprintf("unsupported volume action: %s", action)
	}
}

func (s *Service) RunBulkVolumeAction(volumes []string, action VolumeAction) (string, string) {
	switch action {
	case RemoveVolumeAction:
		return runBulkAction("volume", volumes, string(action), func(volume string) (string, string) {
			return s.RunVolumeAction(volume, action)
		})
	default:
		return "", fmt.Sprintf("unsupported bulk volume action: %s", action)
	}
}

func runBulkAction(kind string, targets []string, actionLabel string, run func(target string) (string, string)) (string, string) {
	if len(targets) == 0 {
		return "", fmt.Sprintf("no %s selected", pluralKind(kind, 0))
	}

	failures := make([]string, 0)
	successes := 0

	for _, target := range targets {
		if strings.TrimSpace(target) == "" {
			continue
		}

		if _, err := run(target); err != "" {
			failures = append(failures, fmt.Sprintf("%s: %s", target, singleLine(err)))
			continue
		}

		successes++
	}

	summary := fmt.Sprintf("%s %d/%d %s", actionLabel, successes, len(targets), pluralKind(kind, len(targets)))
	if len(failures) == 0 {
		return summary, ""
	}
	if successes == 0 {
		return "", strings.Join(failures, "\n")
	}

	return summary, strings.Join(failures, "\n")
}

func singleLine(value string) string {
	for i, r := range value {
		if r == '\n' || r == '\r' {
			return value[:i]
		}
	}

	return value
}

func pluralKind(kind string, count int) string {
	if count == 1 {
		return kind
	}

	return kind + "s"
}
