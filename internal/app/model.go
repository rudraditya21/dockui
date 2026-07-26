package app

import (
	"time"

	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/metrics"
	"github.com/rudraditya21/dockui/internal/navigation"
	"github.com/rudraditya21/dockui/internal/pages"
)

type Model struct {
	Width  int
	Height int

	Navigation navigation.Navigation

	Docker   *docker.Service
	Snapshot docker.Snapshot
	Pages    pages.State
	Refresh  RefreshState

	Metrics *metrics.Service
	Stats   metrics.Stats
}

type RefreshState struct {
	LastAttempt time.Time
	LastSuccess time.Time
	LastError   string
}
