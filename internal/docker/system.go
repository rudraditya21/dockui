package docker

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rudraditya21/dockui/internal/docker/shared"
	"github.com/rudraditya21/dockui/internal/types"
)

func (s *Service) featureStatuses() (types.FeatureStatus, types.FeatureStatus) {
	return s.buildxStatus(), s.composeStatus()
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

func (s *Service) system() (types.System, string) {
	stdout, stderr, err := shared.RunDocker("info", "--format", "{{json .}}")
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

func (s *Service) diskUsage() ([]types.DiskUsage, string) {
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
