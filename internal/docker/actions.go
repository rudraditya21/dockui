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
		return s.RunContainerLogs(container, ContainerLogsOptions{Tail: 200})
	case InspectContainerAction:
		details, err := s.RunContainerInspect(container)
		if err != "" {
			return "", err
		}

		return fmt.Sprintf("loaded details for %s", details.Name), ""
	case ExecContainerAction:
		return "", "use RunContainerExec for exec commands"
	default:
		return "", fmt.Sprintf("unsupported container action: %s", action)
	}
}

func (s *Service) RunContainerLogs(container string, options ContainerLogsOptions) (string, string) {
	args := []string{"logs", "--tail", fmt.Sprintf("%d", normalizeTail(options.Tail))}
	if options.Timestamps {
		args = append(args, "--timestamps")
	}
	args = append(args, container)

	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return "", formatCommandError("docker logs", stderr, err)
	}

	return strings.TrimRight(stdout, "\n"), ""
}

func (s *Service) RunContainerExec(container, command string) (string, string) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", "exec command cannot be empty"
	}

	stdout, stderr, err := runDocker("exec", container, "sh", "-lc", command)
	if err != nil {
		return "", formatCommandError("docker exec", stderr, err)
	}

	output := strings.TrimRight(stdout, "\n")
	if strings.TrimSpace(output) == "" {
		output = "command completed with no output"
	}

	return output, ""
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

func (s *Service) RunCleanupAction(action CleanupAction) (string, string) {
	switch action {
	case PruneStoppedContainersAction:
		return runCleanupCommand("pruned stopped containers", "container", "prune", "-f")
	case PruneUnusedVolumesAction:
		return runCleanupCommand("pruned unused volumes", "volume", "prune", "-f")
	case PruneUnusedNetworksAction:
		return runCleanupCommand("pruned unused networks", "network", "prune", "-f")
	case PruneBuildCacheAction:
		return runCleanupCommand("pruned dangling build cache", "builder", "prune", "-f")
	default:
		return "", fmt.Sprintf("unsupported cleanup action: %s", action)
	}
}

func (s *Service) RunImageAction(image string, action ImageAction) (string, string) {
	return s.RunImageActionWithTarget(image, "", action)
}

func (s *Service) RunImageActionWithTarget(image, target string, action ImageAction) (string, string) {
	switch action {
	case RemoveImageAction:
		return runContainerMutation("rmi", "-f", image)
	case PruneImageAction:
		if _, err := runContainerMutation("image", "prune", "-f"); err != "" {
			return "", err
		}
		return "pruned dangling images", ""
	case PruneUnusedImageAction:
		if _, err := runContainerMutation("image", "prune", "-a", "-f"); err != "" {
			return "", err
		}
		return "pruned unused images", ""
	case TagImageAction:
		target = strings.TrimSpace(target)
		if target == "" {
			return "", "tag target cannot be empty"
		}
		return runContainerMutation("image", "tag", image, target)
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

func runCleanupCommand(summary string, args ...string) (string, string) {
	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return "", formatCommandError("docker "+strings.Join(args, " "), stderr, err)
	}

	return cleanupSummary(stdout, summary), ""
}

func cleanupSummary(stdout, fallback string) string {
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if strings.Contains(strings.ToLower(line), "reclaimed") {
			return fallback + " | " + line
		}
	}

	return fallback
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
	case InspectVolumeAction:
		details, err := s.RunVolumeInspect(volume)
		if err != "" {
			return "", err
		}
		return fmt.Sprintf("loaded details for %s", details.Name), ""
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

func (s *Service) RunNetworkAction(network, target string, action NetworkAction) (string, string) {
	switch action {
	case CreateNetworkAction:
		_, stderr, err := runDocker("network", "create", target)
		if err != nil {
			return "", formatCommandError("docker network create", stderr, err)
		}

		return fmt.Sprintf("created network %s", target), ""
	case InspectNetworkAction:
		details, err := s.RunNetworkInspect(network)
		if err != "" {
			return "", err
		}

		return fmt.Sprintf("loaded details for %s", details.Name), ""
	case RemoveNetworkAction:
		_, stderr, err := runDocker("network", "rm", network)
		if err != nil {
			return "", formatCommandError("docker network rm", stderr, err)
		}

		return fmt.Sprintf("removed network %s", network), ""
	case ConnectNetworkAction:
		_, stderr, err := runDocker("network", "connect", network, target)
		if err != nil {
			return "", formatCommandError("docker network connect", stderr, err)
		}

		return fmt.Sprintf("connected %s to %s", target, network), ""
	case DisconnectNetworkAction:
		_, stderr, err := runDocker("network", "disconnect", network, target)
		if err != nil {
			return "", formatCommandError("docker network disconnect", stderr, err)
		}

		return fmt.Sprintf("disconnected %s from %s", target, network), ""
	default:
		return "", fmt.Sprintf("unsupported network action: %s", action)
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

func normalizeTail(value int) int {
	if value <= 0 {
		return 200
	}

	return value
}
