package app

import (
	"github.com/rudraditya21/dockui/internal/docker"
	"github.com/rudraditya21/dockui/internal/metrics"
	"github.com/rudraditya21/dockui/internal/navigation"
)

func New() Model {
	return Model{
		Navigation: navigation.New(),
		Docker:     docker.NewService(),
		Metrics:    metrics.NewService(),
	}
}
