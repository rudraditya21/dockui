package shared

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"sort"
	"strings"
	"time"
)

func UniqueStrings(values []string) []string {
	if len(values) < 2 {
		return values
	}

	result := values[:1]
	for _, value := range values[1:] {
		if value != result[len(result)-1] {
			result = append(result, value)
		}
	}

	return result
}

func DecodeJSONLines[T any](args ...string) ([]T, string) {
	stdout, stderr, err := RunDocker(args...)
	if err != nil {
		return nil, FormatCommandError("docker "+strings.Join(args, " "), stderr, err)
	}

	return DecodeJSONLinesFromOutput[T](stdout)
}

func DecodeJSONLinesFromOutput[T any](stdout string) ([]T, string) {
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

func RunDocker(args ...string) (string, string, error) {
	return RunDockerWithDir("", args...)
}

func RunDockerWithDir(dir string, args ...string) (string, string, error) {
	return runDockerCommand(strings.TrimSpace(dir), args...)
}

var runDockerCommand = execDockerCommand

func execDockerCommand(dir string, args ...string) (string, string, error) {
	cmd := exec.Command("docker", args...)
	cmd.Dir = dir

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func FormatCommandError(label, stderr string, err error) string {
	message := strings.TrimSpace(stderr)
	if message == "" && err != nil {
		message = err.Error()
	}
	if message == "" {
		message = label
	}

	return message
}

func RunContainerMutation(args ...string) (string, string) {
	stdout, stderr, err := RunDocker(args...)
	if err != nil {
		return "", FormatCommandError("docker "+strings.Join(args, " "), stderr, err)
	}

	output := strings.TrimSpace(stdout)
	if output == "" {
		output = "completed"
	}

	return output, ""
}

func ShortContainerID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 12 {
		return value
	}

	return value[:12]
}

func FallbackMetric(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "--" {
		return fallback
	}

	return value
}

func FormatCreatedAt(value string) string {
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

func DirectorySize(path string) string {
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

func FallbackSystemField(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}

	return value
}

func SortedLabelPairs(labels map[string]string) []string {
	if len(labels) == 0 {
		return nil
	}

	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	values := make([]string, 0, len(keys))
	for _, key := range keys {
		values = append(values, key+"="+labels[key])
	}

	return values
}
