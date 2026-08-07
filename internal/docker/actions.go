package docker

import (
	"strings"

	"github.com/rudraditya21/dockui/internal/docker/shared"
)

func runCleanupCommand(summary string, args ...string) (string, string) {
	stdout, stderr, err := RunDocker(args...)
	if err != nil {
		return "", FormatCommandError("docker "+strings.Join(args, " "), stderr, err)
	}

	return cleanupSummary(stdout, summary), ""
}

func cleanupSummary(stdout, fallback string) string {
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if strings.Contains(strings.ToLower(line), "reclaimed") {
			return fallback + " | " + line
		}
	}

	return fallback
}

func RunBulkAction(kind string, targets []string, actionLabel string, run func(target string) (string, string)) (string, string) {
	return shared.RunBulkAction(kind, targets, actionLabel, run)
}

func NormalizeTail(value int) int {
	return shared.NormalizeTail(value)
}
