package settings

import "github.com/rudraditya21/dockui/internal/docker"

type State struct {
	DockerLoaded  bool
	Selected      int
	Busy          bool
	PendingAction docker.CleanupAction
	LastAction    string
	LastError     string
}
