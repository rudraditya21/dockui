package docker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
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
	snapshot.Containers = containers
	if err != "" {
		snapshot.Errors.Containers = err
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

func (s *Service) RunVolumeAction(volume string, action VolumeAction) (string, string) {
	switch action {
	case RemoveVolumeAction:
		return runContainerMutation("volume", "rm", volume)
	default:
		return "", fmt.Sprintf("unsupported volume action: %s", action)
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
		Ports  string `json:"Ports"`
		State  string `json:"State"`
		Status string `json:"Status"`
	}

	rows, err := decodeJSONLines[containerRow]("ps", "-a", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	inspectByID, inspectErr := s.inspectContainers(ids)
	statsByID, statsErr := s.containerStats()

	warnings := make([]string, 0, 2)
	if inspectErr != "" {
		warnings = append(warnings, inspectErr)
	}
	if statsErr != "" {
		warnings = append(warnings, statsErr)
	}

	containers := make([]Container, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		row := rows[i]
		container := Container{
			ID:            row.ID,
			Name:          row.Names,
			Image:         row.Image,
			Ports:         row.Ports,
			State:         row.State,
			Status:        row.Status,
			CPU:           "-",
			Memory:        "-",
			MemoryPercent: "-",
			DiskIO:        "-",
			NetworkIO:     "-",
		}

		if inspect, ok := inspectByID[row.ID]; ok {
			container.PID = inspect.PID
			container.Networks = inspect.Networks
		}

		if stats, ok := statsByID[row.ID]; ok {
			container.CPU = fallbackMetric(stats.CPU, "-")
			container.Memory = fallbackMetric(stats.Memory, "-")
			container.MemoryPercent = fallbackMetric(stats.MemoryPercent, "-")
			container.DiskIO = fallbackMetric(stats.DiskIO, "-")
			container.NetworkIO = fallbackMetric(stats.NetworkIO, "-")
		}

		containers = append(containers, Container{
			ID:            container.ID,
			Name:          container.Name,
			Image:         container.Image,
			Ports:         container.Ports,
			State:         container.State,
			Status:        container.Status,
			PID:           container.PID,
			Networks:      container.Networks,
			CPU:           container.CPU,
			Memory:        container.Memory,
			MemoryPercent: container.MemoryPercent,
			DiskIO:        container.DiskIO,
			NetworkIO:     container.NetworkIO,
		})
	}

	return containers, strings.Join(warnings, "\n")
}

func (s *Service) inspectContainers(ids []string) (map[string]containerInspect, string) {
	if len(ids) == 0 {
		return map[string]containerInspect{}, ""
	}

	args := []string{"inspect"}
	args = append(args, ids...)

	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return nil, formatCommandError("docker inspect", stderr, err)
	}

	var inspections []struct {
		ID    string `json:"Id"`
		State struct {
			Pid int `json:"Pid"`
		} `json:"State"`
		NetworkSettings struct {
			Networks map[string]struct{} `json:"Networks"`
		} `json:"NetworkSettings"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return nil, fmt.Sprintf("parse docker inspect output: %v", parseErr)
	}

	result := make(map[string]containerInspect, len(inspections))
	for _, inspection := range inspections {
		networkNames := make([]string, 0, len(inspection.NetworkSettings.Networks))
		for name := range inspection.NetworkSettings.Networks {
			networkNames = append(networkNames, name)
		}
		sort.Strings(networkNames)

		result[shortContainerID(inspection.ID)] = containerInspect{
			PID:      inspection.State.Pid,
			Networks: strings.Join(networkNames, ","),
		}
	}

	return result, ""
}

func (s *Service) containerStats() (map[string]containerStat, string) {
	type statsRow struct {
		ID       string `json:"ID"`
		CPUPerc  string `json:"CPUPerc"`
		MemUsage string `json:"MemUsage"`
		MemPerc  string `json:"MemPerc"`
		NetIO    string `json:"NetIO"`
		BlockIO  string `json:"BlockIO"`
	}

	rows, err := decodeJSONLines[statsRow]("stats", "--no-stream", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	result := make(map[string]containerStat, len(rows))
	for _, row := range rows {
		result[row.ID] = containerStat{
			CPU:           strings.TrimSpace(row.CPUPerc),
			Memory:        strings.TrimSpace(row.MemUsage),
			MemoryPercent: strings.TrimSpace(row.MemPerc),
			DiskIO:        strings.TrimSpace(row.BlockIO),
			NetworkIO:     strings.TrimSpace(row.NetIO),
		}
	}

	return result, ""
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

	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}

	inspectByName, inspectErr := s.inspectVolumes(names)

	volumes := make([]Volume, 0, len(rows))
	for _, row := range rows {
		volume := Volume{
			Name:   row.Name,
			Driver: row.Driver,
			Scope:  row.Scope,
			Size:   "-",
		}
		if inspect, ok := inspectByName[row.Name]; ok {
			volume.CreatedAt = inspect.CreatedAt
			volume.Size = inspect.Size
		}

		volumes = append(volumes, Volume{
			Name:      volume.Name,
			Driver:    volume.Driver,
			Scope:     volume.Scope,
			CreatedAt: volume.CreatedAt,
			Size:      volume.Size,
		})
	}

	return volumes, inspectErr
}

func (s *Service) inspectVolumes(names []string) (map[string]volumeInspect, string) {
	if len(names) == 0 {
		return map[string]volumeInspect{}, ""
	}

	args := []string{"volume", "inspect"}
	args = append(args, names...)

	stdout, stderr, err := runDocker(args...)
	if err != nil {
		return nil, formatCommandError("docker volume inspect", stderr, err)
	}

	var inspections []struct {
		Name       string `json:"Name"`
		CreatedAt  string `json:"CreatedAt"`
		Mountpoint string `json:"Mountpoint"`
		UsageData  *struct {
			Size int64 `json:"Size"`
		} `json:"UsageData"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &inspections); parseErr != nil {
		return nil, fmt.Sprintf("parse docker volume inspect output: %v", parseErr)
	}

	result := make(map[string]volumeInspect, len(inspections))
	for _, inspection := range inspections {
		size := "-"
		if inspection.UsageData != nil && inspection.UsageData.Size > 0 {
			size = humanBytes(inspection.UsageData.Size)
		} else if mountSize := directorySize(inspection.Mountpoint); mountSize != "" {
			size = mountSize
		}

		result[inspection.Name] = volumeInspect{
			CreatedAt: formatCreatedAt(inspection.CreatedAt),
			Size:      size,
		}
	}

	return result, ""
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

type containerInspect struct {
	PID      int
	Networks string
}

type containerStat struct {
	CPU           string
	Memory        string
	MemoryPercent string
	DiskIO        string
	NetworkIO     string
}

type volumeInspect struct {
	CreatedAt string
	Size      string
}

func shortContainerID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}

func fallbackMetric(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "--" {
		return fallback
	}

	return value
}

func formatCreatedAt(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}

	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05 -0700 MST",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.Format("2006-01-02 15:04")
		}
	}

	if len(value) >= 16 {
		return value[:16]
	}

	return value
}

func humanBytes(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%dB", size)
	}

	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f%ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

func directorySize(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}

	cmd := exec.Command("du", "-sh", path)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return ""
	}

	fields := strings.Fields(stdout.String())
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}
