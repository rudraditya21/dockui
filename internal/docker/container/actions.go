package container

import (
	"errors"
	"fmt"
	"strings"

	dockershared "github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

type ContainerAction string

const (
	StartContainerAction   ContainerAction = "start"
	StopContainerAction    ContainerAction = "stop"
	RestartContainerAction ContainerAction = "restart"
	RemoveContainerAction  ContainerAction = "remove"
	LogsContainerAction    ContainerAction = "logs"
	InspectContainerAction ContainerAction = "inspect"
	ExecContainerAction    ContainerAction = "exec"
)

func (s *Service) RunContainerAction(container string, action ContainerAction) (string, string) {
	switch action {
	case StartContainerAction:
		return dockershared.RunContainerMutation("start", container)
	case StopContainerAction:
		return dockershared.RunContainerMutation("stop", container)
	case RestartContainerAction:
		return dockershared.RunContainerMutation("restart", container)
	case RemoveContainerAction:
		return dockershared.RunContainerMutation("rm", "-f", container)
	case LogsContainerAction:
		return s.RunContainerLogs(container, types.ContainerLogsOptions{Tail: 200})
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

func (s *Service) RunContainerLogs(container string, options types.ContainerLogsOptions) (string, string) {
	args := []string{"logs", "--tail", fmt.Sprintf("%d", dockershared.NormalizeTail(options.Tail))}
	if options.Timestamps {
		args = append(args, "--timestamps")
	}
	args = append(args, container)

	stdout, stderr, err := dockershared.RunDocker(args...)
	if err != nil {
		var outputLimitErr *dockershared.OutputLimitError
		if errors.As(err, &outputLimitErr) && outputLimitErr.StdoutTruncated && !outputLimitErr.StderrTruncated && outputLimitErr.Cause == nil {
			return dockershared.MarkOutputTruncated(stdout, outputLimitErr.StdoutLimit), ""
		}
		return "", dockershared.FormatCommandError("docker logs", stderr, err)
	}

	return strings.TrimRight(stdout, "\n"), ""
}

func (s *Service) RunContainerExec(container, command string) (string, string) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", "exec command cannot be empty"
	}

	stdout, stderr, err := dockershared.RunDocker("exec", container, "sh", "-lc", command)
	if err != nil {
		var outputLimitErr *dockershared.OutputLimitError
		if errors.As(err, &outputLimitErr) && outputLimitErr.StdoutTruncated && !outputLimitErr.StderrTruncated && outputLimitErr.Cause == nil {
			return dockershared.MarkOutputTruncated(stdout, outputLimitErr.StdoutLimit), ""
		}
		return "", dockershared.FormatCommandError("docker exec", stderr, err)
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
		return dockershared.RunBulkAction("container", containers, string(action), func(container string) (string, string) {
			return s.RunContainerAction(container, action)
		})
	default:
		return "", fmt.Sprintf("unsupported bulk container action: %s", action)
	}
}
