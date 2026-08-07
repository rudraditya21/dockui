package shared

import (
	"fmt"
	"strings"
)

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

func NormalizeTail(value int) int {
	if value <= 0 {
		return 200
	}

	return value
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
