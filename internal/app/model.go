package app

import (
	"github.com/rudraditya21/dockui/internal/metrics"
	"github.com/rudraditya21/dockui/internal/navigation"
)

type Model struct {
	Width  int
	Height int

	Navigation navigation.Navigation

	Metrics *metrics.Service
	Stats   metrics.Stats
}
