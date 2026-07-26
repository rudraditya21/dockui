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

func (s *Service) RunVolumeAction(volume string, action VolumeAction) (string, string) {
	switch action {
	case RemoveVolumeAction:
		return runContainerMutation("volume", "rm", volume)
	default:
		return "", fmt.Sprintf("unsupported volume action: %s", action)
	}
}
