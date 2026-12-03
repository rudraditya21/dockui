package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
)

const maxCommandOutputBytes = 8 * 1024 * 1024
const maxCommandErrorBytes = 64 * 1024

type OutputLimitError struct {
	StdoutTruncated bool
	StderrTruncated bool
	StdoutLimit     int
	StderrLimit     int
	Cause           error
}

func (e *OutputLimitError) Error() string {
	streams := make([]string, 0, 2)
	if e.StdoutTruncated {
		streams = append(streams, "stdout at "+formatByteLimit(e.StdoutLimit))
	}
	if e.StderrTruncated {
		streams = append(streams, "stderr at "+formatByteLimit(e.StderrLimit))
	}

	message := "Docker command output exceeded capture limit (" + strings.Join(streams, " and ") + " truncated)"
	if e.Cause != nil {
		return message + ": " + e.Cause.Error()
	}
	return message
}

func formatByteLimit(limit int) string {
	switch {
	case limit > 0 && limit%(1024*1024) == 0:
		return fmt.Sprintf("%d MiB", limit/(1024*1024))
	case limit > 0 && limit%1024 == 0:
		return fmt.Sprintf("%d KiB", limit/1024)
	default:
		return fmt.Sprintf("%d bytes", limit)
	}
}

func (e *OutputLimitError) Unwrap() error {
	return e.Cause
}

type limitedBuffer struct {
	bytes.Buffer
	limit     int
	truncated bool
}

func (b *limitedBuffer) Write(value []byte) (int, error) {
	length := len(value)
	remaining := b.limit - b.Len()
	if remaining > length {
		remaining = length
	}
	if remaining > 0 {
		if _, err := b.Buffer.Write(value[:remaining]); err != nil {
			return 0, err
		}
	}
	if remaining < length {
		b.truncated = true
	}

	return length, nil
}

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
		return nil, FormatCommandError(CommandCategory(args...), stderr, err)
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

func DecodeJSONArrayOrLinesFromOutput[T any](stdout string) ([]T, string) {
	var items []T
	if err := json.Unmarshal([]byte(stdout), &items); err == nil {
		return items, ""
	}

	return DecodeJSONLinesFromOutput[T](stdout)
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

	stdout := limitedBuffer{limit: maxCommandOutputBytes}
	stderr := limitedBuffer{limit: maxCommandErrorBytes}

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if stdout.truncated || stderr.truncated {
		err = &OutputLimitError{
			StdoutTruncated: stdout.truncated,
			StderrTruncated: stderr.truncated,
			StdoutLimit:     maxCommandOutputBytes,
			StderrLimit:     maxCommandErrorBytes,
			Cause:           err,
		}
	}
	return stdout.String(), stderr.String(), err
}

func FormatCommandError(label, stderr string, err error) string {
	message := strings.TrimSpace(stderr)
	var outputLimitErr *OutputLimitError
	if errors.As(err, &outputLimitErr) {
		if message == "" {
			message = outputLimitErr.Error()
		} else {
			message += "\n" + outputLimitErr.Error()
		}
	}
	if message == "" {
		switch {
		case errors.Is(err, exec.ErrNotFound):
			message = "Docker CLI not found in PATH"
		case err != nil:
			message = err.Error()
		default:
			message = "no error details available"
		}
	}

	label = strings.TrimSpace(label)
	if label == "" {
		return message
	}

	return label + ": " + message
}

func MarkOutputTruncated(output string, limit int) string {
	output = strings.TrimRight(output, "\n")
	limitLabel := formatByteLimit(limit)
	if output == "" {
		return "[output truncated at " + limitLabel + "]"
	}

	return output + "\n[output truncated at " + limitLabel + "]"
}

func CommandCategory(args ...string) string {
	if len(args) == 0 {
		return "docker command"
	}

	switch args[0] {
	case "compose":
		return "docker compose"
	case "container", "exec", "inspect", "logs", "ps", "restart", "rm", "start", "stats", "stop":
		return "docker container"
	case "image", "rmi", "history":
		return "docker image"
	case "network":
		return "docker network"
	case "volume":
		return "docker volume"
	case "builder":
		return "docker build cache"
	case "system", "info", "version":
		return "docker system"
	case "buildx":
		return "docker buildx"
	default:
		return "docker command"
	}
}

func RunContainerMutation(args ...string) (string, string) {
	stdout, stderr, err := RunDocker(args...)
	if err != nil {
		return "", FormatCommandError(CommandCategory(args...), stderr, err)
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
