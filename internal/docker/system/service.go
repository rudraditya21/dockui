package system

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) FeatureStatuses() (types.FeatureStatus, types.FeatureStatus) {
	return s.buildxStatus(), s.composeStatus()
}

func (s *Service) Info() (types.Info, string) {
	stdout, stderr, err := shared.RunDocker("version", "--format", "{{json .}}")
	var outputLimitErr *shared.OutputLimitError
	if errors.As(err, &outputLimitErr) {
		return types.Info{}, shared.FormatCommandError("docker version", stderr, err)
	}
	if strings.TrimSpace(stdout) == "" {
		return types.Info{}, shared.FormatCommandError("docker version", stderr, err)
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
		return types.Info{}, fmt.Sprintf("parse docker version output: %v", parseErr)
	}

	info := types.Info{
		Context:       result.Client.Context,
		ClientVersion: result.Client.Version,
	}

	if result.Server != nil {
		info.Connected = true
		info.ServerVersion = result.Server.Version
		return info, ""
	}

	if err != nil {
		return info, shared.FormatCommandError("docker daemon unavailable", stderr, err)
	}

	return info, "docker daemon unavailable"
}

func (s *Service) Details() (types.System, string) {
	stdout, stderr, err := shared.RunDocker("info", "--format", "{{json .}}")
	var outputLimitErr *shared.OutputLimitError
	if errors.As(err, &outputLimitErr) {
		return types.System{}, shared.FormatCommandError("docker info", stderr, err)
	}
	if strings.TrimSpace(stdout) == "" {
		return types.System{}, shared.FormatCommandError("docker info", stderr, err)
	}

	var result struct {
		Name              string   `json:"Name"`
		Driver            string   `json:"Driver"`
		DockerRootDir     string   `json:"DockerRootDir"`
		OperatingSystem   string   `json:"OperatingSystem"`
		OSVersion         string   `json:"OSVersion"`
		OSType            string   `json:"OSType"`
		Architecture      string   `json:"Architecture"`
		KernelVersion     string   `json:"KernelVersion"`
		LoggingDriver     string   `json:"LoggingDriver"`
		CgroupDriver      string   `json:"CgroupDriver"`
		DefaultRuntime    string   `json:"DefaultRuntime"`
		Containers        int      `json:"Containers"`
		ContainersRunning int      `json:"ContainersRunning"`
		ContainersPaused  int      `json:"ContainersPaused"`
		ContainersStopped int      `json:"ContainersStopped"`
		Images            int      `json:"Images"`
		NCPU              int      `json:"NCPU"`
		MemTotal          int64    `json:"MemTotal"`
		ExperimentalBuild bool     `json:"ExperimentalBuild"`
		Warnings          []string `json:"Warnings"`
	}

	if parseErr := json.Unmarshal([]byte(stdout), &result); parseErr != nil {
		return types.System{}, fmt.Sprintf("parse docker info output: %v", parseErr)
	}

	system := types.System{
		Name:              result.Name,
		Driver:            result.Driver,
		DockerRootDir:     result.DockerRootDir,
		OperatingSystem:   result.OperatingSystem,
		OSVersion:         result.OSVersion,
		OSType:            result.OSType,
		Architecture:      result.Architecture,
		KernelVersion:     result.KernelVersion,
		LoggingDriver:     result.LoggingDriver,
		CgroupDriver:      result.CgroupDriver,
		DefaultRuntime:    result.DefaultRuntime,
		Containers:        result.Containers,
		ContainersRunning: result.ContainersRunning,
		ContainersPaused:  result.ContainersPaused,
		ContainersStopped: result.ContainersStopped,
		Images:            result.Images,
		CPUs:              result.NCPU,
		MemoryTotal:       result.MemTotal,
		Experimental:      result.ExperimentalBuild,
		Warnings:          result.Warnings,
	}

	if err != nil {
		return system, shared.FormatCommandError("docker info", stderr, err)
	}

	return system, ""
}

func (s *Service) DiskUsage() ([]types.DiskUsage, string) {
	type usageRow struct {
		Type        string `json:"Type"`
		TotalCount  string `json:"TotalCount"`
		Active      string `json:"Active"`
		Size        string `json:"Size"`
		Reclaimable string `json:"Reclaimable"`
	}

	rows, err := shared.DecodeJSONLines[usageRow]("system", "df", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	usage := make([]types.DiskUsage, 0, len(rows))
	for _, row := range rows {
		usage = append(usage, types.DiskUsage{
			Type:        row.Type,
			TotalCount:  shared.FallbackSystemField(row.TotalCount),
			Active:      shared.FallbackSystemField(row.Active),
			Size:        shared.FallbackSystemField(row.Size),
			Reclaimable: shared.FallbackSystemField(row.Reclaimable),
		})
	}

	return usage, ""
}

func (s *Service) buildxStatus() types.FeatureStatus {
	stdout, stderr, err := shared.RunDocker("buildx", "version")
	if err != nil {
		return types.FeatureStatus{Error: shared.FormatCommandError("docker buildx version", stderr, err)}
	}

	version := strings.TrimSpace(stdout)
	fields := strings.Fields(version)
	if len(fields) >= 2 && strings.HasPrefix(fields[1], "v") {
		version = fields[1]
	}

	return types.FeatureStatus{
		Available: true,
		Version:   version,
	}
}

func (s *Service) composeStatus() types.FeatureStatus {
	stdout, stderr, err := shared.RunDocker("compose", "version", "--short")
	if err != nil {
		return types.FeatureStatus{Error: shared.FormatCommandError("docker compose version", stderr, err)}
	}

	return types.FeatureStatus{
		Available: true,
		Version:   strings.TrimSpace(stdout),
	}
}
