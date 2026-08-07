package docker

import (
	"github.com/rudraditya21/dockui/internal/docker/shared"
)

func UniqueStrings(values []string) []string {
	return shared.UniqueStrings(values)
}

func DecodeJSONLines[T any](args ...string) ([]T, string) {
	return shared.DecodeJSONLines[T](args...)
}

func decodeJSONLinesFromOutput[T any](stdout string) ([]T, string) {
	return shared.DecodeJSONLinesFromOutput[T](stdout)
}

func RunDocker(args ...string) (string, string, error) {
	return shared.RunDocker(args...)
}

func RunDockerWithDir(dir string, args ...string) (string, string, error) {
	return shared.RunDockerWithDir(dir, args...)
}

func FormatCommandError(label, stderr string, err error) string {
	return shared.FormatCommandError(label, stderr, err)
}

func RunContainerMutation(args ...string) (string, string) {
	return shared.RunContainerMutation(args...)
}

func ShortContainerID(value string) string {
	return shared.ShortContainerID(value)
}

func FallbackMetric(value, fallback string) string {
	return shared.FallbackMetric(value, fallback)
}

func FormatCreatedAt(value string) string {
	return shared.FormatCreatedAt(value)
}

func DirectorySize(path string) string {
	return shared.DirectorySize(path)
}

func FallbackSystemField(value string) string {
	return shared.FallbackSystemField(value)
}

func SortedLabelPairs(labels map[string]string) []string {
	return shared.SortedLabelPairs(labels)
}
