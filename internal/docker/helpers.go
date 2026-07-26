package docker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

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
	return runDockerWithDir("", args...)
}

func runDockerWithDir(dir string, args ...string) (string, string, error) {
	cmd := exec.Command("docker", args...)
	cmd.Dir = strings.TrimSpace(dir)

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
