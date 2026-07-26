package docker

import (
	"encoding/json"
	"fmt"
	"strings"
)

func (s *Service) featureStatuses() (FeatureStatus, FeatureStatus) {
	return s.buildxStatus(), s.composeStatus()
}

func (s *Service) buildxStatus() FeatureStatus {
	stdout, stderr, err := runDocker("buildx", "version")
	if err != nil {
		return FeatureStatus{Error: formatCommandError("docker buildx version", stderr, err)}
	}

	version := strings.TrimSpace(stdout)
	fields := strings.Fields(version)
	if len(fields) >= 2 && strings.HasPrefix(fields[1], "v") {
		version = fields[1]
	}

	return FeatureStatus{
		Available: true,
		Version:   version,
	}
}

func (s *Service) composeStatus() FeatureStatus {
	stdout, stderr, err := runDocker("compose", "version", "--short")
	if err != nil {
		return FeatureStatus{Error: formatCommandError("docker compose version", stderr, err)}
	}

	return FeatureStatus{
		Available: true,
		Version:   strings.TrimSpace(stdout),
	}
}

func (s *Service) system() (System, string) {
	stdout, stderr, err := runDocker("info", "--format", "{{json .}}")
	if strings.TrimSpace(stdout) == "" {
		return System{}, formatCommandError("docker info", stderr, err)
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
		return System{}, fmt.Sprintf("parse docker info output: %v", parseErr)
	}

	system := System{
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
		return system, formatCommandError("docker info", stderr, err)
	}

	return system, ""
}

func (s *Service) diskUsage() ([]DiskUsage, string) {
	type usageRow struct {
		Type        string `json:"Type"`
		TotalCount  string `json:"TotalCount"`
		Active      string `json:"Active"`
		Size        string `json:"Size"`
		Reclaimable string `json:"Reclaimable"`
	}

	rows, err := decodeJSONLines[usageRow]("system", "df", "--format", "{{json .}}")
	if err != "" {
		return nil, err
	}

	usage := make([]DiskUsage, 0, len(rows))
	for _, row := range rows {
		usage = append(usage, DiskUsage{
			Type:        row.Type,
			TotalCount:  fallbackSystemField(row.TotalCount),
			Active:      fallbackSystemField(row.Active),
			Size:        fallbackSystemField(row.Size),
			Reclaimable: fallbackSystemField(row.Reclaimable),
		})
	}

	return usage, ""
}

func fallbackSystemField(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}

	return value
}
