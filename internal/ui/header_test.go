package ui

import (
	"strings"
	"testing"

	"github.com/rudraditya21/dockui/internal/metrics"
)

func TestHeaderShowsUnavailableCPUWhenNoReadingExists(t *testing.T) {
	if got := Header(120, metrics.Stats{}, ""); !strings.Contains(got, "CPU --") {
		t.Fatalf("header = %q, want unavailable CPU marker", got)
	}
}
