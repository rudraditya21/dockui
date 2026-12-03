package compose

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	dockershared "github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

type ComposeAction string

const (
	UpComposeAction      ComposeAction = "up"
	DownComposeAction    ComposeAction = "down"
	RestartComposeAction ComposeAction = "restart"
	LogsComposeAction    ComposeAction = "logs"
	PullComposeAction    ComposeAction = "pull"
	InspectComposeAction ComposeAction = "inspect"
)

func (s *Service) RunComposeAction(project types.Project, action ComposeAction) (string, string) {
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
		return s.RunComposeLogs(project, types.ComposeLogsOptions{Tail: 200})
	case InspectComposeAction:
		details, err := s.RunComposeInspect(project)
		if err != "" {
			return "", err
		}
		return fmt.Sprintf("loaded details for %s", details.Name), ""
	default:
		return "", fmt.Sprintf("unsupported compose action: %s", action)
	}
}

func (s *Service) RunComposeLogs(project types.Project, options types.ComposeLogsOptions) (string, string) {
	args := []string{"logs", "--tail", fmt.Sprintf("%d", dockershared.NormalizeTail(options.Tail)), "--no-color"}

	stdout, stderr, err := runComposeProject(project, args...)
	if err != nil {
		var outputLimitErr *dockershared.OutputLimitError
		if errors.As(err, &outputLimitErr) && outputLimitErr.StdoutTruncated && !outputLimitErr.StderrTruncated && outputLimitErr.Cause == nil {
			return dockershared.MarkOutputTruncated(stdout, outputLimitErr.StdoutLimit), ""
		}
		return "", dockershared.FormatCommandError("docker compose logs", stderr, err)
	}

	return strings.TrimRight(stdout, "\n"), ""
}

func (s *Service) RunComposeInspect(project types.Project) (types.ComposeDetails, string) {
	stdout, stderr, err := runComposeProject(project, "ps", "--all", "--format", "json")
	if err != nil {
		return types.ComposeDetails{}, dockershared.FormatCommandError("docker compose ps", stderr, err)
	}

	rows, parseErr := composePSRows(stdout)
	if parseErr != "" {
		return types.ComposeDetails{}, fmt.Sprintf("parse docker compose ps output: %s", parseErr)
	}

	details := types.ComposeDetails{
		Name:        project.Name,
		Status:      project.Status,
		ConfigFiles: composeConfigFiles(project.ConfigFiles),
		Services:    make([]types.ComposeService, 0, len(rows)),
	}

	for _, row := range rows {
		service := types.ComposeService{
			Name:      strings.TrimSpace(row.Service),
			Container: strings.TrimSpace(row.Name),
			State:     strings.TrimSpace(row.State),
			Health:    strings.TrimSpace(row.Health),
			ExitCode:  row.ExitCode,
			Ports:     formatComposePorts(row.Publishers),
		}
		if strings.EqualFold(service.State, "running") {
			details.RunningCount++
		} else {
			details.StoppedCount++
		}
		details.Services = append(details.Services, service)
	}

	sort.Slice(details.Services, func(i, j int) bool {
		if details.Services[i].Name == details.Services[j].Name {
			return details.Services[i].Container < details.Services[j].Container
		}
		return details.Services[i].Name < details.Services[j].Name
	})

	return details, ""
}

func runComposeMutation(project types.Project, args ...string) (string, string) {
	stdout, stderr, err := runComposeProject(project, args...)
	if err != nil {
		return "", dockershared.FormatCommandError("docker compose", stderr, err)
	}

	output := strings.TrimSpace(stdout)
	if output == "" {
		output = "completed"
	}

	return output, ""
}

func runComposeProject(project types.Project, args ...string) (string, string, error) {
	composeArgs := []string{"compose"}
	composeArgs = append(composeArgs, composeProjectFlags(project)...)
	composeArgs = append(composeArgs, args...)

	return dockershared.RunDockerWithDir(composeProjectDir(project.ConfigFiles), composeArgs...)
}

func composeProjectFlags(project types.Project) []string {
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

type composePSRow struct {
	Name       string `json:"Name"`
	Service    string `json:"Service"`
	State      string `json:"State"`
	Health     string `json:"Health"`
	ExitCode   int    `json:"ExitCode"`
	Publishers []struct {
		URL           string `json:"URL"`
		TargetPort    int    `json:"TargetPort"`
		PublishedPort int    `json:"PublishedPort"`
		Protocol      string `json:"Protocol"`
	} `json:"Publishers"`
}

func composePSRows(stdout string) ([]composePSRow, string) {
	var rows []composePSRow
	if parseErr := json.Unmarshal([]byte(stdout), &rows); parseErr == nil {
		return rows, ""
	}

	return dockershared.DecodeJSONLinesFromOutput[composePSRow](stdout)
}

func formatComposePorts(publishers []struct {
	URL           string `json:"URL"`
	TargetPort    int    `json:"TargetPort"`
	PublishedPort int    `json:"PublishedPort"`
	Protocol      string `json:"Protocol"`
}) string {
	if len(publishers) == 0 {
		return "-"
	}

	ports := make([]string, 0, len(publishers))
	for _, publisher := range publishers {
		target := fmt.Sprintf("%d", publisher.TargetPort)
		if publisher.TargetPort == 0 {
			target = "-"
		}

		protocol := strings.TrimSpace(publisher.Protocol)
		if protocol == "" {
			protocol = "tcp"
		}

		if publisher.PublishedPort > 0 {
			host := strings.TrimSpace(publisher.URL)
			if host == "" {
				host = "0.0.0.0"
			}
			ports = append(ports, fmt.Sprintf("%s:%d->%s/%s", host, publisher.PublishedPort, target, protocol))
			continue
		}

		ports = append(ports, fmt.Sprintf("%s/%s", target, protocol))
	}

	return strings.Join(ports, ", ")
}
