package docker

import (
	"fmt"
	"strings"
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
	if len(targets) == 0 {
		return "", fmt.Sprintf("no %s selected", pluralKind(kind, 0))
	}

	failures := make([]string, 0)
	successes := 0

	for _, target := range targets {
		if strings.TrimSpace(target) == "" {
			continue
		}

		if _, err := run(target); err != "" {
			failures = append(failures, fmt.Sprintf("%s: %s", target, singleLine(err)))
			continue
		}

		successes++
	}

	summary := fmt.Sprintf("%s %d/%d %s", actionLabel, successes, len(targets), pluralKind(kind, len(targets)))
	if len(failures) == 0 {
		return summary, ""
	}
	if successes == 0 {
		return "", strings.Join(failures, "\n")
	}

	return summary, strings.Join(failures, "\n")
}

func singleLine(value string) string {
	for i, r := range value {
		if r == '\n' || r == '\r' {
			return value[:i]
		}
	}

	return value
}

func pluralKind(kind string, count int) string {
	if count == 1 {
		return kind
	}

	return kind + "s"
}

func NormalizeTail(value int) int {
	if value <= 0 {
		return 200
	}

	return value
}
