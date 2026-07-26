package docker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Snapshot() Snapshot {
	snapshot := Snapshot{}

	info, infoErr := s.info()
	snapshot.Info = info

	if infoErr != "" {
		snapshot.Errors.General = infoErr
	}

	if !snapshot.Info.Connected {
		snapshot.Errors.Containers = snapshot.Errors.General
		snapshot.Errors.Images = snapshot.Errors.General
		snapshot.Errors.Volumes = snapshot.Errors.General
		snapshot.Errors.Networks = snapshot.Errors.General
		snapshot.Errors.Projects = snapshot.Errors.General

		return snapshot
	}

	containers, err := s.containers()
	if err != "" {
		snapshot.Errors.Containers = err
	} else {
		snapshot.Containers = containers
	}

	images, err := s.images()
	if err != "" {
		snapshot.Errors.Images = err
	} else {
		snapshot.Images = images
	}

	volumes, err := s.volumes()
	if err != "" {
		snapshot.Errors.Volumes = err
	} else {
		snapshot.Volumes = volumes
	}

	networks, err := s.networks()
	if err != "" {
		snapshot.Errors.Networks = err
	} else {
		snapshot.Networks = networks
	}

	projects, err := s.projects()
	if err != "" {
		snapshot.Errors.Projects = err
	} else {
		snapshot.Projects = projects
	}

	return snapshot
}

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

func (s *Service) info() (Info, string) {
	stdout, stderr, err := runDocker("version", "--format", "{{json .}}")
	if strings.TrimSpace(stdout) == "" {
		return Info{}, formatCommandError("docker version", stderr, err)
	}

	var result struct {
		Client struct {
			Version string `json:"Version"`
			Context string `json:"Context"`
		} `json:"Client"`
		Server *struct {
			Version string `json:"Version"`
		} `json:"Server"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &result); parseErr != nil {
		return Info{}, fmt.Sprintf("parse docker version output: %v", parseErr)
	}

	info := Info{
		Context:       result.Client.Context,
		ClientVersion: result.Client.Version,
	}

	if result.Server != nil {
		info.Connected = true
		info.ServerVersion = result.Server.Version
		return info, ""
	}

	if err != nil {
		return info, formatCommandError("docker daemon unavailable", stderr, err)
	}

	return info, "docker daemon unavailable"
}

func (s *Service) containers() ([]Container, string) {
	type containerRow struct {
		ID     string `json:"ID"`
		Names  string `json:"Names"`
		Image  string `json:"Image"`
		State  string `json:"State"`
		Status string `json:"Status"`
	}

	rows, err := decodeJSONLines[containerRow]("ps", "-a", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	containers := make([]Container, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		row := rows[i]
		containers = append(containers, Container{
			ID:     row.ID,
			Name:   row.Names,
			Image:  row.Image,
			State:  row.State,
			Status: row.Status,
		})
	}

	return containers, ""
}

func (s *Service) images() ([]Image, string) {
	type imageRow struct {
		ID         string `json:"ID"`
		Repository string `json:"Repository"`
		Tag        string `json:"Tag"`
		Size       string `json:"Size"`
	}

	rows, err := decodeJSONLines[imageRow]("image", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	images := make([]Image, 0, len(rows))
	for _, row := range rows {
		images = append(images, Image{
			ID:         row.ID,
			Repository: row.Repository,
			Tag:        row.Tag,
			Size:       row.Size,
		})
	}

	return images, ""
}

func (s *Service) volumes() ([]Volume, string) {
	type volumeRow struct {
		Name   string `json:"Name"`
		Driver string `json:"Driver"`
		Scope  string `json:"Scope"`
	}

	rows, err := decodeJSONLines[volumeRow]("volume", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	volumes := make([]Volume, 0, len(rows))
	for _, row := range rows {
		volumes = append(volumes, Volume{
			Name:   row.Name,
			Driver: row.Driver,
			Scope:  row.Scope,
		})
	}

	return volumes, ""
}

func (s *Service) networks() ([]Network, string) {
	type networkRow struct {
		ID     string `json:"ID"`
		Name   string `json:"Name"`
		Driver string `json:"Driver"`
		Scope  string `json:"Scope"`
	}

	rows, err := decodeJSONLines[networkRow]("network", "ls", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	networks := make([]Network, 0, len(rows))
	for _, row := range rows {
		networks = append(networks, Network{
			ID:     row.ID,
			Name:   row.Name,
			Driver: row.Driver,
			Scope:  row.Scope,
		})
	}

	return networks, ""
}

func (s *Service) projects() ([]Project, string) {
	stdout, stderr, err := runDocker("compose", "ls", "--format", "json")
	if err != nil {
		return nil, formatCommandError("docker compose ls", stderr, err)
	}

	var projects []Project
	if parseErr := json.Unmarshal([]byte(stdout), &projects); parseErr == nil {
		return projects, ""
	}

	rows, parseErr := decodeJSONLinesFromOutput[Project](stdout)
	if parseErr != "" {
		return nil, fmt.Sprintf("parse docker compose ls output: %s", parseErr)
	}

	return rows, ""
}

func decodeJSONLines[T any](args ...string) ([]T, string) {
	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return nil, formatCommandError("docker "+strings.Join(args, " "), stderr, err)
	}

	return decodeJSONLinesFromOutput[T](stdout)
}

func decodeJSONLinesFromOutput[T any](stdout string) ([]T, string) {
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []T{}, ""
	}

	items := make([]T, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var item T
		if err := json.Unmarshal([]byte(line), &item); err != nil {
			return nil, err.Error()
		}

		items = append(items, item)
	}

	return items, ""
}

func runDocker(args ...string) (string, string, error) {
	cmd := exec.Command("docker", args...)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	return stdout.String(), stderr.String(), err
}

func formatCommandError(label, stderr string, err error) string {
	message := strings.TrimSpace(stderr)
	if message == "" && err != nil {
		message = err.Error()
	}
	if message == "" {
		message = label
	}

	return message
}

func runContainerMutation(args ...string) (string, string) {
	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return "", formatCommandError("docker "+strings.Join(args, " "), stderr, err)
	}

	output := strings.TrimSpace(stdout)
	if output == "" {
		output = "completed"
	}

	return output, ""
}
