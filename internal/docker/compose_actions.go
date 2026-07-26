package docker

import (
	"fmt"
	"path/filepath"
	"strings"
)

func (s *Service) RunComposeAction(project Project, action ComposeAction) (string, string) {
	switch action {
	case UpComposeAction:
		return runComposeMutation(project, "up", "-d")
	case DownComposeAction:
		return runComposeMutation(project, "down")
	case RestartComposeAction:
		return runComposeMutation(project, "restart")
	case PullComposeAction:
		return runComposeMutation(project, "pull")
	case LogsComposeAction:
		return s.RunComposeLogs(project, ComposeLogsOptions{Tail: 200})
	default:
		return "", fmt.Sprintf("unsupported compose action: %s", action)
	}
}

func (s *Service) RunComposeLogs(project Project, options ComposeLogsOptions) (string, string) {
	args := []string{"logs", "--tail", fmt.Sprintf("%d", normalizeTail(options.Tail)), "--no-color"}

	stdout, stderr, err := runComposeProject(project, args...)
	if err != nil {
		return "", formatCommandError("docker compose logs", stderr, err)
	}

	return strings.TrimRight(stdout, "\n"), ""
}

func runComposeMutation(project Project, args ...string) (string, string) {
	stdout, stderr, err := runComposeProject(project, args...)
	if err != nil {
		return "", formatCommandError("docker compose "+strings.Join(args, " "), stderr, err)
	}

	output := strings.TrimSpace(stdout)
	if output == "" {
		output = "completed"
	}

	return output, ""
}

func runComposeProject(project Project, args ...string) (string, string, error) {
	composeArgs := []string{"compose"}
	composeArgs = append(composeArgs, composeProjectFlags(project)...)
	composeArgs = append(composeArgs, args...)

	return runDockerWithDir(composeProjectDir(project.ConfigFiles), composeArgs...)
}

func composeProjectFlags(project Project) []string {
	flags := make([]string, 0, 8)

	if name := strings.TrimSpace(project.Name); name != "" {
		flags = append(flags, "-p", name)
	}

	if dir := composeProjectDir(project.ConfigFiles); dir != "" {
		flags = append(flags, "--project-directory", dir)
	}

	for _, file := range composeConfigFiles(project.ConfigFiles) {
		flags = append(flags, "-f", file)
	}

	return flags
}

func composeProjectDir(configFiles string) string {
	files := composeConfigFiles(configFiles)
	if len(files) == 0 {
		return ""
	}

	first := strings.TrimSpace(files[0])
	if first == "" {
		return ""
	}

	return filepath.Dir(first)
}

func composeConfigFiles(configFiles string) []string {
	fields := strings.FieldsFunc(configFiles, func(r rune) bool {
		return r == ',' || r == '\n'
	})

	files := make([]string, 0, len(fields))
	for _, field := range fields {
		value := strings.TrimSpace(field)
		if value == "" {
			continue
		}

		files = append(files, value)
	}

	return files
}
