package settings

import "github.com/rudraditya21/dockui/internal/docker"

type State struct {
	DockerLoaded     bool
	Selected         int
	SelectedIdentity string
	Busy             bool
	PendingAction    docker.CleanupAction
	LastAction       string
	LastError        string
}
